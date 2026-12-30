package guard

import (
	"testing"

	"github.com/wangwanjie/gately/internal/events"
)

// TestEventMatchPathWithReason 验证同时带路径与原因的事件（站点请求快筛，#245）：
// 按路径写的排除条件仍然有效，也能按 reason 字段细分。
func TestEventMatchPathWithReason(t *testing.T) {
	e := events.Event{Type: events.WAFBlocked, Fields: map[string]string{"host": "a.test", "path": "/health", "reason": "ua:sqlmap"}}
	for _, c := range []struct {
		filter, ignore string
		want           bool
	}{
		{"", "/health", false},
		{"/health", "", true},
		{"sqlmap", "", true},
		{"reason=ua:", "", true},
		{"reason=path:", "", false},
	} {
		m, err := newEventMatcher(Jail{Source: SourceEvent, Target: events.WAFBlocked, Filter: c.filter, Ignore: c.ignore})
		if err != nil {
			t.Fatal(err)
		}
		if got := m.match(e); got != c.want {
			t.Errorf("过滤 %q 排除 %q 得到 %v", c.filter, c.ignore, got)
		}
	}
}
