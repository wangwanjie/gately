package app

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/fileusers"
	"github.com/wangwanjie/gately/internal/timeline"
)

type timelineResp struct {
	Entries  []timeline.Entry `json:"entries"`
	Timezone string           `json:"timezone"`
	Offset   string           `json:"offset"`
}

func getTimeline(t *testing.T, c *http.Client, url string) (int, timelineResp) {
	t.Helper()
	code, body := doJSON(t, c, "GET", url, nil)
	var out timelineResp
	if code == 200 {
		if err := json.Unmarshal(body, &out); err != nil {
			t.Fatalf("decode %s: %v", body, err)
		}
	}
	return code, out
}

// 通过管理接口修改配置后，时间线按对象记录变更并归到操作的管理员；只读账号看得到变更但看不到操作者与审计，
// 只有其他模块读权限的令牌看不到端口转发的记录。
func TestTimelineRecordsChangesWithPermissions(t *testing.T) {
	a, srv, admin := loginApp(t)
	port := freeTCPPort(t)
	rule := map[string]any{
		"name": "web", "enable": false, "protocols": []string{"tcp4"},
		"listenAddress": "127.0.0.1", "listenPorts": strconv.Itoa(port),
		"targetAddresses": []string{"127.0.0.1"}, "targetPorts": "80",
	}
	code, body := doJSON(t, admin, "POST", srv.URL+"/api/portforward/rules", rule)
	if code != 200 {
		t.Fatalf("create %d %s", code, body)
	}
	var created struct{ Key string }
	_ = json.Unmarshal(body, &created)
	// 同名的第二条规则，按 key 区分
	rule["listenPorts"] = strconv.Itoa(freeTCPPort(t))
	if code, body := doJSON(t, admin, "POST", srv.URL+"/api/portforward/rules", rule); code != 200 {
		t.Fatalf("create2 %d %s", code, body)
	}
	rule["targetPorts"] = "8080"
	if code, body := doJSON(t, admin, "PUT", srv.URL+"/api/portforward/rules/"+created.Key, rule); code != 200 {
		t.Fatalf("update %d %s", code, body)
	}

	obj := "rules/" + created.Key
	code, tl := getTimeline(t, admin, srv.URL+"/api/logs/timeline?module=portforward&object="+obj+"&kinds=change,audit")
	if code != 200 {
		t.Fatalf("timeline %d", code)
	}
	var changes, audits int
	for _, e := range tl.Entries {
		switch e.Kind {
		case timeline.KindChange:
			changes++
			if e.Object.ID != obj || e.Actor != "admin" || e.IP == "" {
				t.Fatalf("change entry %+v", e)
			}
		case timeline.KindAudit:
			audits++
		}
	}
	// 创建与修改两条变更；审计按路径匹配，只有修改请求的路径带 key
	if changes != 2 || audits != 1 {
		t.Fatalf("changes=%d audits=%d entries=%+v", changes, audits, tl.Entries)
	}
	if tl.Timezone == "" || tl.Offset == "" {
		t.Fatal("missing instance timezone")
	}
	var upd *timeline.Entry
	for i := range tl.Entries {
		if tl.Entries[i].Action == timeline.ActionUpdate {
			upd = &tl.Entries[i]
		}
	}
	if upd == nil || strings.Join(upd.Fields, ",") != "listenPorts,targetPorts" {
		t.Fatalf("update fields %+v", upd)
	}

	// 对象列表：两条同名规则标记 duplicate
	code, body = doJSON(t, admin, "GET", srv.URL+"/api/logs/timeline/objects?module=portforward", nil)
	var objs []timeline.ObjectInfo
	_ = json.Unmarshal(body, &objs)
	if code != 200 || len(objs) != 2 || !objs[0].Duplicate || !objs[1].Duplicate || objs[0].ID == objs[1].ID {
		t.Fatalf("objects %d %+v", code, objs)
	}

	// 只读账号
	if code, body := doJSON(t, admin, "POST", srv.URL+"/api/account/users", map[string]string{"username": "viewer", "password": "tide-Lamp-47-oak"}); code != 200 {
		t.Fatalf("add user %d %s", code, body)
	}
	jar, _ := cookiejar.New(nil)
	ro := &http.Client{Jar: jar}
	if code, body := doJSON(t, ro, "POST", srv.URL+"/api/login", map[string]string{"username": "viewer", "password": "tide-Lamp-47-oak"}); code != 200 {
		t.Fatalf("ro login %d %s", code, body)
	}
	code, rot := getTimeline(t, ro, srv.URL+"/api/logs/timeline?module=portforward")
	if code != 200 {
		t.Fatalf("readonly timeline %d", code)
	}
	seen := 0
	for _, e := range rot.Entries {
		if e.Kind == timeline.KindAudit || e.Actor != "" || e.IP != "" {
			t.Fatalf("readonly sees audit data: %+v", e)
		}
		if e.Kind == timeline.KindChange {
			seen++
		}
	}
	if seen != 3 {
		t.Fatalf("readonly changes %d", seen)
	}

	// 令牌：只有 status:read 与 logs:read，看不到端口转发；只有 logs:read 时请求指定模块返回 403
	_, body = doJSON(t, admin, "POST", srv.URL+"/api/tokens", map[string]any{"name": "tl", "scopes": []string{"logs:read", "status:read"}})
	var tok struct {
		Token string `json:"secret"`
	}
	_ = json.Unmarshal(body, &tok)
	if tok.Token == "" {
		t.Fatalf("token %s", body)
	}
	req, _ := http.NewRequest("GET", srv.URL+"/api/logs/timeline", nil)
	req.Header.Set("Authorization", "Bearer "+tok.Token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var tt timelineResp
	_ = json.NewDecoder(resp.Body).Decode(&tt)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("token timeline %d", resp.StatusCode)
	}
	for _, e := range tt.Entries {
		if e.Module == "portforward" || e.Actor != "" {
			t.Fatalf("token sees forbidden entry: %+v", e)
		}
	}
	req, _ = http.NewRequest("GET", srv.URL+"/api/logs/timeline?module=portforward", nil)
	req.Header.Set("Authorization", "Bearer "+tok.Token)
	resp, _ = http.DefaultClient.Do(req)
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("explicit forbidden module: %d", resp.StatusCode)
	}

	// 事件按模块记录：WAF 等无对象事件只到模块，系统事件对能看时间线的身份都可见
	a.timeline.HandleEvent(events.Event{Type: events.SystemUpdate, Level: events.LevelInfo, Title: "new version", Time: time.Now()})
	_, all := getTimeline(t, ro, srv.URL+"/api/logs/timeline?kinds=event")
	if len(all.Entries) == 0 || all.Entries[0].Action != events.SystemUpdate {
		t.Fatalf("system event %+v", all.Entries)
	}

	// 管理后台登录失败只给管理员；文件服务登录失败归入共享用户模块
	a.timeline.HandleEvent(events.Event{Type: events.AuthFailed, Level: events.LevelWarn, Title: "admin login failed", Fields: map[string]string{"ip": "203.0.113.9", "user": "root"}, Time: time.Now()})
	a.timeline.HandleEvent(events.Event{Type: events.FileAuthFailed, Level: events.LevelWarn, Title: "webdav login failed", Source: "WebDAV", Time: time.Now()})
	_, adminAll := getTimeline(t, admin, srv.URL+"/api/logs/timeline?kinds=event")
	mods := map[string]string{}
	for _, e := range adminAll.Entries {
		mods[e.Action] = e.Module
	}
	if mods[events.AuthFailed] != authEventsModule || mods[events.FileAuthFailed] != fileusers.ID {
		t.Fatalf("event modules %v", mods)
	}
	req, _ = http.NewRequest("GET", srv.URL+"/api/logs/timeline?kinds=event", nil)
	req.Header.Set("Authorization", "Bearer "+tok.Token)
	resp, _ = http.DefaultClient.Do(req)
	var tokAll timelineResp
	_ = json.NewDecoder(resp.Body).Decode(&tokAll)
	resp.Body.Close()
	for _, e := range tokAll.Entries {
		if e.Action == events.AuthFailed || e.Action == events.FileAuthFailed {
			t.Fatalf("token with logs:read sees %s", e.Action)
		}
	}
	_, roAll := getTimeline(t, ro, srv.URL+"/api/logs/timeline?kinds=event")
	for _, e := range roAll.Entries {
		if e.Action == events.AuthFailed {
			t.Fatalf("readonly sees admin auth event: %+v", e)
		}
	}
}

// 实例收藏的修改也进入时间线（归入全局设置模块），对象按收藏的稳定 key 区分。
func TestTimelineRecordsInstanceChanges(t *testing.T) {
	_, srv, admin := loginApp(t)
	list := []any{map[string]string{"alias": "NAS", "url": "http://192.168.1.5:16601"}}
	if code, body := doJSON(t, admin, "PUT", srv.URL+"/api/instances", map[string]any{"instances": list}); code != 200 {
		t.Fatalf("save %d %s", code, body)
	}
	_, tl := getTimeline(t, admin, srv.URL+"/api/logs/timeline?module=system&kinds=change")
	if len(tl.Entries) == 0 || tl.Entries[0].Object == nil || !strings.HasPrefix(tl.Entries[0].Object.ID, "instances/") || tl.Entries[0].Actor != "admin" {
		t.Fatalf("instances change not in timeline: %+v", tl.Entries)
	}
}

// 共用的 DNS 服务商凭据不属于某个模块：修改要进入时间线并能按对象选择，配置历史显示名称，两处都不带出密钥。
func TestTimelineAndHistoryCoverDNSCreds(t *testing.T) {
	_, srv, admin := loginApp(t)
	cred := map[string]any{"name": "cf", "provider": "cloudflare", "credentials": map[string]string{"secret": "tok-plain-1"}}
	code, body := doJSON(t, admin, "POST", srv.URL+"/api/dnscreds/credentials", cred)
	if code != 200 {
		t.Fatalf("create %d %s", code, body)
	}
	var created struct{ Key string }
	_ = json.Unmarshal(body, &created)
	cred["credentials"] = map[string]string{"secret": "tok-plain-2"}
	if code, body := doJSON(t, admin, "PUT", srv.URL+"/api/dnscreds/credentials/"+created.Key, cred); code != 200 {
		t.Fatalf("update %d %s", code, body)
	}
	code, body = doJSON(t, admin, "GET", srv.URL+"/api/logs/timeline?module=dnscreds&kinds=change", nil)
	if code != 200 || !strings.Contains(string(body), "credentials/"+created.Key) || strings.Contains(string(body), "tok-plain") {
		t.Fatalf("timeline %d %s", code, body)
	}
	code, body = doJSON(t, admin, "GET", srv.URL+"/api/logs/timeline/objects?module=dnscreds", nil)
	if code != 200 || !strings.Contains(string(body), "credentials/"+created.Key) {
		t.Fatalf("objects %d %s", code, body)
	}
	code, body = doJSON(t, admin, "GET", srv.URL+"/api/history", nil)
	if code != 200 || !strings.Contains(string(body), `"title":"DNS `) {
		t.Fatalf("history %d %s", code, body)
	}
	// 只有其他模块读权限的令牌看不到
	_, other := createToken(t, srv.URL, admin, map[string]any{"name": "o", "scopes": []string{"logs:read", "portforward:read"}})
	if code, out := tokenRequest(t, srv.URL, "GET", "/api/logs/timeline?module=dnscreds", other, nil); code != http.StatusForbidden {
		t.Fatalf("缺少 dnscreds 读权限应被拒绝 %d %s", code, out)
	}
}
