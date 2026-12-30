package docker

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// 本文件实现批量升级：镜像并行拉取，容器逐个切换。
//
// 拉取最耗时且不影响运行中的容器，因此同时进行多个；停止旧容器、重建、启动会中断服务，
// 严格按提交顺序一个一个来，同一时刻最多只有一个容器在切换，失败时也容易定位和恢复。

// upgradeJob 是批量升级中的一个容器（Gately 自身除外）。
type upgradeJob struct {
	idx   int
	id    string
	label string
	log   rebuildLogger
	// ready 在拉取阶段结束（成功、失败或跳过）后关闭，之后切换协程才读取下面两个字段
	ready  chan struct{}
	pulled bool
	// release 归还容器的占用标记，未占用时为空
	release func()
}

// itemLogger 把重建过程同时写入容器日志与任务对象的过程记录。
type itemLogger struct {
	rebuildLogger
	add func(string)
}

func (l itemLogger) Infof(format string, args ...any) {
	l.rebuildLogger.Infof(format, args...)
	l.add(fmt.Sprintf(format, args...))
}

func (l itemLogger) Warnf(format string, args ...any) {
	l.rebuildLogger.Warnf(format, args...)
	l.add(fmt.Sprintf(format, args...))
}

func (l itemLogger) Errorf(format string, args ...any) {
	l.rebuildLogger.Errorf(format, args...)
	l.add(fmt.Sprintf(format, args...))
}

// sharedPulls 让同一批里使用相同镜像的容器只拉取一次。
type sharedPulls struct {
	mu sync.Mutex
	m  map[string]*sharedPull
}

type sharedPull struct {
	done chan struct{}
	err  error
}

// do 执行或等待 ref 的拉取；shared 为 true 表示结果来自同一批中的另一个容器。
func (s *sharedPulls) do(ref string, fn func() error) (shared bool, err error) {
	s.mu.Lock()
	if p, ok := s.m[ref]; ok {
		s.mu.Unlock()
		<-p.done
		return true, p.err
	}
	p := &sharedPull{done: make(chan struct{})}
	s.m[ref] = p
	s.mu.Unlock()
	defer close(p.done)
	p.err = fn()
	return false, p.err
}

// pullKey 返回镜像引用的规范写法，同一镜像的不同写法得到相同的结果。
func pullKey(ref string) string {
	repo, tag, _ := normalizeRef(ref)
	if tag == "" {
		tag = "latest"
	}
	return repo + ":" + tag
}

// upgradeBatch 是批量升级任务的主体，ids 为去重后的完整容器 ID。
func (m *Module) upgradeBatch(ctx context.Context, c *Client, ids []string, progress func(string)) error {
	setItems(ctx, ids)
	// 任务被中断时，还没处理完的容器标为跳过：否则界面一直显示「等待中」，「重试失败项」也不会带上它们
	defer markPendingSkipped(ctx, "任务已中断，未升级")

	// 自身所在的容器放到最后升级：辅助容器重建时 Gately 会重启，任务随之结束
	var self *upgradeJob
	jobs := make([]*upgradeJob, 0, len(ids))
	for idx, cid := range ids {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		label := shortID(cid)
		if info, err := c.Inspect(ctx, cid); err == nil {
			var name, full string
			decodeField(info, "Name", &name)
			decodeField(info, "Id", &full)
			if name != "" {
				label = trimSlash(name)
			}
			// 与单个操作一致，后续判断与占用标记都以完整 ID 为准
			if full != "" {
				cid = full
			}
		}
		j := &upgradeJob{idx: idx, id: cid, label: label, ready: make(chan struct{})}
		j.log = itemLogger{rebuildLogger: m.logs.Logger(label), add: func(line string) { addUpgradeDetail(ctx, idx, line) }}
		if isSelfContainer(cid) {
			self = j
			continue
		}
		jobs = append(jobs, j)
	}

	queue := make(chan *upgradeJob, len(jobs))
	for _, j := range jobs {
		queue <- j
	}
	close(queue)
	pulls := &sharedPulls{m: map[string]*sharedPull{}}
	// 数量在任务开始时确定，升级过程中修改设置从下一批起生效
	m.mu.Lock()
	workers := m.settings.pullConcurrency()
	m.mu.Unlock()
	for range min(workers, len(jobs)) {
		go func() {
			for j := range queue {
				m.pullUpgradeJob(ctx, c, j, pulls, progress)
				close(j.ready)
			}
		}()
	}

	// 任务中断后仍要等完全部对象，归还已占用的容器
	failed, interrupted := 0, false
	for _, j := range jobs {
		<-j.ready
		switch {
		case ctx.Err() != nil:
			interrupted = true
		case !j.pulled:
			failed++
		case !m.switchUpgradeJob(ctx, c, j, progress):
			failed++
		}
		if j.release != nil {
			j.release()
		}
	}
	if interrupted {
		return ctx.Err()
	}
	if self != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !m.upgradeBatchSelf(ctx, c, self, failed > 0, progress) {
			failed++
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d 个容器升级失败", failed)
	}
	return nil
}

// addUpgradeDetail 记录一行过程，逐层的下载进度只写容器日志，界面用字节数显示。
func addUpgradeDetail(ctx context.Context, idx int, line string) {
	if strings.HasPrefix(line, "layer ") {
		return
	}
	addItemDetail(ctx, idx, line)
}

// itemReporter 把下载字节数写入任务对象；进度行已由 itemLogger 记录。
func itemReporter(ctx context.Context, idx int) pullReporter {
	return pullReporter{bytes: func(done, total int64) {
		updateItem(ctx, idx, func(it *TaskItem) {
			it.Downloaded, it.Total = done, total
		})
	}}
}

// pullUpgradeJob 占用容器并拉取镜像，成功后 j.pulled 为 true，容器保持占用直到切换结束。
func (m *Module) pullUpgradeJob(ctx context.Context, c *Client, j *upgradeJob, pulls *sharedPulls, progress func(string)) {
	if ctx.Err() != nil {
		return
	}
	release, ok := m.acquire(j.id)
	if !ok {
		progress(fmt.Sprintf("%s: 正在被其它操作占用，已跳过", j.label))
		setItem(ctx, j.idx, itemSkipped, "正在被其它操作占用")
		return
	}
	j.release = release
	progress(fmt.Sprintf("%s: 开始升级", j.label))
	setItemPhase(ctx, j.idx, phasePulling)
	info, err := c.Inspect(ctx, j.id)
	var ref string
	if err == nil {
		ref, _, _, err = containerImage(info)
	}
	if err == nil {
		var shared bool
		// nginx、nginx:latest 与 docker.io/library/nginx 是同一个镜像，只拉取一次；
		// 分开拉取还会争用同一个镜像加速标签：先完成的删除标签后，后完成的无法 tag 回原名
		shared, err = pulls.do(pullKey(ref), func() error {
			return m.pullForUpgrade(ctx, c, ref, j.log, itemReporter(ctx, j.idx))
		})
		if shared && err == nil {
			j.log.Infof("镜像 %s 已由同一批的其它容器拉取", ref)
		}
	}
	if err != nil {
		// 中断造成的错误由 markPendingSkipped 统一标为跳过
		if ctx.Err() == nil {
			m.failUpgradeJob(ctx, j, err, progress)
		}
		return
	}
	j.pulled = true
	progress(fmt.Sprintf("%s: 镜像已就绪，等待切换", j.label))
	setItemPhase(ctx, j.idx, phasePulled)
}

// switchUpgradeJob 用已拉取的镜像重建容器，返回是否成功。
func (m *Module) switchUpgradeJob(ctx context.Context, c *Client, j *upgradeJob, progress func(string)) bool {
	setItemPhase(ctx, j.idx, phaseSwitching)
	progress(fmt.Sprintf("%s: 开始重建切换", j.label))
	newID, err := m.switchContainer(ctx, c, j.id, j.log)
	if err != nil {
		m.failUpgradeJob(ctx, j, err, progress)
		return false
	}
	setItem(ctx, j.idx, itemDone, "")
	updateItem(ctx, j.idx, func(it *TaskItem) { it.NewID = newID })
	m.mu.Lock()
	delete(m.updates, j.id)
	m.mu.Unlock()
	progress(fmt.Sprintf("%s: 升级完成，新容器 %s", j.label, shortID(newID)))
	return true
}

func (m *Module) failUpgradeJob(ctx context.Context, j *upgradeJob, err error, progress func(string)) {
	progress(fmt.Sprintf("%s: 升级失败 %v", j.label, err))
	setItem(ctx, j.idx, itemFailed, err.Error())
}

// upgradeBatchSelf 在其它容器都处理完后升级 Gately 自身，返回是否成功。
func (m *Module) upgradeBatchSelf(ctx context.Context, c *Client, j *upgradeJob, othersFailed bool, progress func(string)) bool {
	if othersFailed {
		// 其它容器有失败时先保留 Gately，便于查看任务结果
		progress(fmt.Sprintf("%s: 其它容器升级失败，Gately 自身暂不升级，请处理后单独升级", j.label))
		setItem(ctx, j.idx, itemSkipped, "其它容器升级失败，Gately 自身暂不升级")
		return false
	}
	release, ok := m.acquire(j.id)
	if !ok {
		progress(fmt.Sprintf("%s: 正在被其它操作占用，已跳过", j.label))
		setItem(ctx, j.idx, itemSkipped, "正在被其它操作占用")
		return false
	}
	defer release()
	progress(fmt.Sprintf("%s: 开始升级 Gately 自身", j.label))
	setItemPhase(ctx, j.idx, phasePulling)
	rep := itemReporter(ctx, j.idx)
	rep.line = func(line string) { addUpgradeDetail(ctx, j.idx, line) }
	res, err := m.startSelfUpgrade(ctx, c, j.id, rep)
	switch {
	case err != nil:
		if ctx.Err() == nil {
			m.failUpgradeJob(ctx, j, err, progress)
		}
		return false
	case res.UpToDate:
		progress(fmt.Sprintf("%s: 已是最新", j.label))
	default:
		progress(fmt.Sprintf("%s: 已交由辅助容器重建，Gately 即将重启", j.label))
	}
	setItem(ctx, j.idx, itemDone, "")
	return true
}
