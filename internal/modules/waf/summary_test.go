package waf

import "testing"

// 累计拦截数只作展示，不标警告，否则拦截过一次后概览会一直提示（issue #225）
func TestSummaryBlockedNotWarning(t *testing.T) {
	m := &Module{}
	c := &compiled{}
	c.blocked.Add(3)
	m.state.Store("a", c)
	for _, it := range m.Summary() {
		if it.Level == "warn" || it.Level == "error" {
			t.Fatalf("不应标为警告: %+v", it)
		}
		if it.Label == "已拦截" && it.Value != "3" {
			t.Fatalf("拦截数不符: %+v", it)
		}
	}
}
