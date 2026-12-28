package dnsprovider

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"testing"

	legoduck "github.com/go-acme/lego/v4/providers/dns/duckdns"
	"golang.org/x/net/dns/dnsmessage"
)

// fakeDuck 模拟 DuckDNS 的更新接口与权威 DNS：每个域名各一条 A、AAAA、TXT，clear 同时清除 A 与 AAAA。
type fakeDuck struct {
	mu          sync.Mutex
	a, aaaa     string
	txt         string
	queries     []string
	notAuth     bool // 应答不带权威标志，模拟 DNS 被本地网络接管
	failRestore bool // 清除后的更新返回 KO
	staleDNS    bool // DNS 始终返回初始地址，模拟权威服务器还没有同步
	oldA, old6  string
}

func (f *fakeDuck) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	q := r.URL.Query()
	f.queries = append(f.queries, r.URL.RawQuery)
	if q.Get("token") != "tok" || q.Get("domains") != "foo" {
		_, _ = w.Write([]byte("KO"))
		return
	}
	_, isTXT := q["txt"]
	switch {
	case isTXT && q.Get("clear") == "true":
		f.txt = ""
	case isTXT:
		f.txt = q.Get("txt")
	case q.Get("clear") == "true":
		f.a, f.aaaa = "", ""
	case f.failRestore:
		_, _ = w.Write([]byte("KO"))
		return
	default:
		if q.Get("ipv6") != "" {
			f.aaaa = q.Get("ipv6")
		}
		if q.Get("ip") != "" {
			f.a = q.Get("ip")
		}
	}
	_, _ = w.Write([]byte("OK"))
}

// serveDNS 启动权威 DNS，返回监听地址。
func (f *fakeDuck) serveDNS(t *testing.T) string {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	f.oldA, f.old6 = f.a, f.aaaa
	go func() {
		buf := make([]byte, 1500)
		for {
			n, addr, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			var m dnsmessage.Message
			if m.Unpack(buf[:n]) != nil || len(m.Questions) != 1 {
				continue
			}
			f.mu.Lock()
			q := m.Questions[0]
			a, v6 := f.a, f.aaaa
			if f.staleDNS {
				a, v6 = f.oldA, f.old6
			}
			m.Response, m.Authoritative = true, !f.notAuth
			h := dnsmessage.ResourceHeader{Name: q.Name, Type: q.Type, Class: dnsmessage.ClassINET, TTL: 60}
			switch {
			case a == "" && v6 == "":
				m.RCode = dnsmessage.RCodeNameError
			case q.Type == dnsmessage.TypeA && a != "":
				m.Answers = []dnsmessage.Resource{{Header: h, Body: &dnsmessage.AResource{A: netip.MustParseAddr(a).As4()}}}
			case q.Type == dnsmessage.TypeAAAA && v6 != "":
				m.Answers = []dnsmessage.Resource{{Header: h, Body: &dnsmessage.AAAAResource{AAAA: netip.MustParseAddr(v6).As16()}}}
			}
			f.mu.Unlock()
			if out, err := m.Pack(); err == nil {
				_, _ = pc.WriteTo(out, addr)
			}
		}
	}()
	return pc.LocalAddr().String()
}

func newDuck(t *testing.T, f *fakeDuck) *duckdns {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	p, err := New("duckdns", Credentials{Secret: "tok"}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	d := p.(*duckdns)
	d.endpoint, d.nameservers = srv.URL, []string{f.serveDNS(t)}
	return d
}

func duckRec(typ, value string) Record {
	return Record{Zone: "duckdns.org", Sub: "foo", Type: typ, Value: value}
}

// 验证记录写到账号域名上，新值覆盖旧值；清除 TXT 不影响地址。
func TestDuckDNSTXT(t *testing.T) {
	f := &fakeDuck{a: "192.0.2.1", aaaa: "2001:db8::1"}
	d := newDuck(t, f)
	tp, err := AsTXT(d)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, c := range []struct{ zone, sub string }{
		{"duckdns.org", "_acme-challenge.foo"},
		{"duckdns.org", "_acme-challenge.a.b.foo"},
		{"foo.duckdns.org", "_acme-challenge"},
		// 其他域名把 _acme-challenge 用 CNAME 委派到 foo.duckdns.org
		{"duckdns.org", "foo"},
	} {
		if err := tp.AddTXT(ctx, c.zone, c.sub, "v1"); err != nil {
			t.Fatalf("%v: %v", c, err)
		}
		if err := tp.AddTXT(ctx, c.zone, c.sub, "v-_2"); err != nil || f.txt != "v-_2" {
			t.Fatalf("%v: 新值应覆盖旧值: %q %v", c, f.txt, err)
		}
		if err := tp.DeleteTXT(ctx, c.zone, c.sub, "v-_2"); err != nil || f.txt != "" {
			t.Fatalf("%v: 应清除 TXT: %q %v", c, f.txt, err)
		}
	}
	if f.a != "192.0.2.1" || f.aaaa != "2001:db8::1" {
		t.Fatalf("TXT 操作不应影响地址: %q %q", f.a, f.aaaa)
	}
	n := len(f.queries)
	for _, c := range []struct{ zone, sub string }{{"example.com", "_acme-challenge"}, {"duckdns.org", "_acme-challenge"}, {"duckdns.org", "@"}} {
		if err := tp.AddTXT(ctx, c.zone, c.sub, "v"); err == nil {
			t.Fatalf("%v 不是 DuckDNS 域名，应报错", c)
		}
	}
	if len(f.queries) != n {
		t.Fatal("域名无效时不应发出请求")
	}
	if m, _ := Lookup("duckdns"); !m.SupportsDelete || !SupportsTXT("duckdns") {
		t.Fatal("应声明支持证书验证与删除")
	}
}

// clear 会同时清除 A 与 AAAA：只删一种时另一种要保留，两种都删时不能把先删的恢复回去。
func TestDuckDNSDelete(t *testing.T) {
	ctx := context.Background()
	const v4, v6 = "192.0.2.1", "2001:db8::1"
	t.Run("只有 A", func(t *testing.T) {
		f := &fakeDuck{a: v4}
		if n, err := Delete(ctx, newDuck(t, f), duckRec("A", v4)); err != nil || n != 1 || f.a != "" {
			t.Fatalf("%d %v %q", n, err, f.a)
		}
	})
	t.Run("删 A 保留 AAAA", func(t *testing.T) {
		f := &fakeDuck{a: v4, aaaa: v6}
		if n, err := Delete(ctx, newDuck(t, f), duckRec("A", v4)); err != nil || n != 1 || f.a != "" || f.aaaa != v6 {
			t.Fatalf("%d %v a=%q aaaa=%q", n, err, f.a, f.aaaa)
		}
	})
	t.Run("删 AAAA 保留 A", func(t *testing.T) {
		f := &fakeDuck{a: v4, aaaa: v6}
		if n, err := Delete(ctx, newDuck(t, f), duckRec("AAAA", v6)); err != nil || n != 1 || f.aaaa != "" || f.a != v4 {
			t.Fatalf("%d %v a=%q aaaa=%q", n, err, f.a, f.aaaa)
		}
	})
	t.Run("先后删除两种且 DNS 未更新", func(t *testing.T) {
		f := &fakeDuck{a: v4, aaaa: v6, staleDNS: true}
		d := newDuck(t, f)
		for _, r := range []Record{duckRec("A", v4), duckRec("AAAA", v6)} {
			if n, err := Delete(ctx, d, r); err != nil || n != 1 {
				t.Fatalf("%s: %d %v", r.Type, n, err)
			}
		}
		if f.a != "" || f.aaaa != "" {
			t.Fatalf("两种地址都应删除: a=%q aaaa=%q", f.a, f.aaaa)
		}
	})
	t.Run("记录不存在", func(t *testing.T) {
		f := &fakeDuck{}
		if n, err := Delete(ctx, newDuck(t, f), duckRec("A", v4)); err != nil || n != 0 || len(f.queries) != 0 {
			t.Fatalf("%d %v %v", n, err, f.queries)
		}
	})
	t.Run("值不一致", func(t *testing.T) {
		f := &fakeDuck{a: "192.0.2.9"}
		if _, err := Delete(ctx, newDuck(t, f), duckRec("A", v4)); err == nil || len(f.queries) != 0 {
			t.Fatalf("值不一致时不应清除: %v %v", err, f.queries)
		}
	})
	t.Run("非权威应答", func(t *testing.T) {
		f := &fakeDuck{a: v4, aaaa: v6, notAuth: true}
		if _, err := Delete(ctx, newDuck(t, f), duckRec("A", v4)); err == nil || len(f.queries) != 0 || f.aaaa != v6 {
			t.Fatalf("应答不可信时不应清除: %v %v", err, f.queries)
		}
	})
	t.Run("下级名称不能单独删除", func(t *testing.T) {
		f := &fakeDuck{a: v4}
		r := duckRec("A", v4)
		r.Sub = "www.foo"
		if _, err := Delete(ctx, newDuck(t, f), r); err == nil || len(f.queries) != 0 || f.a != v4 {
			t.Fatalf("不应清除账号域名的地址: %v %v", err, f.queries)
		}
	})
	t.Run("恢复失败要报错", func(t *testing.T) {
		f := &fakeDuck{a: v4, aaaa: v6, failRestore: true}
		if _, err := Delete(ctx, newDuck(t, f), duckRec("A", v4)); err == nil || !strings.Contains(err.Error(), v6) {
			t.Fatalf("应提示需要手动恢复的地址: %v", err)
		}
	})
}

// 错误信息不带令牌；连接失败仍可识别为可重试，KO 不重试。
func TestDuckDNSErrorRedacted(t *testing.T) {
	const tok = "0000-secret-token"
	d := &duckdns{token: tok, hc: http.DefaultClient, endpoint: "http://127.0.0.1:1/update"}
	_, err := d.Upsert(context.Background(), duckRec("A", "192.0.2.1"))
	if err == nil || strings.Contains(err.Error(), tok) || !IsRetryable(err) {
		t.Fatalf("连接失败: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("txt") != "" {
			w.WriteHeader(502)
			return
		}
		_, _ = w.Write([]byte("KO"))
	}))
	defer srv.Close()
	d.endpoint = srv.URL
	if _, err := d.Upsert(context.Background(), duckRec("A", "192.0.2.1")); err == nil || IsRetryable(err) || !strings.Contains(err.Error(), "KO") {
		t.Fatalf("KO: %v", err)
	}
	var he *HTTPError
	if err := d.AddTXT(context.Background(), "duckdns.org", "foo", "v"); !errors.As(err, &he) || he.Status != 502 {
		t.Fatalf("应返回 HTTP 状态码: %v", err)
	}
}

// recordTransport 记录请求的查询参数并返回 OK。
type recordTransport struct{ got []url.Values }

func (r *recordTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r.got = append(r.got, req.URL.Query())
	return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("OK")), Request: req}, nil
}

// 没有真实账号可用，以 lego 的 DuckDNS 实现为参照：写入与清除 TXT 的请求参数应一致。
func TestDuckDNSMatchesLego(t *testing.T) {
	const domain, keyAuth = "foo.duckdns.org", "token.thumbprint"
	// lego 默认会联网查询 CNAME，关闭后测试不依赖网络
	t.Setenv("LEGO_DISABLE_CNAME_SUPPORT", "true")
	want, got := &recordTransport{}, &recordTransport{}
	cfg := legoduck.NewDefaultConfig()
	cfg.Token, cfg.HTTPClient = "tok", &http.Client{Transport: want}
	lp, err := legoduck.NewDNSProviderConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := lp.Present(domain, "", keyAuth); err != nil {
		t.Fatal(err)
	}
	if err := lp.CleanUp(domain, "", keyAuth); err != nil {
		t.Fatal(err)
	}

	// 粘贴令牌时带入的首尾空白应去掉
	p, err := New("duckdns", Credentials{Secret: " tok\n"}, &http.Client{Transport: got})
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(keyAuth))
	value := base64.RawURLEncoding.EncodeToString(sum[:])
	d := p.(*duckdns)
	if err := d.AddTXT(context.Background(), "duckdns.org", "_acme-challenge.foo", value); err != nil {
		t.Fatal(err)
	}
	if err := d.DeleteTXT(context.Background(), "duckdns.org", "_acme-challenge.foo", value); err != nil {
		t.Fatal(err)
	}
	if len(want.got) != 2 || len(got.got) != 2 {
		t.Fatalf("请求数: lego %d，Gately %d", len(want.got), len(got.got))
	}
	for i := range want.got {
		w := want.got[i]
		// lego 传完整域名，接口两种写法都接受；写入时的 clear=false 等同不传
		w.Set("domains", strings.TrimSuffix(w.Get("domains"), ".duckdns.org"))
		if w.Get("clear") == "false" {
			w.Del("clear")
		}
		if w.Encode() != got.got[i].Encode() {
			t.Fatalf("第 %d 个请求不一致:\nlego   %s\nGately %s", i+1, w.Encode(), got.got[i].Encode())
		}
	}
}
