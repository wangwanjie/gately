package wireguard

import (
	"context"
	"sort"
	"sync"
	"time"
)

// fwdQueue 在模块锁之外串行执行转发规则的写入与删除。
//
// nft / iptables 命令每条最长 10 秒，写入时还要逐条列出、插入系统防火墙的转发链；在模块锁内执行时，
// nft 卡住或规则很多会让状态页、概览与保存操作一起阻塞。模块持锁时只登记每个实例期望的规则，
// 由后台协程按实例合并后执行（同一实例只执行最新的一次），执行结果再回写运行时。
type fwdQueue struct {
	mu      sync.Mutex
	pending map[string]fwdJob
	running bool
	// idle 在队列清空、后台协程退出时关闭，wait 据此等待；没有任务时为已关闭的通道
	idle chan struct{}
	// run 执行一个实例的规则，返回提示与错误（测试时替换）
	run func(ctx context.Context, key string, r fwdRules) ([]string, error)
	// done 在一个任务执行完后回调（不持有队列锁），gen 为登记时的序号
	done func(key string, gen uint64, notes []string, err error)
	gen  uint64
}

// fwdJob 是一个实例待执行的规则：r.Forward 为 false 表示删除。
type fwdJob struct {
	r   fwdRules
	gen uint64
}

func newFwdQueue(done func(key string, gen uint64, notes []string, err error)) *fwdQueue {
	idle := make(chan struct{})
	close(idle)
	return &fwdQueue{pending: map[string]fwdJob{}, idle: idle, run: applyForward, done: done}
}

// put 登记实例期望的规则（覆盖尚未执行的旧登记），返回本次登记的序号。
func (q *fwdQueue) put(key string, r fwdRules) uint64 {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.gen++
	q.pending[key] = fwdJob{r: r, gen: q.gen}
	if !q.running {
		q.running = true
		q.idle = make(chan struct{})
		go q.work()
	}
	return q.gen
}

func (q *fwdQueue) work() {
	for {
		q.mu.Lock()
		if len(q.pending) == 0 {
			q.running = false
			close(q.idle)
			q.mu.Unlock()
			return
		}
		// 按登记顺序执行
		keys := make([]string, 0, len(q.pending))
		for k := range q.pending {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return q.pending[keys[i]].gen < q.pending[keys[j]].gen })
		key := keys[0]
		job := q.pending[key]
		delete(q.pending, key)
		q.mu.Unlock()

		notes, err := q.run(context.Background(), key, job.r)
		if q.done != nil {
			q.done(key, job.gen, notes, err)
		}
	}
}

// wait 等待已登记的任务全部执行完，超时返回 false。
func (q *fwdQueue) wait(timeout time.Duration) bool {
	q.mu.Lock()
	idle := q.idle
	q.mu.Unlock()
	select {
	case <-idle:
		return true
	case <-time.After(timeout):
		return false
	}
}
