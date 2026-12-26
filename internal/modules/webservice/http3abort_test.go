package webservice

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// 后端响应传到一半断开时，访客必须看到传输出错，不能把截断的内容当作完整响应：
// HTTP/3 与 HTTP/2 一样要重置请求流（没有 Content-Length 时，这是访客唯一能分辨的依据）
func TestTruncatedUpstreamResponseAborts(t *testing.T) {
	// 客户端收到响应头后后端才断开：断得太早时 HTTP/3 的流会在响应头送达前就被重置，测不到传到一半的情形
	started := make(chan struct{})
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "partial")
		w.(http.Flusher).Flush()
		select {
		case <-started:
		case <-r.Context().Done():
		}
		panic(http.ErrAbortHandler)
	}))
	defer backend.Close()
	addr, _ := startRunner(t, Listener{TLS: true, HTTP3: true, Sites: []Site{
		{Enable: true, Key: "s1", Domains: []string{"secure.test"}, Targets: []string{backend.URL}},
	}}, fakeCerts{selfSigned(t, "secure.test")}, nil)
	for name, c := range map[string]*http.Client{"h2": h2Client(), "h3": h3Client(t)} {
		req, _ := http.NewRequest("GET", "https://"+addr+"/file", nil)
		req.Host = "secure.test"
		resp, err := c.Do(req)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		started <- struct{}{}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err == nil {
			t.Errorf("%s：截断的响应 %q 不应当作完整响应", name, body)
		}
	}
}
