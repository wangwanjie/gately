package docker

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/google/go-containerregistry/pkg/v1/random"
	"github.com/google/go-containerregistry/pkg/v1/remote"
)

// TestPullViaProxy 用内存镜像仓库、转发代理与模拟守护进程验证：
// 镜像经代理下载、导入守护进程、改回原名并清掉临时标签。
func TestPullViaProxy(t *testing.T) {
	reg := httptest.NewServer(registry.New())
	defer reg.Close()
	host := strings.TrimPrefix(reg.URL, "http://")
	ref := host + "/test/app:v1"
	img, err := random.Image(2048, 2)
	if err != nil {
		t.Fatal(err)
	}
	tag, _ := name.NewTag(ref)
	if err := remote.Write(tag, img); err != nil {
		t.Fatal(err)
	}

	// 普通 HTTP 转发代理：统计经过的请求数
	var hits atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect {
			// 明文 HTTP 请求（镜像仓库为 http 时）：按绝对地址转发
			hits.Add(1)
			(&httputil.ReverseProxy{Director: func(*http.Request) {}}).ServeHTTP(w, r)
			return
		}
		up, err := net.Dial("tcp", r.Host)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
		cc, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			up.Close()
			return
		}
		go func() { _, _ = io.Copy(up, cc); up.Close() }()
		_, _ = io.Copy(cc, up)
		cc.Close()
	}))
	defer proxy.Close()

	// 模拟守护进程
	var mu sync.Mutex
	var calls []string
	var loaded int64
	var localID string // GET /images/<ref>/json 返回的本地镜像 ID，空表示本地没有
	var tmpTags []string
	sock := filepath.Join(t.TempDir(), "d.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Skip("当前环境不支持 unix socket:", err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/_ping") {
			_, _ = w.Write([]byte("OK"))
			return
		}
		mu.Lock()
		calls = append(calls, r.Method+" "+r.URL.Path)
		mu.Unlock()
		switch {
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/images/") && strings.HasSuffix(r.URL.Path, "/json"):
			mu.Lock()
			id := localID
			mu.Unlock()
			if id == "" {
				http.Error(w, `{"message":"No such image"}`, http.StatusNotFound)
				return
			}
			_, _ = w.Write([]byte(`{"Id":"` + id + `"}`))
		case strings.HasSuffix(r.URL.Path, "/info"):
			_, _ = w.Write([]byte(`{"OSType":"linux","Architecture":"x86_64"}`))
		case strings.HasSuffix(r.URL.Path, "/images/load"):
			n, _ := io.Copy(io.Discard, r.Body)
			mu.Lock()
			loaded = n
			mu.Unlock()
			_, _ = w.Write([]byte(`{"stream":"Loaded image"}` + "\n"))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/tag"):
			mu.Lock()
			tmpTags = append(tmpTags, r.URL.Path)
			mu.Unlock()
			w.WriteHeader(http.StatusCreated)
		default:
			_, _ = w.Write([]byte("[]"))
		}
	})}
	go srv.Serve(ln)
	defer srv.Close()

	m := newModule(t, "unix://"+sock)
	m.registryTransport = nil
	m.settings.Proxy = proxy.URL
	c, err := m.client()
	if err != nil {
		t.Fatal(err)
	}
	var msgs []string
	if err := m.pullImageWithMirrors(t.Context(), c, ref, func(s string) { msgs = append(msgs, s) }); err != nil {
		t.Fatalf("经代理拉取失败: %v（进度 %v）", err, msgs)
	}
	if hits.Load() == 0 {
		t.Fatal("下载请求没有经过代理")
	}
	mu.Lock()
	if loaded == 0 {
		t.Fatal("没有导入镜像数据")
	}
	joined := strings.Join(calls, "\n")
	if !strings.Contains(joined, "/images/load") || !strings.Contains(joined, "/tag") || !strings.Contains(joined, "DELETE") {
		t.Fatalf("守护进程调用不完整: %s", joined)
	}
	if strings.Contains(joined, "/images/create") {
		t.Fatal("代理成功后不应再让守护进程直接拉取")
	}
	mu.Unlock()

	// 第二次拉取：临时标签与第一次不同（并发拉取互不覆盖）
	if err := m.pullImageWithMirrors(t.Context(), c, ref, func(string) {}); err != nil {
		t.Fatalf("第二次经代理拉取失败: %v", err)
	}
	mu.Lock()
	if len(tmpTags) != 2 || tmpTags[0] == tmpTags[1] || !strings.Contains(tmpTags[0], "proxy-pull") {
		t.Fatalf("每次拉取应使用独立的临时标签: %v", tmpTags)
	}
	// 本地已有同一镜像时不再下载与导入
	cfg, _ := img.ConfigName()
	localID = cfg.String()
	loaded = 0
	calls = nil
	mu.Unlock()
	if err := m.pullImageWithMirrors(t.Context(), c, ref, func(string) {}); err != nil {
		t.Fatalf("本地已是最新时拉取失败: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if loaded != 0 || strings.Contains(strings.Join(calls, "\n"), "/images/load") {
		t.Fatalf("本地已是同一镜像时不应再导入: %v", calls)
	}
}

func TestProxyActive(t *testing.T) {
	for setting, want := range map[string]bool{"": false, "direct": false, "http://127.0.0.1:7890": true, "socks5://u:p@h:1080": true} {
		if got := proxyActive(setting); got != want {
			t.Errorf("proxyActive(%q) = %v, want %v", setting, got, want)
		}
	}
}
