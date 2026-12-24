package ddns

import (
	"context"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/dnsprovider"
	"github.com/wangwanjie/gately/internal/module"
)

// stubLookups 替换本机与公共 DNS 解析。
func stubLookups(t *testing.T, sys, pub lookupFunc) {
	t.Helper()
	oldS, oldP := systemLookup, publicLookup
	systemLookup, publicLookup = sys, pub
	t.Cleanup(func() { systemLookup, publicLookup = oldS, oldP })
}

func answer(ips ...string) lookupFunc {
	return func(context.Context, string, string) ([]net.IP, error) {
		var out []net.IP
		for _, s := range ips {
			out = append(out, net.ParseIP(s))
		}
		return out, nil
	}
}

func failWith(err error) lookupFunc {
	return func(context.Context, string, string) ([]net.IP, error) {
		return nil, err
	}
}

var (
	errTimeout  = &net.DNSError{Err: "i/o timeout", Name: "x", IsTimeout: true}
	errNotFound = &net.DNSError{Err: "no such host", Name: "x", IsNotFound: true}
)

func TestCheckRecord(t *testing.T) {
	const want = "203.0.113.1"
	cases := []struct {
		name     string
		sys, pub lookupFunc
		id       string
		resolved string
	}{
		{"本机 DNS 解析正确", answer(want), failWith(errTimeout), "ddns.match", want},
		// 用户反馈：本机 DNS 偶发超时，记录实际存在，公共 DNS 复查后不应报“无法解析”
		{"本机 DNS 超时、公共 DNS 正确", failWith(errTimeout), answer(want), "ddns.match", want},
		{"本机 DNS 缓存旧值、公共 DNS 正确", answer("198.51.100.9"), answer(want), "ddns.match", want},
		{"两边都是旧值", answer("198.51.100.9"), answer("198.51.100.9"), "ddns.mismatch", "198.51.100.9"},
		{"本机超时、公共是旧值", failWith(errTimeout), answer("198.51.100.9"), "ddns.mismatch", "198.51.100.9"},
		{"记录不存在", failWith(errNotFound), failWith(errNotFound), "ddns.unresolved", ""},
		{"本机超时、公共答复不存在", failWith(errTimeout), failWith(errNotFound), "ddns.unresolved", ""},
		{"都没有答复", failWith(errTimeout), failWith(errTimeout), "ddns.lookupFailed", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stubLookups(t, c.sys, c.pub)
			r := checkRecord(context.Background(), "nas.example.com", "ip4", want)
			if r.ID != c.id || r.Params["resolved"] != c.resolved {
				t.Fatalf("结果 %s %v，期望 %s resolved=%q", r.ID, r.Params, c.id, c.resolved)
			}
			if c.id == "ddns.lookupFailed" && r.Params["error"] != "timeout" {
				t.Fatalf("应带上错误原因: %v", r.Params)
			}
		})
	}
}

func TestCheckRecordWildcard(t *testing.T) {
	// 群反馈：动态域名只配置了 *.example.com，自检直接解析「*.example.com」一直报无法解析；
	// 应改为查询泛域名下的一个子域名，结果里仍展示用户配置的泛域名
	const want = "203.0.113.1"
	var asked atomic.Value
	byName := func(_ context.Context, _ string, host string) ([]net.IP, error) {
		asked.Store(host)
		if host == "*.example.com" {
			return nil, errNotFound
		}
		return []net.IP{net.ParseIP(want)}, nil
	}
	stubLookups(t, byName, failWith(errTimeout))
	r := checkRecord(context.Background(), "*.example.com", "ip4", want)
	if r.ID != "ddns.match" || r.Params["domain"] != "*.example.com" {
		t.Fatalf("泛域名应按子域名检查: %+v", r)
	}
	if got := asked.Load(); got != "gately-selfcheck.example.com" {
		t.Fatalf("实际查询 %v", got)
	}
	for in, out := range map[string]string{"*.a.example.com": "gately-selfcheck.a.example.com", "nas.example.com": "nas.example.com", "example.com": "example.com"} {
		if got := probeName(in); got != out {
			t.Fatalf("probeName(%q)=%q，期望 %q", in, got, out)
		}
	}
}

func TestCheckRecordIPv6Format(t *testing.T) {
	// 期望值与解析结果写法不同（压缩/展开）也算匹配
	stubLookups(t, answer("2001:0db8:0000:0000:0000:0000:0000:0001"), failWith(errTimeout))
	r := checkRecord(context.Background(), "nas.example.com", "ip6", "2001:db8::1")
	if r.ID != "ddns.match" {
		t.Fatalf("应匹配: %+v", r)
	}
}

func TestSelfCheckConcurrentAndOrdered(t *testing.T) {
	m := newTestModule(t)
	task := sampleTask()
	task.Records = nil
	subs := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p"}
	for _, s := range subs {
		task.Records = append(task.Records, Record{Key: s, Enable: true, Zone: "example.com", Sub: s, Type: "A", Value: VarIPv4})
	}
	// 大小写不同的同一域名只检查一次
	task.Records = append(task.Records, Record{Key: "dup", Enable: true, Zone: "Example.com", Sub: "A", Type: "A", Value: VarIPv4})
	m.cfg.Tasks = []Task{task}

	var inflight, peak atomic.Int32
	slow := func(ctx context.Context, _, _ string) ([]net.IP, error) {
		n := inflight.Add(1)
		defer inflight.Add(-1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
		return []net.IP{net.ParseIP("203.0.113.1")}, nil
	}
	stubLookups(t, slow, failWith(errTimeout))

	start := time.Now()
	out := m.SelfCheck(context.Background(), module.CheckEnv{PublicIPv4: "203.0.113.1"})
	if len(out) != len(subs) {
		t.Fatalf("结果数 %d，期望 %d", len(out), len(subs))
	}
	for i, s := range subs {
		if out[i].ID != "ddns.match" || out[i].Params["domain"] != s+".example.com" {
			t.Fatalf("第 %d 项 %+v", i, out[i])
		}
	}
	if peak.Load() < 2 || peak.Load() > selfCheckWorkers {
		t.Fatalf("并发数 %d 应在 2..%d 之间", peak.Load(), selfCheckWorkers)
	}
	if time.Since(start) > time.Duration(len(subs))*50*time.Millisecond {
		t.Fatalf("应并发解析，耗时 %v", time.Since(start))
	}
}

// issue 226：域名经 CDN 代理或在内网改写解析时，解析结果与本机地址不同属于正常情况。
func TestSelfCheckProxiedAndIgnoreKey(t *testing.T) {
	on, off := true, false
	mk := func(provider, extra string, proxied *bool) Task {
		task := sampleTask()
		task.Provider, task.CredentialKey = provider, ""
		task.Credentials = dnsprovider.Credentials{Extra: map[string]string{"proxied": extra}}
		task.Records = []Record{{Key: "r", Enable: true, Zone: "Example.com", Sub: "nas", Type: "A", Value: VarIPv4, Proxied: proxied}}
		return task
	}
	const want, cdn, key = "203.0.113.1", "198.51.100.9", "ddns.mismatch|ip4|nas.example.com"
	cases := []struct {
		name        string
		task        Task
		ip, id, key string
	}{
		{"记录开启代理", mk("cloudflare", "", &on), cdn, "ddns.proxied", ""},
		{"跟随凭据开启代理", mk("cloudflare", "true", nil), cdn, "ddns.proxied", ""},
		{"记录关闭代理优先于凭据", mk("cloudflare", "true", &off), cdn, "ddns.mismatch", key},
		{"服务商不支持代理", mk("alidns", "true", nil), cdn, "ddns.mismatch", key},
		{"解析一致时没有可忽略的内容", mk("alidns", "", nil), want, "ddns.match", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := newTestModule(t)
			m.cfg.Tasks = []Task{c.task}
			stubLookups(t, answer(c.ip), answer(c.ip))
			out := m.SelfCheck(context.Background(), module.CheckEnv{PublicIPv4: want})
			if len(out) != 1 || out[0].ID != c.id || out[0].Key != c.key {
				t.Fatalf("结果 %+v，期望 %s key=%q", out, c.id, c.key)
			}
		})
	}
	// 开启代理的域名完全无法解析时仍要提示
	m := newTestModule(t)
	m.cfg.Tasks = []Task{mk("cloudflare", "", &on)}
	stubLookups(t, failWith(errNotFound), failWith(errNotFound))
	if out := m.SelfCheck(context.Background(), module.CheckEnv{PublicIPv4: want}); out[0].ID != "ddns.unresolved" || out[0].Key != "" {
		t.Fatalf("无法解析应照常提示: %+v", out)
	}
}
