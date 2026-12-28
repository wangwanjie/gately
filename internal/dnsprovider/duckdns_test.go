package dnsprovider

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeDuck 模拟 DuckDNS 的更新接口：每个域名各一条 A、AAAA、TXT，clear 同时清除 A 与 AAAA。
type fakeDuck struct {
	mu      sync.Mutex
	a, aaaa string
	txt     string
	queries []string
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

func newDuck(t *testing.T, f *fakeDuck) *duckdns {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	p, err := New("duckdns", Credentials{Secret: "tok"}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	d := p.(*duckdns)
	d.endpoint = srv.URL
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
	if !SupportsTXT("duckdns") {
		t.Fatal("应声明支持证书验证")
	}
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
