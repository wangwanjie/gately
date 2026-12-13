package cloudflared

import (
	"context"
	"io"
	"log"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

// TestRealQuickTunnel 用真实 cloudflared 的快速隧道（无需账号）验证边缘连接数。
// 仅在设置 CF_TEST_BIN（cloudflared 二进制路径）时运行；可选 CF_TEST_BLOCK / CF_TEST_UNBLOCK
// 为切断与恢复到边缘 7844 端口的 shell 命令，用来制造断线重连。
func TestRealQuickTunnel(t *testing.T) {
	bin := os.Getenv("CF_TEST_BIN")
	if bin == "" {
		t.Skip("未设置 CF_TEST_BIN")
	}
	store, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m := New()
	if err := m.Init(module.Env{Store: store, Logs: logbuf.New(100, log.New(io.Discard, "", 0))}); err != nil {
		t.Fatal(err)
	}
	m.cfg.Settings.BinPath = bin
	tn := Tunnel{Key: "k", Name: "e2e", Enable: true, Mode: ModeQuick, Service: "http://127.0.0.1:1"}
	// 设置 CF_TEST_TOKEN 时改测令牌隧道（通常 4 条连接）
	if tok := os.Getenv("CF_TEST_TOKEN"); tok != "" {
		tn = Tunnel{Key: "k", Name: "e2e", Enable: true, Mode: ModeToken, Token: tok}
	}
	m.cfg.Tunnels = []Tunnel{tn}
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer m.Stop()

	// 取接口值、日志集合值、旧算法（注册事件累计）三者对照
	sample := func() (api, set int, url string) {
		m.mu.Lock()
		defer m.mu.Unlock()
		v := m.viewLocked(&m.cfg.Tunnels[0])
		rt := m.runs["k"]
		rt.mu.Lock()
		defer rt.mu.Unlock()
		return v.Connections, rt.conns, v.URL
	}
	wait := func(want int, d time.Duration) bool {
		end := time.Now().Add(d)
		for time.Now().Before(end) {
			if api, _, _ := sample(); api == want {
				return true
			}
			time.Sleep(time.Second)
		}
		return false
	}
	// 快速隧道只建立 1 条连接，令牌隧道通常是 4 条：等连接出现并稳定后取基线
	first := 1
	if tn.Mode == ModeToken {
		first = 4
	}
	if !wait(first, 90*time.Second) {
		api, set, url := sample()
		t.Fatalf("90 秒内没有连接：接口/页面=%d 日志集合=%d url=%q", api, set, url)
	}
	time.Sleep(15 * time.Second)
	base, set, url := sample()
	t.Logf("已建立：基线=%d 日志集合=%d url=%s", base, set, url)

	block, unblock := os.Getenv("CF_TEST_BLOCK"), os.Getenv("CF_TEST_UNBLOCK")
	if block == "" {
		return
	}
	run := func(c string) {
		if out, err := exec.Command("sh", "-c", c).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", c, err, out)
		}
	}
	defer func() {
		if unblock != "" {
			_ = exec.Command("sh", "-c", unblock).Run()
		}
	}()
	run(block)
	// 切断后连接应降下来（接口/页面），观察 70 秒
	minAPI := base
	for i := 0; i < 70; i++ {
		time.Sleep(time.Second)
		a, s, _ := sample()
		if a < minAPI {
			minAPI = a
		}
		if i%10 == 0 {
			t.Logf("切断中 t=%ds 页面=%d 日志集合=%d", i, a, s)
		}
	}
	run(unblock)
	// 恢复后应回到基线，且期间从不超过基线
	maxAPI := 0
	back := false
	for i := 0; i < 120; i++ {
		time.Sleep(time.Second)
		a, s, _ := sample()
		if a > maxAPI {
			maxAPI = a
		}
		if s > base || a > base {
			t.Fatalf("连接数超过基线 %d：页面=%d 日志集合=%d", base, a, s)
		}
		if a == base && i > 3 {
			back = true
			break
		}
	}
	t.Logf("切断期间最低=%d 恢复后最高=%d 已恢复=%v", minAPI, maxAPI, back)
	if minAPI >= base {
		t.Error("切断后页面连接数没有下降")
	}
	if !back {
		t.Error("恢复后连接数没有回到基线")
	}
}
