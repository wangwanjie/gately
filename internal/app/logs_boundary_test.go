package app

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strconv"
	"testing"

	"github.com/wangwanjie/gately/internal/logbuf"
)

// 日志接口的响应头给出查看边界需要的水位、内存最早序号、进程标识与服务端时间；
// after 参数只返回边界之后的日志，raw=1 返回未翻译的原文。
func TestLogsAPIBoundaryHeaders(t *testing.T) {
	a, srv, c := loginApp(t)
	pf := a.modules[0].logs
	pf.Clear()
	plain := "日志条数不能超过 20000"
	pf.Logger("r").Warnf("日志条数不能超过 %d", 20000)
	pf.Add(logbuf.LevelInfo, "r", "old")
	get := func(query, lang string) (http.Header, []logbuf.Entry) {
		t.Helper()
		req, _ := http.NewRequest("GET", srv.URL+"/api/portforward/logs?"+query, nil)
		req.Header.Set("Accept-Language", lang)
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 {
			t.Fatalf("%s: %d %s", query, resp.StatusCode, body)
		}
		var out []logbuf.Entry
		if err := json.Unmarshal(body, &out); err != nil {
			t.Fatalf("响应不是日志数组: %s", body)
		}
		return resp.Header, out
	}
	h, _ := get("limit=1&q=nomatch", "zh-CN")
	head, err := strconv.ParseUint(h.Get("X-Log-Head"), 10, 64)
	if err != nil || head != pf.Head() {
		t.Fatalf("X-Log-Head = %q，应为未套过滤条件的最新序号 %d", h.Get("X-Log-Head"), pf.Head())
	}
	if h.Get("X-Log-Epoch") != logbuf.BootID() || h.Get("X-Log-Time") == "" || h.Get("X-Log-Oldest") == "" {
		t.Fatalf("缺少响应头: %v", h)
	}
	pf.Add(logbuf.LevelError, "r", "after boundary")
	_, es := get("since="+strconv.FormatUint(head, 10)+"&limit=200&after="+strconv.FormatUint(head, 10), "zh-CN")
	if len(es) != 1 || es[0].Message != "after boundary" {
		t.Fatalf("边界之后应只有一条: %+v", es)
	}
	// 加载更早：before 带上边界，边界以前的不返回
	if _, older := get("before="+strconv.FormatUint(es[0].Seq, 10)+"&limit=200&after="+strconv.FormatUint(head, 10), "zh-CN"); len(older) != 0 {
		t.Fatalf("边界以前的日志不应返回: %+v", older)
	}
	if code, _ := doJSON(t, c, "GET", srv.URL+"/api/portforward/logs?after=x", nil); code != 400 {
		t.Fatalf("after 无效应返回 400，实际 %d", code)
	}
	// 原始文本：英文界面也返回服务端记录的原文
	_, rawList := get("raw=1&level=warn", "en")
	if len(rawList) == 0 || rawList[0].Message != plain {
		t.Fatalf("raw=1 应返回原文: %+v", rawList)
	}
	_, tr := get("level=warn", "en")
	if len(tr) == 0 || tr[0].Message == plain {
		t.Fatalf("未带 raw 时应翻译: %+v", tr)
	}
}

// 清空日志必须有该模块的写权限：只读账号直接请求 DELETE 被后端拒绝，日志保持原样。
func TestLogsClearRejectedForReadonly(t *testing.T) {
	a, srv, admin := loginApp(t)
	pf := a.modules[0].logs
	pf.Add(logbuf.LevelInfo, "r", "keep me")
	if code, body := doJSON(t, admin, "POST", srv.URL+"/api/account/users", map[string]string{"username": "viewer", "password": "tide-Lamp-47-oak"}); code != 200 {
		t.Fatalf("创建只读账号失败 %d %s", code, body)
	}
	jar, _ := cookiejar.New(nil)
	ro := &http.Client{Jar: jar}
	if code, body := doJSON(t, ro, "POST", srv.URL+"/api/login", map[string]string{"username": "viewer", "password": "tide-Lamp-47-oak"}); code != 200 {
		t.Fatalf("只读账号登录失败 %d %s", code, body)
	}
	if code, _ := doJSON(t, ro, "DELETE", srv.URL+"/api/portforward/logs", nil); code != http.StatusForbidden {
		t.Fatalf("只读账号清空日志应被拒绝，实际 %d", code)
	}
	if got := pf.Since(0); len(got) == 0 {
		t.Fatal("被拒绝的清空请求不应删除日志")
	}
	// 管理员清空后序号继续递增
	before := pf.Head()
	if code, _ := doJSON(t, admin, "DELETE", srv.URL+"/api/portforward/logs", nil); code != 200 {
		t.Fatalf("管理员清空失败 %d", code)
	}
	pf.Add(logbuf.LevelInfo, "r", "fresh")
	if got := pf.Since(0); len(got) != 1 || got[0].Seq <= before {
		t.Fatalf("清空后的新日志序号应继续递增: %+v", got)
	}
}
