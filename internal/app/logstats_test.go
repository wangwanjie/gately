package app

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/logbuf"
)

// 只读账号：跨模块查询照常可用，凭据与单模块接口一样脱敏；统计接口同样只给出脱敏后的样本。
func TestLogsMultiAndStatsReadonly(t *testing.T) {
	a, srv, admin := loginApp(t)
	pf := a.modules[0].logs
	pf.Logger("r").Errorf("请求 %s 失败", "https://user:hunter2secret@example.com/hook")
	if code, body := doJSON(t, admin, "POST", srv.URL+"/api/account/users", map[string]string{"username": "viewer", "password": "tide-Lamp-47-oak"}); code != 200 {
		t.Fatalf("创建只读账号失败 %d %s", code, body)
	}
	jar, _ := cookiejar.New(nil)
	ro := &http.Client{Jar: jar}
	if code, body := doJSON(t, ro, "POST", srv.URL+"/api/login", map[string]string{"username": "viewer", "password": "tide-Lamp-47-oak"}); code != 200 {
		t.Fatalf("只读账号登录失败 %d %s", code, body)
	}
	for _, p := range []string{"/api/logs/multi?modules=portforward", "/api/portforward/logs/stats"} {
		code, body := doJSON(t, ro, "GET", srv.URL+p, nil)
		if code != 200 {
			t.Fatalf("%s: %d %s", p, code, body)
		}
		if json.Valid(body) && containsBytes(body, "hunter2secret") {
			t.Errorf("%s 只读身份看到了凭据: %s", p, body)
		}
	}
	code, body := doJSON(t, admin, "GET", srv.URL+"/api/portforward/logs/stats?level=error", nil)
	var st logStats
	if code != 200 || json.Unmarshal(body, &st) != nil || st.Levels["error"] == 0 || len(st.Top) == 0 || len(st.Buckets) != statsBuckets {
		t.Fatalf("统计: %d %s", code, body)
	}
}

// 统计：按归一化消息分组，数字与地址不同的同类错误归为一组；截断标记与级别分布正确。
func TestComputeLogStats(t *testing.T) {
	now := time.Now()
	var es []logbuf.Entry
	for i := 0; i < 10; i++ {
		es = append(es, logbuf.Entry{Seq: uint64(i + 1), Time: now.Add(time.Duration(i) * time.Second), Level: logbuf.LevelError, Source: "a", Message: "dial tcp 10.0.0." + u64(uint64(i)) + ":80: connection refused"})
	}
	es = append(es, logbuf.Entry{Seq: 11, Time: now.Add(11 * time.Second), Level: logbuf.LevelInfo, Source: "b", Message: "ok"})
	st := computeLogStats(es, 11)
	if !st.Truncated || st.Levels["error"] != 10 || st.Levels["info"] != 1 {
		t.Fatalf("统计: %+v", st)
	}
	if len(st.Top) != 1 || st.Top[0].Count != 10 || st.Top[0].Seq != 10 {
		t.Fatalf("归一化分组: %+v", st.Top)
	}
	if st.Sources[0].Name != "a" || st.Sources[0].Count != 10 {
		t.Fatalf("来源排行: %+v", st.Sources)
	}
	sum := 0
	for _, b := range st.Buckets {
		sum += b.Total
	}
	if sum != 11 {
		t.Fatalf("分段合计 %d", sum)
	}
	if empty := computeLogStats(nil, 5); empty.Matched != 0 || empty.Truncated {
		t.Fatalf("空统计: %+v", empty)
	}
}
