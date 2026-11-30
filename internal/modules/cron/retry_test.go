package cron

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/webhook"
)

// collectEvents 订阅事件总线，返回收到的 cron.failed 事件通道。
func collectEvents(t *testing.T) chan events.Event {
	t.Helper()
	ch := make(chan events.Event, 16)
	unsub := events.Subscribe(func(e events.Event) {
		if e.Type == events.CronFailed {
			ch <- e
		}
	})
	t.Cleanup(unsub)
	return ch
}

func fastRetry(t *testing.T) {
	t.Helper()
	old := retryUnit
	retryUnit = time.Millisecond
	t.Cleanup(func() { retryUnit = old })
}

func expectNoEvent(t *testing.T, ch chan events.Event) {
	t.Helper()
	select {
	case e := <-ch:
		t.Fatalf("不应发布事件: %+v", e)
	case <-time.After(200 * time.Millisecond):
	}
}

func TestValidateRetryBounds(t *testing.T) {
	base := Task{Name: "a", Spec: "@daily", Command: "true"}
	ok := base
	ok.Retries = 3
	if err := ok.Validate(); err != nil || ok.RetryInterval != defaultRetryInterval {
		t.Fatalf("开启重试未填间隔应取默认值: err=%v interval=%d", err, ok.RetryInterval)
	}
	keep := base
	keep.Retries, keep.RetryInterval = 2, 45
	if err := keep.Validate(); err != nil || keep.RetryInterval != 45 {
		t.Fatalf("已填间隔应保留: err=%v interval=%d", err, keep.RetryInterval)
	}
	off := base
	off.RetryInterval = 30
	if err := off.Validate(); err != nil || off.RetryInterval != 0 {
		t.Fatalf("不重试时间隔应清零: err=%v interval=%d", err, off.RetryInterval)
	}
	edge := base
	edge.Retries, edge.RetryInterval = maxRetries, maxRetryInterval
	if err := edge.Validate(); err != nil {
		t.Fatalf("上限值应合法: %v", err)
	}
	for i, bad := range []Task{
		{Retries: -1}, {Retries: maxRetries + 1}, {Retries: 1, RetryInterval: -1}, {Retries: 1, RetryInterval: maxRetryInterval + 1},
	} {
		task := base
		task.Retries, task.RetryInterval = bad.Retries, bad.RetryInterval
		if err := task.Validate(); err == nil {
			t.Errorf("第 %d 个越界配置未报错", i)
		}
	}
}

func TestRetrySucceedsOnThirdAttempt(t *testing.T) {
	fastRetry(t)
	ev := collectEvents(t)
	m := newModule(t)
	counter := filepath.Join(t.TempDir(), "n")
	cmd := fmt.Sprintf(`echo x >> %q; n=$(wc -l < %q); [ "$n" -ge 3 ] || { echo "fail $n"; exit 1; }; echo done`, counter, counter)
	m.cfg.Tasks = []Task{{Key: "r", Name: "retry", Spec: "@daily", Command: cmd, Retries: 3, RetryInterval: 1}}
	m.execute("r", false)
	h := m.history["r"]
	if len(h) != 1 || !h[0].OK || h[0].Attempts != 3 {
		t.Fatalf("应在第 3 次成功且只记一条历史: %+v", h)
	}
	if !strings.Contains(h[0].Output, "第 1 次尝试失败") || !strings.Contains(h[0].Output, "第 2 次尝试失败") || !strings.Contains(h[0].Output, "done") {
		t.Fatalf("历史应保留各次失败摘要与最终输出: %q", h[0].Output)
	}
	if m.running["r"] {
		t.Fatal("执行结束后应清除运行标记")
	}
	expectNoEvent(t, ev)
}

func TestRetryExhaustedPublishesOnce(t *testing.T) {
	fastRetry(t)
	ev := collectEvents(t)
	m := newModule(t)
	counter := filepath.Join(t.TempDir(), "n")
	m.cfg.Tasks = []Task{{Key: "r", Name: "always-fail", Spec: "@daily", Command: fmt.Sprintf(`echo x >> %q; echo boom; exit 2`, counter), Retries: 2, RetryInterval: 1}}
	m.execute("r", false)
	h := m.history["r"]
	if len(h) != 1 || h[0].OK || h[0].Attempts != 3 {
		t.Fatalf("应尝试 3 次后失败: %+v", h)
	}
	b, _ := os.ReadFile(counter)
	if n := strings.Count(string(b), "x"); n != 3 {
		t.Fatalf("命令应执行 3 次，实际 %d", n)
	}
	select {
	case e := <-ev:
		if e.Level != events.LevelError || e.Source != "always-fail" || e.Fields["attempts"] != "3" || !strings.Contains(e.Fields["error"], "boom") {
			t.Fatalf("事件内容不对: %+v", e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("最终失败应发布 cron.failed")
	}
	expectNoEvent(t, ev)
}

func TestFailureWithoutRetryPublishes(t *testing.T) {
	ev := collectEvents(t)
	m := newModule(t)
	m.cfg.Tasks = []Task{{Key: "f", Name: "once", Spec: "@daily", Command: "echo bad; exit 1"}}
	m.execute("f", false)
	h := m.history["f"]
	if len(h) != 1 || h[0].OK || h[0].Attempts != 1 {
		t.Fatalf("不重试时应只尝试一次: %+v", h)
	}
	select {
	case e := <-ev:
		if e.Fields["attempts"] != "1" || !strings.Contains(e.Title, "once") {
			t.Fatalf("事件内容不对: %+v", e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("失败应发布 cron.failed")
	}
}

func TestMuteFailSuppressesNotification(t *testing.T) {
	fastRetry(t)
	ev := collectEvents(t)
	m := newModule(t)
	m.cfg.Tasks = []Task{
		{Key: "q", Name: "quiet", Spec: "@daily", Command: "exit 1", Retries: 1, RetryInterval: 1, MuteFail: true},
		{Key: "l", Name: "loud", Spec: "@daily", Command: "exit 1"},
	}
	m.execute("q", false)
	h := m.history["q"]
	if len(h) != 1 || h[0].OK || h[0].Attempts != 2 {
		t.Fatalf("关闭通知不影响重试与历史: %+v", h)
	}
	expectNoEvent(t, ev)
	m.execute("l", false)
	select {
	case e := <-ev:
		if e.Source != "loud" {
			t.Fatalf("只应通知未关闭的任务: %+v", e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("默认任务失败应通知")
	}
	expectNoEvent(t, ev)
}

func TestSuccessPublishesNothing(t *testing.T) {
	ev := collectEvents(t)
	m := newModule(t)
	m.cfg.Tasks = []Task{{Key: "s", Name: "ok", Spec: "@daily", Command: "true", Retries: 2, RetryInterval: 1}}
	m.execute("s", false)
	if h := m.history["s"]; len(h) != 1 || !h[0].OK || h[0].Attempts != 1 {
		t.Fatalf("成功应只尝试一次: %+v", h)
	}
	expectNoEvent(t, ev)
}

func TestManualFailureDoesNotNotify(t *testing.T) {
	fastRetry(t)
	ev := collectEvents(t)
	m := newModule(t)
	m.cfg.Tasks = []Task{{Key: "m", Name: "manual", Spec: "@daily", Command: "exit 1", Retries: 1, RetryInterval: 1}}
	m.execute("m", true)
	h := m.history["m"]
	if len(h) != 1 || h[0].OK || !h[0].Manual || h[0].Attempts != 2 {
		t.Fatalf("手动执行同样重试: %+v", h)
	}
	expectNoEvent(t, ev)
}

func TestHTTPTaskRetry(t *testing.T) {
	fastRetry(t)
	ev := collectEvents(t)
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) < 3 {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("pong"))
	}))
	defer srv.Close()
	m := newModule(t)
	m.cfg.Tasks = []Task{{Key: "h", Name: "hook", Spec: "@daily", Type: TypeHTTP, HTTP: webhook.Config{Enable: true, URL: srv.URL, Method: "GET"}, Retries: 3, RetryInterval: 1}}
	m.execute("h", false)
	h := m.history["h"]
	if len(h) != 1 || !h[0].OK || h[0].Attempts != 3 || !strings.Contains(h[0].Output, "pong") || hits.Load() != 3 {
		t.Fatalf("HTTP 任务应在第 3 次成功: hits=%d %+v", hits.Load(), h)
	}
	expectNoEvent(t, ev)
}

// 删除、停用或修改任务会立即结束按旧配置进行中的重试（间隔再长也不等），不发失败通知；任务已删除时不留执行历史。
func TestRetryAbortedWhenTaskChanged(t *testing.T) {
	old := retryUnit
	retryUnit = time.Hour
	defer func() { retryUnit = old }()
	for _, tc := range []struct {
		name    string
		change  func(m *Module)
		history int
	}{
		{"删除", func(m *Module) { m.cfg.Tasks = nil; m.abortLocked("d"); delete(m.history, "d") }, 0},
		{"停用", func(m *Module) { m.cfg.Tasks[0].Enable = false; m.changedLocked("d") }, 1},
		{"修改", func(m *Module) { m.cfg.Tasks[0].Command = "true"; m.changedLocked("d") }, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ev := collectEvents(t)
			m := newModule(t)
			m.cfg.Tasks = []Task{{Key: "d", Name: "gone", Enable: true, Spec: "@daily", Command: "exit 1", Retries: 5, RetryInterval: 3600}}
			done := make(chan struct{})
			go func() { m.execute("d", false); close(done) }()
			deadline := time.Now().Add(3 * time.Second)
			for {
				m.mu.Lock()
				_, ok := m.aborts["d"]
				m.mu.Unlock()
				if ok || time.Now().After(deadline) {
					break
				}
				time.Sleep(5 * time.Millisecond)
			}
			time.Sleep(100 * time.Millisecond)
			m.mu.Lock()
			tc.change(m)
			m.mu.Unlock()
			select {
			case <-done:
			case <-time.After(3 * time.Second):
				t.Fatal("重试应立即终止")
			}
			m.mu.Lock()
			h := m.history["d"]
			running := m.running["d"]
			_, left := m.aborts["d"]
			m.mu.Unlock()
			if running || left {
				t.Fatalf("执行结束后应清除运行标记与取消通道: running=%v abort=%v", running, left)
			}
			if len(h) != tc.history {
				t.Fatalf("执行历史应有 %d 条: %+v", tc.history, h)
			}
			if tc.history > 0 && (h[0].OK || h[0].Attempts != 1 || !strings.Contains(h[0].Output, "重试已取消")) {
				t.Fatalf("应记录一次失败并注明取消: %+v", h)
			}
			expectNoEvent(t, ev)
		})
	}
}

func TestStopInterruptsRetryWait(t *testing.T) {
	old := retryUnit
	retryUnit = time.Hour
	defer func() { retryUnit = old }()
	m := newModule(t)
	m.cfg.Tasks = []Task{{Key: "s", Name: "slow", Enable: true, Spec: "@daily", Command: "exit 1", Retries: 2, RetryInterval: 3600}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := m.Start(ctx); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); m.execute("s", false) }()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		m.mu.Lock()
		r := m.running["s"]
		m.mu.Unlock()
		if r {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(100 * time.Millisecond)
	stopped := make(chan struct{})
	go func() { _ = m.Stop(); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(3 * time.Second):
		t.Fatal("Stop 应让重试等待立即结束")
	}
	finished := make(chan struct{})
	go func() { wg.Wait(); close(finished) }()
	select {
	case <-finished:
	case <-time.After(3 * time.Second):
		t.Fatal("Stop 后执行协程应退出")
	}
}

func TestSkipWhileRunningDuringRetry(t *testing.T) {
	old := retryUnit
	retryUnit = 100 * time.Millisecond
	defer func() { retryUnit = old }()
	m := newModule(t)
	counter := filepath.Join(t.TempDir(), "n")
	m.cfg.Tasks = []Task{{Key: "k", Name: "busy", Spec: "@daily", Command: fmt.Sprintf(`echo x >> %q; exit 1`, counter), Retries: 2, RetryInterval: 1}}
	done := make(chan struct{})
	go func() { m.execute("k", false); close(done) }()
	time.Sleep(50 * time.Millisecond)
	m.execute("k", false) // 重试期间到点触发的同一任务应被跳过
	<-done
	b, _ := os.ReadFile(counter)
	if n := strings.Count(string(b), "x"); n != 3 {
		t.Fatalf("重试期间不应并发再起一次，命令执行 %d 次", n)
	}
	if len(m.history["k"]) != 1 {
		t.Fatalf("应只有一条历史: %+v", m.history["k"])
	}
}

// HTTP 任务连接失败时，执行历史与失败通知不带地址中的路径和查询串（常含令牌）
func TestHTTPErrorRedactsURL(t *testing.T) {
	fastRetry(t)
	ev := collectEvents(t)
	m := newModule(t)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	target := "http://" + addr + "/bot123:SECRETTOKEN/sendMessage?key=SECRETKEY"
	m.cfg.Tasks = []Task{{Key: "h", Name: "hook", Spec: "@daily", Type: TypeHTTP, HTTP: webhook.Config{Enable: true, URL: target, Method: "GET"}}}
	m.execute("h", false)
	h := m.history["h"]
	if len(h) != 1 || h[0].OK || !strings.Contains(h[0].Output, addr) || strings.Contains(h[0].Output, "SECRET") {
		t.Fatalf("执行历史应只含主机: %+v", h)
	}
	select {
	case e := <-ev:
		if strings.Contains(e.Message+e.Fields["error"], "SECRET") {
			t.Fatalf("失败通知不应含地址中的密钥: %+v", e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("应发布失败事件")
	}
}
