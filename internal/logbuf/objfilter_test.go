package logbuf

import "testing"

// 对象条件：带 obj 字段的日志只按稳定 ID 匹配（改名后仍能找到、同名的其他对象不会混入）；
// 没有该字段的旧日志按名称关联，来源带前缀（tailscaled:名称）也算；Text 时消息里出现名称也算。
func TestObjectCond(t *testing.T) {
	c := &ObjectCond{Key: "k1", Name: "nas"}
	cases := []struct {
		e    Entry
		want bool
	}{
		{Entry{Source: "renamed", Fields: Fields{FieldObj: "k1"}}, true},
		{Entry{Source: "nas", Fields: Fields{FieldObj: "k2"}}, false},
		{Entry{Source: "nas"}, true},
		{Entry{Source: "tailscaled:nas"}, true},
		{Entry{Source: "other", Message: "mount nas failed"}, false},
	}
	for i, tc := range cases {
		if got := c.match(&tc.e); got != tc.want {
			t.Errorf("第 %d 条: %v，应为 %v", i, got, tc.want)
		}
	}
	text := &ObjectCond{Key: "k1", Name: "nas", Text: true}
	if !text.match(&Entry{Source: "存储", Message: "mount nas failed"}) {
		t.Error("Text 时消息里出现名称应匹配")
	}
	if (&ObjectCond{Key: "k1"}).match(&Entry{Source: "nas"}) {
		t.Error("只有 ID 时旧日志不应按空名称匹配")
	}
}

// 慢请求、规则与关联 ID 条件。
func TestFilterDurRuleRID(t *testing.T) {
	f := &Filter{MinDur: 1000}
	if f.Empty() {
		t.Fatal("MinDur 不应视为空条件")
	}
	if !f.Match(&Entry{Fields: Fields{FieldDur: "1500"}}) || f.Match(&Entry{Fields: Fields{FieldDur: "20"}}) || f.Match(&Entry{}) {
		t.Error("MinDur 匹配不对")
	}
	r := &Filter{Rule: "941100"}
	if !r.Match(&Entry{Fields: Fields{FieldRule: "941100"}}) || r.Match(&Entry{Fields: Fields{FieldRule: "9411001"}}) {
		t.Error("规则应完整匹配")
	}
	id := &Filter{RID: "abc"}
	if !id.Match(&Entry{Fields: Fields{FieldRID: "abc"}}) || id.Match(&Entry{}) {
		t.Error("关联 ID 应完整匹配")
	}
}

// 字段条件：key:value 精确匹配，只写 key 表示带有该字段。
func TestFilterNeed(t *testing.T) {
	f := &Filter{Need: []FieldCond{{Key: "stage", Value: "issue"}, {Key: FieldRID}}}
	if f.Empty() {
		t.Fatal("字段条件不应视为空")
	}
	if !f.Match(&Entry{Fields: Fields{"stage": "issue", FieldRID: "r1"}}) || f.Match(&Entry{Fields: Fields{"stage": "deploy", FieldRID: "r1"}}) || f.Match(&Entry{Fields: Fields{"stage": "issue"}}) {
		t.Error("字段条件匹配不对")
	}
}
