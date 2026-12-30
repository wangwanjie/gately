package webservice

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// issue 238：后端省略 Content-Type 时原样省略，不按内容猜测补上；否则样式表会被标成 text/plain，浏览器拒绝使用。
// HTTP/1.1、HTTP/2、HTTP/3 的响应写出各有一套猜测逻辑，逐个验证。
func TestMissingContentTypeNotSniffed(t *testing.T) {
	css := strings.Repeat("body{color:red}\n", 100)
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/typed.css":
			w.Header().Set("Content-Type", "text/css")
		case "/hints.css":
			// 反向代理转发 1xx 响应后会清空响应头，标记不能因此丢失
			w.Header().Set("Link", "</a.js>; rel=preload")
			w.WriteHeader(http.StatusEarlyHints)
			w.Header()["Content-Type"] = nil
		case "/missing":
			w.Header()["Content-Type"] = nil
			w.WriteHeader(http.StatusNotFound)
		default:
			w.Header()["Content-Type"] = nil
		}
		_, _ = io.WriteString(w, css)
	}))
	defer backend.Close()
	base := func(key string) Site {
		return Site{Enable: true, Key: key, Domains: []string{key + ".test"}, Targets: []string{backend.URL}}
	}
	plain, compress, cached, custom, errPage := base("plain"), base("compress"), base("cached"), base("custom"), base("errpage")
	compress.Compress = true
	cached.Cache = CacheConfig{Enable: true, TTL: 60}
	custom.ResponseHeaders = []string{"Content-Type: text/css; charset=utf-8"}
	errPage.ErrorPage = ErrorPageOptions{Intercept: true, Codes: "404"}
	auth := base("auth")
	auth.ForwardAuth = ForwardAuth{URL: backend.URL + "/missing"}
	addr, _ := startRunner(t, Listener{TLS: true, HTTP3: true, Sites: []Site{plain, compress, cached, custom, errPage, auth}},
		fakeCerts{selfSigned(t, "plain.test")}, nil)

	h1 := h2Client()
	h1.Transport.(*http.Transport).ForceAttemptHTTP2 = false
	h1.Transport.(*http.Transport).Protocols = new(http.Protocols)
	h1.Transport.(*http.Transport).Protocols.SetHTTP1(true)
	for proto, c := range map[string]*http.Client{"HTTP/1.1": h1, "HTTP/2.0": h2Client(), "HTTP/3.0": h3Client(t)} {
		for _, tc := range []struct{ host, path, want string }{
			{"plain.test", "/a.css", ""},
			{"plain.test", "/typed.css", "text/css"},
			{"plain.test", "/hints.css", ""},
			{"plain.test", "/missing", ""},
			{"compress.test", "/a.css", ""},
			{"cached.test", "/a.css", ""},
			{"cached.test", "/a.css", ""}, // 命中缓存
			{"custom.test", "/a.css", "text/css; charset=utf-8"},
			{"errpage.test", "/missing", "text/html; charset=utf-8"},
			{"auth.test", "/a.css", ""}, // 认证服务的拒绝响应转给访客
		} {
			req, _ := http.NewRequest("GET", "https://"+addr+tc.path, nil)
			req.Host = tc.host
			req.Header.Set("Accept", "text/html")
			resp, err := c.Do(req)
			if err != nil {
				t.Fatalf("%s %s%s: %v", proto, tc.host, tc.path, err)
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.Proto != proto {
				t.Fatalf("应以 %s 访问，实际 %s", proto, resp.Proto)
			}
			if got := strings.Join(resp.Header.Values("Content-Type"), "|"); got != tc.want {
				t.Errorf("%s %s%s Content-Type = %q，应为 %q", proto, tc.host, tc.path, got, tc.want)
			}
			if tc.host != "errpage.test" && string(body) != css {
				t.Errorf("%s %s%s 响应体被改变（%d 字节）", proto, tc.host, tc.path, len(body))
			}
		}
	}
}
