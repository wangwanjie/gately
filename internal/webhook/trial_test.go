package webhook

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Try 返回渲染后的请求（URL 查询参数转义、JSON 正文按字符串转义、请求头排序）与响应。
func TestTryRendersRequestAndResponse(t *testing.T) {
	var gotBody, gotAuth, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody, gotAuth, gotQuery = string(b), r.Header.Get("Authorization"), r.URL.Query().Get("ip")
		_, _ = w.Write([]byte(`{"code":0}`))
	}))
	defer srv.Close()
	cfg := Config{
		URL: srv.URL + "/hook?ip={ipAddr}", Method: "post",
		Headers: []string{"X-Name: {ruleName}", "Authorization: Bearer t"},
		Body:    `{"addr":"{ipAddr}","name":"{ruleName}"}`,
	}
	vars := map[string]string{"ipAddr": "1.2.3.4:5&x", "ruleName": `a"b`}
	tr := Try(context.Background(), cfg, vars)
	if !tr.OK || tr.Error != "" || tr.Status != 200 || tr.Response != `{"code":0}` {
		t.Fatalf("应成功并返回响应: %+v", tr)
	}
	if tr.Method != "POST" || !strings.HasSuffix(tr.URL, "/hook?ip=1.2.3.4%3A5%26x") || gotQuery != "1.2.3.4:5&x" {
		t.Fatalf("URL 应按查询参数转义: %s / %q", tr.URL, gotQuery)
	}
	if tr.Body != `{"addr":"1.2.3.4:5&x","name":"a\"b"}` || gotBody != tr.Body {
		t.Fatalf("正文应按 JSON 转义且与实际发送的一致: %q / %q", tr.Body, gotBody)
	}
	want := []string{"Authorization: Bearer t", "Content-Type: application/json", "X-Name: a\"b"}
	if strings.Join(tr.Headers, "|") != strings.Join(want, "|") || gotAuth != "Bearer t" {
		t.Fatalf("请求头应排序并包含默认内容类型: %v", tr.Headers)
	}
}

// 非 2xx、未包含成功标识、连接失败都返回失败；前两者仍带上响应，便于排查。
func TestTryFailures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			http.Error(w, "nope", http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte("fail"))
	}))
	defer srv.Close()
	tr := Try(context.Background(), Config{URL: srv.URL + "/bad"}, nil)
	if tr.OK || tr.Status != 403 || !strings.Contains(tr.Response, "nope") || !strings.Contains(tr.Error, "HTTP 403") {
		t.Fatalf("非 2xx 应失败并带响应: %+v", tr)
	}
	tr = Try(context.Background(), Config{URL: srv.URL + "/ok", SuccessContent: []string{"success"}}, nil)
	if tr.OK || tr.Status != 200 || tr.Response != "fail" || tr.Error == "" {
		t.Fatalf("未包含成功标识应失败: %+v", tr)
	}
	addr := srv.URL
	srv.Close()
	tr = Try(context.Background(), Config{URL: addr, Timeout: 2}, nil)
	if tr.OK || tr.Status != 0 || tr.Error == "" || tr.Method != "GET" {
		t.Fatalf("连接失败应返回错误: %+v", tr)
	}
}
