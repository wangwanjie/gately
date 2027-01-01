package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// addBatchContainers 用 n 个容器替换假 Docker 里的容器，镜像由 image 决定，返回按序的 ID。
func addBatchContainers(f *fakeDocker, n int, image func(i int) string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.containers = map[string]map[string]any{}
	ids := make([]string, n)
	for i := range ids {
		ids[i] = fmt.Sprintf("c%d%s", i, strings.Repeat("0", 62))
		f.containers[ids[i]] = map[string]any{
			"Id": ids[i], "Name": fmt.Sprintf("/app%d", i), "Image": "sha256:old",
			"Config":     map[string]any{"Image": image(i)},
			"HostConfig": map[string]any{"NetworkMode": "bridge"},
			"State":      map[string]any{"Running": true},
		}
	}
	return ids
}

func startBatch(t *testing.T, api func(method, path, ctype string, body io.Reader) *httptest.ResponseRecorder, ids []string) string {
	t.Helper()
	var out map[string]string
	_ = json.Unmarshal(api("POST", "/containers/upgrade-batch", "application/json", jsonBody(map[string]any{"ids": ids})).Body.Bytes(), &out)
	if out["task"] == "" {
		t.Fatal("没有返回任务 ID")
	}
	return out["task"]
}

// waitItems 等待任务的逐项进度满足条件。
func waitItems(t *testing.T, id, what string, ok func([]TaskItem) bool) Task {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	var task Task
	for time.Now().Before(deadline) {
		task, _ = tasks.snapshot(id)
		if ok(task.Items) {
			return task
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("等待「%s」超时: %+v", what, task.Items)
	return task
}

func countPhase(items []TaskItem, phase string) int {
	n := 0
	for _, it := range items {
		if it.State == itemRunning && it.Phase == phase {
			n++
		}
	}
	return n
}

// 镜像最多同时拉取 3 个；切换按提交顺序逐个进行，排在前面的没拉完时后面的只等待，不会先切换
func TestBatchPullsInParallelSwitchesInOrder(t *testing.T) {
	f, host := startFake(t)
	ids := addBatchContainers(f, 5, func(i int) string { return fmt.Sprintf("app%d:1", i) })
	gates := map[string]chan struct{}{}
	for i := range ids {
		gates[fmt.Sprintf("app%d:1", i)] = make(chan struct{})
	}
	var mu sync.Mutex
	active, peak := 0, 0
	f.onPull = func(ref string, w http.ResponseWriter, _ *http.Request) bool {
		mu.Lock()
		active++
		peak = max(peak, active)
		mu.Unlock()
		_, _ = w.Write([]byte(`{"status":"Downloading","id":"l1","progressDetail":{"current":30,"total":100}}` + "\n"))
		w.(http.Flusher).Flush()
		<-gates[ref]
		mu.Lock()
		active--
		mu.Unlock()
		return true
	}
	m, api := ctrAPI(t, host)
	id := startBatch(t, api, ids)

	task := waitItems(t, id, "3 个拉取中并带字节数", func(it []TaskItem) bool {
		return countPhase(it, phasePulling) == 3 && it[0].Downloaded == 30 && it[0].Total == 100
	})
	if task.Items[3].State != itemPending || task.Items[4].State != itemPending {
		t.Errorf("超出并发上限的应为等待中: %+v", task.Items)
	}
	// 任务先标记为拉取中才发出请求，等三个请求都到达假 Docker 后再放行，否则慢机器上峰值会少算
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		mu.Lock()
		n := active
		mu.Unlock()
		if n == defaultPullConcurrency {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("应有 %d 个拉取请求同时进行，实际 %d", defaultPullConcurrency, n)
		}
	}
	// 放行除第一个以外的全部：它们应停在「镜像已就绪」，不能越过第一个先切换
	for i := 1; i < len(ids); i++ {
		close(gates[fmt.Sprintf("app%d:1", i)])
	}
	waitItems(t, id, "其余 4 个等待切换", func(it []TaskItem) bool { return countPhase(it, phasePulled) == 4 })
	f.mu.Lock()
	for _, c := range f.calls {
		if strings.HasSuffix(c, "/stop") {
			t.Errorf("第一个还没拉完时不应停止任何容器: %s", c)
		}
	}
	f.mu.Unlock()
	if !m.isBusy(ids[4]) {
		t.Error("等待切换的容器应保持占用")
	}
	close(gates["app0:1"])
	task = ctrWaitTask(t, id)
	if task.Status != taskDone {
		t.Fatalf("应全部成功: %+v", task)
	}
	if peak != defaultPullConcurrency {
		t.Errorf("同时拉取的峰值应为 %d，实际 %d", defaultPullConcurrency, peak)
	}
	for i, it := range task.Items {
		if it.State != itemDone || it.Phase != "" || !strings.HasPrefix(it.NewID, "new") || len(it.Details) == 0 {
			t.Errorf("第 %d 项应完成并带新容器 ID 与过程记录: %+v", i, it)
		}
		if m.isBusy(ids[i]) {
			t.Errorf("第 %d 个容器应已归还占用", i)
		}
	}
	// 停止与删除严格交替：上一个旧容器删除后才停止下一个
	f.mu.Lock()
	defer f.mu.Unlock()
	var got, want []string
	for _, c := range f.calls {
		if strings.HasSuffix(c, "/stop") || strings.HasPrefix(c, "DELETE /containers/") {
			got = append(got, c)
		}
	}
	for _, cid := range ids {
		want = append(want, "POST /containers/"+cid+"/stop", "DELETE /containers/"+cid)
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("切换顺序不对:\n%s", strings.Join(got, "\n"))
	}
}

// 同时拉取的数量由设置决定：设为 1 时逐个拉取，设为 5 时 5 个一起拉
func TestBatchPullConcurrencySetting(t *testing.T) {
	for _, n := range []int{1, 5} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			f, host := startFake(t)
			ids := addBatchContainers(f, 6, func(i int) string { return fmt.Sprintf("app%d:1", i) })
			gate := make(chan struct{})
			f.onPull = func(string, http.ResponseWriter, *http.Request) bool {
				<-gate
				return true
			}
			m, api := ctrAPI(t, host)
			m.settings.PullConcurrency = n
			id := startBatch(t, api, ids)
			waitItems(t, id, "达到设置的数量", func(it []TaskItem) bool { return countPhase(it, phasePulling) == n })
			// 多等一会儿，确认不会超过设置的数量
			time.Sleep(50 * time.Millisecond)
			if task, _ := tasks.snapshot(id); countPhase(task.Items, phasePulling) != n {
				t.Errorf("拉取中的数量应保持为 %d: %+v", n, task.Items)
			}
			close(gate)
			if task := ctrWaitTask(t, id); task.Status != taskDone {
				t.Errorf("应全部成功: %+v", task)
			}
		})
	}
}

// 设置缺省与越界：0 和负数按默认 3，超过上限取 10；读取接口返回实际生效的值
func TestPullConcurrencyNormalize(t *testing.T) {
	for in, want := range map[int]int{-1: 3, 0: 3, 1: 1, 3: 3, 10: 10, 99: 10} {
		if got := mergeSettings(Settings{}, Settings{PullConcurrency: in}).PullConcurrency; got != want {
			t.Errorf("保存 %d 应得到 %d，实际 %d", in, want, got)
		}
	}
	if got := maskSettings(Settings{}).PullConcurrency; got != defaultPullConcurrency {
		t.Errorf("旧配置读取时应返回默认值，实际 %d", got)
	}
}

// 同一批里使用相同镜像的容器只拉取一次；某个镜像拉取失败不影响其它容器，也不会停止该容器
func TestBatchSharedImageAndPullFailure(t *testing.T) {
	f, host := startFake(t)
	ids := addBatchContainers(f, 4, func(i int) string { return []string{"same:1", "bad:1", "same:1", "ok:1"}[i] })
	var mu sync.Mutex
	pulled := map[string]int{}
	f.onPull = func(ref string, w http.ResponseWriter, _ *http.Request) bool {
		mu.Lock()
		pulled[ref]++
		mu.Unlock()
		if ref == "bad:1" {
			http.Error(w, `{"message":"toomanyrequests"}`, http.StatusInternalServerError)
			return false
		}
		return true
	}
	m, api := ctrAPI(t, host)
	id := startBatch(t, api, ids)
	task := ctrWaitTask(t, id)
	if task.Status != taskError {
		t.Errorf("有失败时任务应为 error: %s", task.Status)
	}
	for i, want := range []string{itemDone, itemFailed, itemDone, itemDone} {
		if task.Items[i].State != want {
			t.Errorf("第 %d 项应为 %s: %+v", i, want, task.Items[i])
		}
		if m.isBusy(ids[i]) {
			t.Errorf("第 %d 个容器应已归还占用", i)
		}
	}
	if !strings.Contains(task.Items[1].Error, "toomanyrequests") {
		t.Errorf("失败项应带原因: %+v", task.Items[1])
	}
	mu.Lock()
	if pulled["same:1"] != 1 {
		t.Errorf("相同镜像应只拉取一次，实际 %d 次", pulled["same:1"])
	}
	mu.Unlock()
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.calls {
		if c == "POST /containers/"+ids[1]+"/stop" {
			t.Error("拉取失败的容器不应被停止")
		}
	}
}

// 拉取过程中中断：全部标为跳过，不停止任何容器，占用全部归还
func TestBatchCancelWhilePulling(t *testing.T) {
	f, host := startFake(t)
	ids := addBatchContainers(f, 5, func(i int) string { return fmt.Sprintf("app%d:1", i) })
	f.onPull = func(ref string, w http.ResponseWriter, r *http.Request) bool {
		if ref == "app1:1" {
			return true
		}
		<-r.Context().Done()
		return false
	}
	m, api := ctrAPI(t, host)
	id := startBatch(t, api, ids)
	waitItems(t, id, "一个就绪、三个拉取中", func(it []TaskItem) bool {
		return countPhase(it, phasePulled) == 1 && countPhase(it, phasePulling) == 3
	})
	if rec := api("POST", "/tasks/"+id+"/cancel", "", nil); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	task := ctrWaitTask(t, id)
	if task.Status != taskCancelled {
		t.Errorf("状态应为已取消: %s", task.Status)
	}
	for i, it := range task.Items {
		if it.State != itemSkipped || it.Phase != "" {
			t.Errorf("第 %d 项应标为跳过: %+v", i, it)
		}
		if m.isBusy(ids[i]) {
			t.Errorf("第 %d 个容器应已归还占用", i)
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.containers) != len(ids) {
		t.Errorf("容器不应有变化: %d", len(f.containers))
	}
	for _, c := range f.calls {
		if strings.HasSuffix(c, "/stop") {
			t.Errorf("不应停止容器: %s", c)
		}
	}
}

// 切换失败的容器恢复旧容器并标为失败，后面的继续切换，过程记录里能看到原因
func TestBatchSwitchFailureContinues(t *testing.T) {
	f, host := startFake(t)
	ids := addBatchContainers(f, 2, func(i int) string { return fmt.Sprintf("app%d:1", i) })
	f.failStart = fmt.Sprintf("new%061d", 1)
	_, api := ctrAPI(t, host)
	id := startBatch(t, api, ids)
	task := ctrWaitTask(t, id)
	if task.Items[0].State != itemFailed || task.Items[1].State != itemDone {
		t.Fatalf("第一项失败、第二项成功: %+v", task.Items)
	}
	if !strings.Contains(strings.Join(task.Items[0].Details, "\n"), "port is already allocated") {
		t.Errorf("过程记录应包含失败原因: %v", task.Items[0].Details)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.containers[ids[0]]["Name"] != "/app0" {
		t.Errorf("旧容器应恢复原名: %v", f.containers[ids[0]]["Name"])
	}
}

// 下载字节数按层汇总：解压阶段的进度不计入，下载完成的层按总大小计
func TestPullBytes(t *testing.T) {
	p := newPullBytes()
	msg := func(id, status string, cur, total int64) jsonMessage {
		m := jsonMessage{ID: id, Status: status}
		m.ProgressDetail.Current, m.ProgressDetail.Total = cur, total
		return m
	}
	steps := []struct {
		m           jsonMessage
		changed     bool
		done, total int64
	}{
		{msg("", "Downloading", 1, 2), false, 0, 0},
		{msg("a", "Already exists", 0, 0), false, 0, 0},
		{msg("a", "Download complete", 0, 0), false, 0, 0},
		{msg("b", "Downloading", 10, 0), false, 0, 0},
		{msg("b", "Downloading", 10, 100), true, 10, 100},
		{msg("c", "Downloading", 70, 50), true, 60, 150},
		{msg("b", "Download complete", 0, 0), true, 150, 150},
		{msg("b", "Extracting", 5, 100), false, 150, 150},
		{msg("b", "Pull complete", 0, 0), false, 150, 150},
	}
	for i, s := range steps {
		if got := p.add(s.m); got != s.changed {
			t.Errorf("第 %d 步变化标记应为 %v", i, s.changed)
		}
		if d, n := p.sum(); d != s.done || n != s.total {
			t.Errorf("第 %d 步应为 %d/%d，实际 %d/%d", i, s.done, s.total, d, n)
		}
	}
}

// 过程记录有行数上限，逐层进度不写入
func TestItemDetailsLimit(t *testing.T) {
	ctx := t.Context()
	addItemDetail(ctx, 0, "没有任务时安全无操作")
	m := newModule(t, "")
	id := m.startTask("upgrade", "x", func(ctx context.Context, _ func(string)) error {
		setItems(ctx, []string{"a"})
		addUpgradeDetail(ctx, 0, "layer abc: Pulling fs layer")
		for i := range maxItemDetails + 5 {
			addUpgradeDetail(ctx, 0, fmt.Sprintf("行 %d", i))
		}
		return nil
	})
	d := ctrWaitTask(t, id).Items[0].Details
	if len(d) != maxItemDetails || d[0] != "行 5" {
		t.Errorf("应只保留最近 %d 行: %d %q", maxItemDetails, len(d), d[0])
	}
}

// 经代理下载时上报已写出的字节数，tar 文件头造成的超出部分按各层总大小截断
func TestCountWriterBytes(t *testing.T) {
	var done, total int64
	cw := &countWriter{w: io.Discard, progress: func(string) {}, total: 100, bytes: func(d, n int64) { done, total = d, n }}
	_, _ = cw.Write(make([]byte, 60))
	if done != 60 || total != 100 {
		t.Errorf("应为 60/100，实际 %d/%d", done, total)
	}
	cw.last = time.Time{}
	_, _ = cw.Write(make([]byte, 60))
	if done != 100 || total != 100 {
		t.Errorf("应截断为 100/100，实际 %d/%d", done, total)
	}
}

// 同一镜像的不同写法只拉取一次，不会争用镜像加速标签
func TestBatchSharedImageSpellings(t *testing.T) {
	refs := []string{"nginx", "nginx:latest", "docker.io/library/nginx:latest", "library/nginx"}
	for _, r := range refs {
		if pullKey(r) != pullKey("nginx") {
			t.Errorf("%s 应与 nginx 相同: %s", r, pullKey(r))
		}
	}
	for _, r := range []string{"nginx:1", "ghcr.io/library/nginx", "nginx@sha256:" + strings.Repeat("a", 64), "user/nginx"} {
		if pullKey(r) == pullKey("nginx") {
			t.Errorf("%s 不应与 nginx 相同", r)
		}
	}
	f, host := startFake(t)
	ids := addBatchContainers(f, len(refs), func(i int) string { return refs[i] })
	var pulls atomic.Int32
	f.onPull = func(string, http.ResponseWriter, *http.Request) bool {
		pulls.Add(1)
		return true
	}
	_, api := ctrAPI(t, host)
	task := ctrWaitTask(t, startBatch(t, api, ids))
	for i, it := range task.Items {
		if it.State != itemDone {
			t.Errorf("%s 应升级成功: %+v", refs[i], it)
		}
	}
	if n := pulls.Load(); n != 1 {
		t.Errorf("应只拉取一次，实际 %d 次", n)
	}
}
