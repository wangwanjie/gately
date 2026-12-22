package uptime

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/config"
)

// tick 只在开启监控且有启用的监控时返回 true。
func TestTickReportsActive(t *testing.T) {
	h := newHarness(t, mon("a"))
	if !h.e.tick(context.Background()) {
		t.Fatal("有启用的监控时应返回 true")
	}
	h.mu.Lock()
	h.cfg.monitors[0].Enable = false
	h.mu.Unlock()
	if h.e.tick(context.Background()) {
		t.Fatal("没有启用的监控时应返回 false")
	}
	h.mu.Lock()
	h.cfg.monitors[0].Enable = true
	h.cfg.settings.Enable = false
	h.mu.Unlock()
	if h.e.tick(context.Background()) {
		t.Fatal("未开启监控时应返回 false")
	}
	h.e.wg.Wait()
}

// 没有需要调度的监控时调度循环停表，不再读取配置；kick 后恢复每秒调度，ctx 取消后退出。
func TestLoopPausesWhileIdle(t *testing.T) {
	var cfgMu sync.Mutex
	snap := snapshot{settings: Settings{Enable: false, Concurrency: 1}, monitors: []Monitor{mon("a")}}
	snap.monitors[0].fillDefaults()
	var reads atomic.Int32
	e := newEngine(func() snapshot {
		reads.Add(1)
		cfgMu.Lock()
		defer cfgMu.Unlock()
		return snap
	})
	e.check = func(ctx context.Context, m Monitor) Result { return Result{OK: true} }
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go e.loop(ctx, done)
	time.Sleep(tickInterval*2 + 200*time.Millisecond)
	if n := reads.Load(); n != 1 {
		t.Fatalf("停表期间不应再调度，读取配置 %d 次", n)
	}
	cfgMu.Lock()
	snap.settings.Enable = true
	cfgMu.Unlock()
	e.kick()
	time.Sleep(tickInterval + 300*time.Millisecond)
	if n := reads.Load(); n < 3 {
		t.Fatalf("唤醒后应恢复每秒调度，读取配置 %d 次", n)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("取消后调度循环应退出")
	}
}

// 停表等待中取消 ctx 时立即退出。
func TestLoopStopsWhileIdle(t *testing.T) {
	e := newEngine(func() snapshot { return snapshot{} })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go e.loop(ctx, done)
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("停表等待中取消后应立即退出")
	}
}

// reset（新增、修改、启停监控）会唤醒调度循环，即使该监控还没有运行状态。
func TestResetKicks(t *testing.T) {
	e := newEngine(func() snapshot { return snapshot{} })
	e.reset("new")
	select {
	case <-e.wake:
	default:
		t.Fatal("reset 应发出唤醒信号")
	}
}

// kick 不阻塞，并发调用时合并为一个信号。
func TestKickCoalesces(t *testing.T) {
	e := newEngine(func() snapshot { return snapshot{} })
	var wg sync.WaitGroup
	for range 64 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			e.kick()
		}()
	}
	wg.Wait()
	if len(e.wake) != 1 {
		t.Fatalf("应只保留一个信号，实际 %d", len(e.wake))
	}
}

// 保存设置后唤醒调度循环（例如开启监控）；保存失败时不唤醒。
func TestPutSettingsKicks(t *testing.T) {
	st, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m := &Module{store: st}
	m.cfg.Settings = Settings{Enable: false, Concurrency: 1, RetentionDays: 7, MaxStorageMB: 10}
	m.eng = newEngine(m.snapshot)
	put := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPut, "/settings", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		m.handlePutSettings(rec, req)
		return rec
	}
	rec := put(`{"enable":true,"concurrency":2,"retentionDays":7,"maxStorageMB":10}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("保存设置失败: %d %s", rec.Code, rec.Body.String())
	}
	if len(m.eng.wake) != 1 {
		t.Fatal("保存设置后应唤醒调度循环")
	}
	<-m.eng.wake
	rec = put(`{"concurrency":100000}`)
	if rec.Code == http.StatusOK || len(m.eng.wake) != 0 {
		t.Fatalf("无效设置不应保存也不应唤醒: %d", rec.Code)
	}
}
