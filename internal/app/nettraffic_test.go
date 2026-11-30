package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/apitoken"
	"github.com/wangwanjie/gately/internal/nettraffic"
)

func newTrafficApp(t *testing.T) *App {
	t.Helper()
	return &App{netTraffic: nettraffic.New("", 0, nil)}
}

func queryTraffic(t *testing.T, a *App, query string) (int, netTrafficResponse) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/system/nettraffic?"+query, nil)
	rec := httptest.NewRecorder()
	a.handleNetTraffic(rec, req)
	var body netTrafficResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	return rec.Code, body
}

func TestNetTrafficQuery(t *testing.T) {
	a := newTrafficApp(t)
	now := time.Now()
	a.netTraffic.Sample(now, map[string]nettraffic.Counter{"eth0": {}})
	a.netTraffic.Sample(now.Add(time.Second), map[string]nettraffic.Counter{"eth0": {Rx: 1000, Tx: 200}})

	code, daily := queryTraffic(t, a, "days=7")
	if code != http.StatusOK || daily.Mode != "daily" || len(daily.Points) != 7 || daily.Rx != 1000 || daily.Tx != 200 {
		t.Fatalf("按天查询不对: code=%d %+v", code, daily)
	}
	if !daily.Enabled {
		t.Fatalf("默认应为开启: %+v", daily)
	}
	code, hourly := queryTraffic(t, a, "date="+time.Now().Format("2006-01-02")+"&nic=eth0")
	if code != http.StatusOK || hourly.Mode != "hourly" || len(hourly.Points) != 24 || hourly.Rx != 1000 {
		t.Fatalf("按小时查询不对: code=%d %+v", code, hourly)
	}
	_, other := queryTraffic(t, a, "days=7&nic=wg0")
	if other.Rx != 0 || len(other.NICs) != 1 {
		t.Fatalf("过滤其他网卡应为 0 且仍列出全部网卡: %+v", other)
	}
}

func TestNetTrafficQueryValidation(t *testing.T) {
	a := newTrafficApp(t)
	for _, q := range []string{"date=2026-13-45", "date=abc", "days=0", "days=9999", "days=x"} {
		if code, _ := queryTraffic(t, a, q); code != http.StatusBadRequest {
			t.Fatalf("%q 应返回 400，实际 %d", q, code)
		}
	}
}

func TestNetTrafficSettingsValidate(t *testing.T) {
	s := Settings{NetTrafficDays: nettraffic.MaxDays + 1}
	s.normalize()
	if err := s.Validate(); err == nil {
		t.Fatalf("超出上限的保留天数应被拒绝")
	}
}

func TestNetTrafficDisabledResetsBaseline(t *testing.T) {
	a := newTrafficApp(t)
	a.settings.DisableNetTraffic = true
	// 关闭期间的采样不记录，也不会让之前的基准留存
	a.sampleNetTraffic(time.Now())
	_, res := queryTraffic(t, a, "days=1")
	if res.Enabled || res.Rx != 0 {
		t.Fatalf("关闭后应报告未开启: %+v", res)
	}
}

func TestNetTrafficScopes(t *testing.T) {
	if need := apitoken.Required("GET", "/api/system/nettraffic"); need != apitoken.DomainStatus+":"+apitoken.LevelRead {
		t.Fatalf("读取应只需状态读权限: %q", need)
	}
	if need := apitoken.Required("DELETE", "/api/system/nettraffic"); need != apitoken.Denied {
		t.Fatalf("清空应只允许登录会话: %q", need)
	}
}
