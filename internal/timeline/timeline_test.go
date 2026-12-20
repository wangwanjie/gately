package timeline

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/jsonlstore"
)

func newRec(t *testing.T) *Recorder {
	t.Helper()
	r, err := New(t.TempDir(), jsonlstore.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func all(r *Recorder) []Record {
	var out []Record
	r.Scan(time.Time{}, func(rec Record) bool {
		out = append(out, rec)
		return true
	})
	return out
}

func TestDiffNestedSameNameObjectsByStableID(t *testing.T) {
	prev := `{"listeners":[
		{"key":"l1","name":"HTTPS","port":443,"sites":[{"key":"s1","name":"相册","target":"a"},{"key":"s2","name":"NAS"}]},
		{"key":"l2","name":"HTTPS-v6","port":443,"sites":[{"key":"s1","name":"相册","target":"a"}]}]}`
	next := `{"listeners":[
		{"key":"l1","name":"HTTPS","port":443,"sites":[{"key":"s1","name":"相册","target":"b"},{"key":"s3","name":"新站"}]},
		{"key":"l2","name":"HTTPS-v6","port":8443,"sites":[{"key":"s1","name":"相册","target":"a","enable":false}]}]}`
	got := Diff("webservice", []byte(prev), []byte(next))
	var lines []string
	for _, c := range got {
		lines = append(lines, fmt.Sprintf("%s %s %s %v parent=%s", c.Action, c.Object.ID, c.Object.Name, c.Fields, c.Object.Parent))
	}
	want := []string{
		"update listeners/l1/sites/s1 相册 [target] parent=HTTPS",
		"create listeners/l1/sites/s3 新站 [] parent=HTTPS",
		"delete listeners/l1/sites/s2 NAS [] parent=HTTPS",
		"update listeners/l2 HTTPS-v6 [port] parent=",
		"disable listeners/l2/sites/s1 相册 [] parent=HTTPS-v6",
	}
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
}

func TestDiffEnableToggleAndSettings(t *testing.T) {
	prev := `{"enable":true,"tasks":[{"key":"t1","name":"a","enable":true,"ttl":60}]}`
	next := `{"enable":false,"tasks":[{"key":"t1","name":"a","enable":false,"ttl":120}]}`
	got := Diff("ddns", []byte(prev), []byte(next))
	if len(got) != 2 {
		t.Fatalf("got %+v", got)
	}
	if got[0].Object.ID != SettingsObject || got[0].Fields[0] != "enable" {
		t.Fatalf("settings change: %+v", got[0])
	}
	if got[1].Action != ActionDisable || len(got[1].Fields) != 1 || got[1].Fields[0] != "ttl" {
		t.Fatalf("toggle: %+v", got[1])
	}
}

func TestDiffNeverRecordsValues(t *testing.T) {
	prev := `{"channels":[{"key":"c1","name":"tg","token":"old-secret-123","password":"p1"}]}`
	next := `{"channels":[{"key":"c1","name":"tg","token":"new-secret-456","password":"p2"}]}`
	r := newRec(t)
	r.TrackConfig("notify", "notify")
	r.ConfigWritten("notify", []byte(prev), []byte(next))
	recs := all(r)
	if len(recs) != 1 {
		t.Fatalf("records %+v", recs)
	}
	var dump strings.Builder
	_ = r.Store().Scan(time.Time{}, func(line []byte) error {
		dump.Write(line)
		return nil
	})
	for _, secret := range []string{"old-secret", "new-secret", "p1", "p2"} {
		if strings.Contains(dump.String(), `"`+secret) {
			t.Fatalf("value %q leaked: %s", secret, dump.String())
		}
	}
	if fmt.Sprint(recs[0].Fields) != "[password token]" {
		t.Fatalf("fields %v", recs[0].Fields)
	}
}

func TestDiffRemoveAndUntracked(t *testing.T) {
	r := newRec(t)
	r.TrackConfig("frp", "frp")
	r.ConfigWritten("frp", []byte(`{"clients":[{"key":"a"}]}`), nil)
	r.ConfigWritten("account", []byte(`{"user":"a"}`), []byte(`{"user":"b"}`))
	recs := all(r)
	if len(recs) != 1 || recs[0].Action != ActionRemoveConfig {
		t.Fatalf("%+v", recs)
	}
}

func TestDiffCapsLargeWrites(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"rules":[`)
	for i := 0; i < 500; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `{"key":"k%d"}`, i)
	}
	b.WriteString("]}")
	got := Diff("portforward", []byte(`{}`), []byte(b.String()))
	if len(got) != maxChangesPerWrite || got[len(got)-1].More != 500-maxChangesPerWrite+1 {
		t.Fatalf("len=%d last=%+v", len(got), got[len(got)-1])
	}
}

func TestAttribution(t *testing.T) {
	r := newRec(t)
	r.TrackConfig("ddns", "ddns")
	write := func(v int) {
		r.ConfigWritten("ddns", []byte(fmt.Sprintf(`{"ttl":%d}`, v)), []byte(fmt.Sprintf(`{"ttl":%d}`, v+1)))
	}
	// 没有进行中的请求：后台写入
	write(1)
	// 唯一的管理员请求
	done := r.Begin("ddns", "admin", "10.0.0.1")
	write(2)
	// 另一个模块的请求不影响
	other := r.Begin("frp", "bob", "10.0.0.2")
	write(3)
	// 同一模块两个不同操作者：无法区分，留空
	d2 := r.Begin("ddns", "carol", "10.0.0.3")
	write(4)
	d2()
	other()
	done()
	recs := all(r)
	var actors []string
	for i := len(recs) - 1; i >= 0; i-- {
		actors = append(actors, recs[i].Actor+"@"+recs[i].IP)
	}
	want := "[system@ admin@10.0.0.1 admin@10.0.0.1 @]"
	if fmt.Sprint(actors) != want {
		t.Fatalf("actors %v want %s", actors, want)
	}
}

func TestSystemChangesDeduplicated(t *testing.T) {
	r := newRec(t)
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.Local)
	r.SetClock(func() time.Time { return now })
	r.TrackConfig("ssl", "ssl")
	for i := 0; i < 3; i++ {
		r.ConfigWritten("ssl", []byte(fmt.Sprintf(`{"certs":[{"key":"c","issuedAt":"%d"}]}`, i)), []byte(fmt.Sprintf(`{"certs":[{"key":"c","issuedAt":"%d"}]}`, i+1)))
	}
	if n := len(all(r)); n != 1 {
		t.Fatalf("expected dedup to 1, got %d", n)
	}
	now = now.Add(11 * time.Minute)
	r.ConfigWritten("ssl", []byte(`{"certs":[{"key":"c","issuedAt":"8"}]}`), []byte(`{"certs":[{"key":"c","issuedAt":"9"}]}`))
	if n := len(all(r)); n != 2 {
		t.Fatalf("after window %d", n)
	}
}

func TestEventRateLimitAndRedaction(t *testing.T) {
	r := newRec(t)
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.Local)
	r.SetClock(func() time.Time { return now })
	for i := 0; i < eventBurst+10; i++ {
		r.HandleEvent(events.Event{Type: events.WAFBlocked, Level: events.LevelWarn, Title: "blocked", Fields: map[string]string{"ip": "1.2.3.4", "token": "zzz", "apiKey": "kkk"}})
	}
	r.HandleEvent(events.Event{Type: events.AuditChange, Title: "skip"})
	if n := len(all(r)); n != eventBurst {
		t.Fatalf("records %d", n)
	}
	now = now.Add(time.Minute)
	r.HandleEvent(events.Event{Type: events.WAFBlocked, Level: events.LevelWarn, Title: "blocked"})
	recs := all(r)
	if recs[0].Dropped != 10 {
		t.Fatalf("dropped %d", recs[0].Dropped)
	}
	for _, rec := range recs {
		if rec.Data["token"] != "" || rec.Data["apiKey"] != "" {
			t.Fatalf("sensitive data kept: %v", rec.Data)
		}
	}
	if recs[1].Data["ip"] != "1.2.3.4" {
		t.Fatalf("ordinary data lost: %v", recs[1].Data)
	}
}

func TestEventMapperAndSkip(t *testing.T) {
	r := newRec(t)
	r.SkipEventTypes(events.UptimeDown)
	r.SetEventMapper(func(e events.Event) (string, *Object) {
		return "webservice", &Object{Module: "webservice", ID: "listeners/l1/sites/" + e.Fields["siteKey"], Kind: "sites"}
	})
	r.HandleEvent(events.Event{Type: events.UptimeDown})
	r.HandleEvent(events.Event{Type: events.UpstreamDown, Level: events.LevelError, Fields: map[string]string{"siteKey": "s9"}})
	recs := all(r)
	if len(recs) != 1 || recs[0].Object.ID != "listeners/l1/sites/s9" || recs[0].Module != "webservice" {
		t.Fatalf("%+v", recs)
	}
}

type fakeSource []Entry

func (f fakeSource) TimelineEntries(q Query) []Entry {
	var out []Entry
	for _, e := range f {
		if q.MatchObject(e.Module, e.Object) {
			out = append(out, e)
		}
	}
	return out
}

func TestEngineQueryAccessAndMerge(t *testing.T) {
	r := newRec(t)
	base := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	clock := base
	r.SetClock(func() time.Time { return clock })
	r.TrackConfig("webservice", "webservice")
	r.TrackConfig("ddns", "ddns")
	done := r.Begin("webservice", "admin", "192.168.1.2")
	r.ConfigWritten("webservice", []byte(`{"listeners":[{"key":"l1","sites":[{"key":"s1","name":"a","t":1}]}]}`), []byte(`{"listeners":[{"key":"l1","sites":[{"key":"s1","name":"a","t":2}]}]}`))
	done()
	clock = base.Add(time.Minute)
	r.ConfigWritten("ddns", []byte(`{"x":1}`), []byte(`{"x":2}`))
	up := Entry{Record: Record{Time: base.Add(2 * time.Minute), Kind: KindUptime, Level: "error", Module: "uptime", Object: &Object{Module: "uptime", ID: "monitors/m1"}}}
	eng := &Engine{
		Rec: r,
		Audit: func(Query) []Entry {
			return []Entry{{Record: Record{Time: base.Add(30 * time.Second), Kind: KindAudit, Module: "webservice", Actor: "admin"}}}
		},
		Sources:  func() []Source { return []Source{fakeSource{up}} },
		Location: func() *time.Location { return time.FixedZone("CST", 8*3600) },
	}
	q := Query{From: base.Add(-time.Hour), To: base.Add(time.Hour), Limit: 10}
	admin := eng.Query(q, Access{Admin: true})
	if len(admin.Entries) != 4 || admin.Entries[0].Kind != KindUptime || admin.Offset != "+08:00" {
		t.Fatalf("admin %+v", admin)
	}
	if admin.Entries[0].Time.Location().String() != "CST" {
		t.Fatalf("time not in instance zone: %v", admin.Entries[0].Time)
	}
	// 只读身份：看不到审计与操作者；只能读 ddns 的令牌看不到 Web 服务与可用性监控
	ro := eng.Query(q, Access{Admin: false})
	for _, e := range ro.Entries {
		if e.Kind == KindAudit || e.Actor != "" || e.IP != "" {
			t.Fatalf("readonly leak: %+v", e)
		}
	}
	tok := eng.Query(q, Access{Module: func(id string) bool { return id == "ddns" }})
	if len(tok.Entries) != 1 || tok.Entries[0].Module != "ddns" {
		t.Fatalf("token view %+v", tok.Entries)
	}
	// 按对象：listeners/l1 包含其下的站点
	obj := eng.Query(Query{Module: "webservice", Object: "listeners/l1", From: q.From, To: q.To, Limit: 10, Kinds: map[string]bool{KindChange: true}}, Access{Admin: true})
	if len(obj.Entries) != 1 || obj.Entries[0].Object.ID != "listeners/l1/sites/s1" || obj.Entries[0].Actor != "admin" {
		t.Fatalf("object view %+v", obj.Entries)
	}
	// 截断
	small := eng.Query(Query{From: q.From, To: q.To, Limit: 2}, Access{Admin: true})
	if !small.Truncated || len(small.Entries) != 2 {
		t.Fatalf("truncate %+v", small)
	}
}

func TestListObjectsDuplicateAndDeleted(t *testing.T) {
	r := newRec(t)
	r.TrackConfig("webservice", "webservice")
	r.TrackConfig("ddns", "ddns")
	r.ConfigWritten("webservice", []byte(`{"listeners":[{"key":"old","name":"gone"}]}`), []byte(`{"listeners":[]}`))
	cfg := map[string]string{
		"webservice": `{"listeners":[{"key":"l1","name":"HTTPS","sites":[{"key":"s1","name":"相册"}]},{"key":"l2","name":"HTTPS6","sites":[{"key":"s1","name":"相册"}]}]}`,
		"ddns":       `{"tasks":[{"key":"t1","name":"home"}]}`,
	}
	eng := &Engine{Rec: r}
	objs := eng.ListObjects("", Access{Module: func(id string) bool { return id == "webservice" }}, func(n string) []byte {
		if v, ok := cfg[n]; ok {
			return []byte(v)
		}
		return nil
	}, time.Time{})
	var got []string
	for _, o := range objs {
		got = append(got, fmt.Sprintf("%s:%s:%v:%v", o.ID, o.Parent, o.Duplicate, o.Deleted))
	}
	want := "[listeners/l1::false:false listeners/l1/sites/s1:HTTPS:true:false listeners/l2::false:false listeners/l2/sites/s1:HTTPS6:true:false listeners/old::false:true]"
	if fmt.Sprint(got) != want {
		t.Fatalf("got %v", got)
	}
}

func TestConcurrentRecording(t *testing.T) {
	r := newRec(t)
	r.TrackConfig("cron", "cron")
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				done := r.Begin("cron", fmt.Sprintf("u%d", g), "")
				r.ConfigWritten("cron", []byte(fmt.Sprintf(`{"tasks":[{"key":"t%d","v":%d}]}`, g, i)), []byte(fmt.Sprintf(`{"tasks":[{"key":"t%d","v":%d}]}`, g, i+1)))
				done()
				r.HandleEvent(events.Event{Type: fmt.Sprintf("cron.t%d", g), Title: "x"})
			}
		}(g)
	}
	wg.Wait()
	changes, evs := 0, 0
	for _, rec := range all(r) {
		if rec.Kind == KindChange {
			changes++
		} else {
			evs++
		}
	}
	if changes != 400 || evs != 8*eventBurst {
		t.Fatalf("changes=%d events=%d", changes, evs)
	}
}

func TestParseQueryDefaults(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	q := ParseQuery(map[string][]string{"limit": {"99999"}, "kinds": {"change, log"}, "object": {"/listeners/l1/"}}, now)
	if q.Limit != maxLimit || !q.To.Equal(now) || !q.From.Equal(now.Add(-defaultRange)) || !q.Want(KindLog) || q.Want(KindAudit) || q.Object != "listeners/l1" {
		t.Fatalf("%+v", q)
	}
}

// 过滤条件很少命中时按扫描行数封顶，结果标记为截断。
func TestQueryScanCap(t *testing.T) {
	r := newRec(t)
	base := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	clock := base
	r.SetClock(func() time.Time { return clock })
	r.TrackConfig("ddns", "ddns")
	r.TrackConfig("webservice", "webservice")
	// 最早一条是要找的 webservice 变更，之后是大量 ddns 变更
	r.ConfigWritten("webservice", []byte(`{"x":1}`), []byte(`{"x":2}`))
	for i := 0; i < 30; i++ {
		clock = base.Add(time.Duration(i+1) * 11 * time.Minute)
		r.ConfigWritten("ddns", []byte(fmt.Sprintf(`{"x":%d}`, i)), []byte(fmt.Sprintf(`{"x":%d}`, i+1)))
	}
	old := maxScanRecords
	maxScanRecords = 10
	defer func() { maxScanRecords = old }()
	eng := &Engine{Rec: r}
	res := eng.Query(Query{Module: "webservice", From: base.Add(-time.Hour), To: base.Add(24 * time.Hour), Limit: 5}, Access{Admin: true})
	if len(res.Entries) != 0 || !res.Truncated {
		t.Fatalf("scan cap not applied: %+v", res)
	}
	maxScanRecords = old
	res = eng.Query(Query{Module: "webservice", From: base.Add(-time.Hour), To: base.Add(24 * time.Hour), Limit: 5}, Access{Admin: true})
	if len(res.Entries) != 1 || res.Truncated {
		t.Fatalf("uncapped query: %+v", res)
	}
}
