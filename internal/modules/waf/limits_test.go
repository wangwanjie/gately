package waf

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// postAs 以指定内容类型提交请求体，返回状态码。
func postAs(h http.Handler, contentType, body string) int {
	req := httptest.NewRequest("POST", "/api/items", strings.NewReader(body))
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Content-Length", fmt.Sprint(len(body)))
	req.RemoteAddr = "203.0.113.7:4000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

// jsonItems 生成含 n 个值的 JSON，最后一个值为 last。
func jsonItems(n int, last string) string {
	items := make([]string, n)
	for i := range items {
		items[i] = "hello"
	}
	items[n-1] = last
	b, _ := json.Marshal(map[string]any{"items": items})
	return string(b)
}

// multipartBody 用给定的 Content-Disposition 参数拼出多段请求体，每段内容为 value。
func multipartBody(value string, dispositions ...string) string {
	var b strings.Builder
	for _, d := range dispositions {
		b.WriteString("--abc\r\nContent-Disposition: form-data; " + d + "\r\n\r\n" + value + "\r\n")
	}
	return b.String() + "--abc--\r\n"
}

const multipartType = "multipart/form-data; boundary=abc"

// 参数个数在上限内的较大请求照常放行，且每个参数都检查；超过上限时拦截，自定义规则组可以再放宽。
func TestArgumentsLimit(t *testing.T) {
	crs := RuleSet{Enable: true, Type: RuleCRS}
	m := newModule(t,
		Instance{Key: "def", Name: "def", Enable: true, RuleSets: []RuleSet{crs}},
		Instance{Key: "more", Name: "more", Enable: true, RuleSets: []RuleSet{{Enable: true, Type: RuleCustom, Param: "SecArgumentsLimit 6000"}, crs}},
	)
	h := m.Middleware("def", ok)
	cases := []struct {
		name string
		body string
		want int
	}{
		{"1500 个值", jsonItems(1500, "x"), 200},
		{"攻击载荷排在第 1500 个", jsonItems(1500, "1' UNION SELECT password FROM users--"), 403},
		{"超过上限", jsonItems(argumentsLimit+1, "x"), 400},
	}
	for _, c := range cases {
		if got := postAs(h, "application/json", c.body); got != c.want {
			t.Errorf("%s: 状态码 %d，应为 %d", c.name, got, c.want)
		}
	}
	if got := postAs(m.Middleware("more", ok), "application/json", jsonItems(argumentsLimit+1, "x")); got != 200 {
		t.Errorf("自定义规则组放宽上限后应放行: %d", got)
	}
}

// 一次上传多个文件照常放行，超过上限时拦截。
func TestUploadFileLimit(t *testing.T) {
	m := newModule(t, Instance{Key: "k", Name: "k", Enable: true, RuleSets: []RuleSet{{Enable: true, Type: RuleCRS}}})
	h := m.Middleware("k", ok)
	files := func(n int) string {
		ds := make([]string, n)
		for i := range ds {
			ds[i] = fmt.Sprintf(`name="files"; filename="报告 (%d).pdf"`, i)
		}
		return multipartBody("hello", ds...)
	}
	if c := postAs(h, multipartType, files(150)); c != 200 {
		t.Errorf("上传 150 个文件应放行: %d", c)
	}
	if c := postAs(h, multipartType, files(uploadFileLimit+1)); c != 400 {
		t.Errorf("超过文件个数上限应拦截: %d", c)
	}
}

// 不同解析器理解不一致的多段请求体（GHSA-q5vr-wvcf-w8cg、GHSA-7cq8-xvrv-qg93）应拦截，浏览器的正常写法放行。
func TestAmbiguousMultipartBlocked(t *testing.T) {
	m := newModule(t, Instance{Key: "k", Name: "k", Enable: true, RuleSets: []RuleSet{{Enable: true, Type: RuleCRS}}})
	h := m.Middleware("k", ok)
	cases := []struct {
		disposition, value string
		want               int
	}{
		{`name="f"; filename="a.txt"; filename*=UTF-8''%E6%8A%A5.txt`, "hello", 200},
		{`name="a[0]{x}"`, "hello", 200},
		{`name="f"; filename*=UTF-8''x`, "1' UNION SELECT password FROM users--", 400},
		{`name=a{x}`, "hello", 400},
	}
	for _, c := range cases {
		if got := postAs(h, multipartType, multipartBody(c.value, c.disposition)); got != c.want {
			t.Errorf("%s: 状态码 %d，应为 %d", c.disposition, got, c.want)
		}
	}
}
