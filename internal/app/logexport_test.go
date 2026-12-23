package app

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/logbuf"
)

func getExport(t *testing.T, c *http.Client, url string) (int, http.Header, string) {
	t.Helper()
	resp, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, string(b)
}

// 纯文本导出：一行一条完整记录，消息中的换行被转义；脱敏导出不含原值且同一地址同一代号；跨模块导出带模块列。
func TestLogExportTxtShareMulti(t *testing.T) {
	a, srv, c := loginApp(t)
	pf := a.modules[0].logs
	pf.Clear()
	pf.Logger("r").With(logbuf.Fields{logbuf.FieldIP: "203.0.113.7", logbuf.FieldStatus: "502"}).Errorf("upstream 203.0.113.7 failed\nforged line")
	pf.Logger("r").With(logbuf.Fields{logbuf.FieldIP: "203.0.113.7"}).Infof("again from 203.0.113.7 token=s3cr3tvalue")
	code, h, body := getExport(t, c, srv.URL+"/api/portforward/logs/export?format=txt&lang=zh-CN")
	if code != 200 || !strings.HasSuffix(strings.Split(h.Get("Content-Disposition"), `"`)[1], ".txt") {
		t.Fatalf("txt 导出: %d %v", code, h)
	}
	lines := strings.Split(strings.TrimSpace(body), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `failed\nforged line`) || !strings.Contains(lines[0], "ERROR [r]") || !strings.Contains(lines[0], "status=502") {
		t.Fatalf("txt 内容: %q", body)
	}
	code, h, body = getExport(t, c, srv.URL+"/api/portforward/logs/export?format=jsonl&redact=share")
	if code != 200 || !strings.Contains(h.Get("Content-Disposition"), "-redacted.jsonl") {
		t.Fatalf("脱敏导出: %d %v", code, h)
	}
	if strings.Contains(body, "203.0.113.7") || strings.Contains(body, "s3cr3tvalue") || strings.Count(body, "ipv4:public#1") < 2 {
		t.Fatalf("脱敏导出内容: %s", body)
	}
	if code, _, _ := getExport(t, c, srv.URL+"/api/portforward/logs/export?format=xml"); code != 400 {
		t.Fatalf("无效格式应 400，实际 %d", code)
	}
	if code, _, _ := getExport(t, c, srv.URL+"/api/portforward/logs/export?redact=all"); code != 400 {
		t.Fatalf("无效 redact 应 400，实际 %d", code)
	}
	code, h, body = getExport(t, c, srv.URL+"/api/logs/multi/export?format=csv&modules=portforward,system&max=1")
	if code != 200 || h.Get("X-Log-Truncated") != "1" || !strings.HasPrefix(strings.TrimPrefix(body, "\ufeff"), "module,time,") {
		t.Fatalf("跨模块导出: %d %v %q", code, h, body[:min(len(body), 200)])
	}
	if !strings.Contains(body, "portforward,") || !strings.Contains(body, "system,") {
		t.Fatalf("跨模块导出应带两个模块: %s", body)
	}
}

// 跨模块导出合并前先读进内存：各模块各取 max 条之外还要限制合计条数，模块很多时（每个模块最多 20 万条）
// 不能把全部模块的结果一起放进内存。超过合计上限时只保留最新的那部分并标明截断。
func TestLogMultiExportTotalCap(t *testing.T) {
	a, srv, c := loginApp(t)
	old := multiExportTotal
	multiExportTotal = 3
	t.Cleanup(func() { multiExportTotal = old })
	pf := a.modules[0].logs
	pf.Clear()
	a.sysLogs.Clear()
	for i := 0; i < 3; i++ {
		a.sysLogs.Logger("s").Infof("sys-%d", i)
	}
	// 排序键先比较毫秒时间，错开一点保证模块日志都比系统日志新
	time.Sleep(5 * time.Millisecond)
	for i := 0; i < 3; i++ {
		pf.Logger("r").Infof("pf-%d", i)
	}
	code, h, body := getExport(t, c, srv.URL+"/api/logs/multi/export?format=txt&modules=portforward,system&max=10")
	lines := strings.Split(strings.TrimSpace(body), "\n")
	if code != 200 || len(lines) != 3 || h.Get("X-Log-Truncated") != "1" {
		t.Fatalf("合计应截断为 3 条并标明截断: %d %v %q", code, h, body)
	}
	for i, want := range []string{"pf-0", "pf-1", "pf-2"} {
		if !strings.Contains(lines[i], want) {
			t.Fatalf("应保留最新的 3 条: %q", body)
		}
	}
}

// 跨模块查询与导出的 modules 参数有个数上限：不存在的模块会逐个列入缺失来源，不加限制时一个很长的查询串
// 就能让响应膨胀到数 MB。超过上限时 400。
func TestLogMultiModulesLimit(t *testing.T) {
	_, srv, c := loginApp(t)
	ids := make([]string, maxMultiModules+1)
	for i := range ids {
		ids[i] = "m" + strconv.Itoa(i)
	}
	q := strings.Join(ids, ",")
	if code, _ := doJSON(t, c, "GET", srv.URL+"/api/logs/multi?modules="+q, nil); code != 400 {
		t.Fatalf("模块数超过上限应 400，实际 %d", code)
	}
	if code, _, _ := getExport(t, c, srv.URL+"/api/logs/multi/export?modules="+q); code != 400 {
		t.Fatalf("导出模块数超过上限应 400，实际 %d", code)
	}
	if code, body := doJSON(t, c, "GET", srv.URL+"/api/logs/multi?modules="+strings.Join(ids[:maxMultiModules], ","), nil); code != 200 {
		t.Fatalf("上限以内应 200: %d %s", code, body)
	}
}
