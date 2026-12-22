package audit

import (
	"testing"
	"time"
)

// 审计查询按时间范围与结果（成功/失败）筛选。
func TestSearchTimeAndResult(t *testing.T) {
	l := New(t.TempDir())
	now := time.Now()
	l.Record(Entry{Time: now.Add(-2 * time.Hour), Actor: "admin", Category: CategoryChange, Method: "PUT", Path: "/api/ddns/tasks/a", Status: 200})
	l.Record(Entry{Time: now.Add(-time.Minute), Actor: "admin", Category: CategoryChange, Method: "DELETE", Path: "/api/ddns/tasks/b", Status: 500})
	l.Record(Entry{Time: now, Actor: "viewer", Category: CategoryLogin, Status: 401, Detail: "密码错误"})
	if r := l.Search(Query{From: now.Add(-10 * time.Minute)}); r.Total != 2 {
		t.Fatalf("时间范围应命中 2 条: %+v", r)
	}
	if r := l.Search(Query{Result: "fail"}); r.Total != 2 {
		t.Fatalf("失败应命中 2 条: %+v", r)
	}
	if r := l.Search(Query{Result: "ok"}); r.Total != 1 || r.Entries[0].Path != "/api/ddns/tasks/a" {
		t.Fatalf("成功应命中 1 条: %+v", r)
	}
	if r := l.Search(Query{To: now.Add(-time.Hour)}); r.Total != 1 {
		t.Fatalf("截止时间应命中 1 条: %+v", r)
	}
}
