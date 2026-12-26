package maintwin

import (
	"slices"
	"testing"
	"time"
)

func at(t *testing.T, s string, loc *time.Location) time.Time {
	t.Helper()
	v, err := time.ParseInLocation("2006-01-02 15:04", s, loc)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestActiveRange(t *testing.T) {
	sh := time.FixedZone("CST", 8*3600)
	// 每天 23:30 起 90 分钟：次日凌晨仍属于前一天开始的时段，返回的起止时间跨午夜
	daily := Schedule{Kind: Daily, Start: "23:30", Duration: 90}
	from, to, ok := daily.Active(at(t, "2026-12-21 00:10", sh), sh)
	if !ok || !from.Equal(at(t, "2026-12-20 23:30", sh)) || !to.Equal(at(t, "2026-12-21 01:00", sh)) {
		t.Fatalf("跨午夜: %v %v %v", from, to, ok)
	}
	if _, _, ok := daily.Active(at(t, "2026-12-21 01:00", sh), sh); ok {
		t.Error("结束时刻不应算在时段内")
	}
	// 时长超过一天时前后两次重叠，取较晚开始的一次，结束时间也最晚
	long := Schedule{Kind: Daily, Start: "08:00", Duration: 36 * 60}
	if from, _, ok := long.Active(at(t, "2026-12-21 09:00", sh), sh); !ok || !from.Equal(at(t, "2026-12-21 08:00", sh)) {
		t.Errorf("重叠时段: %v %v", from, ok)
	}
	// 2026-12-20 为周日，三天时长的每周时段延续到周三开始时刻之前
	weekly := Schedule{Kind: Weekly, Start: "02:00", Duration: 3 * 24 * 60, Days: []int{0}}
	if _, _, ok := weekly.Active(at(t, "2026-12-23 01:59", sh), sh); !ok {
		t.Error("每周时段应延续三天")
	}
	if _, _, ok := weekly.Active(at(t, "2026-12-23 02:00", sh), sh); ok {
		t.Error("每周时段应已结束")
	}
	once := Schedule{Kind: Once, Start: "2026-12-20T10:00:00+08:00", End: "2026-12-20T11:00:00+08:00"}
	if _, _, ok := once.Active(at(t, "2026-12-20 10:00", sh), sh); !ok {
		t.Error("一次性时段开始时刻应生效")
	}
	if !once.NextStart(at(t, "2026-12-20 11:00", sh), sh).IsZero() {
		t.Error("已结束的一次性时段没有下次")
	}
	// 手工编辑的无效配置永不生效
	for _, bad := range []Schedule{{Kind: Daily, Start: "x", Duration: 5}, {Kind: Once, Start: "x"}, {Kind: "?"}} {
		if _, _, ok := bad.Active(time.Now(), sh); ok || !bad.NextStart(time.Now(), sh).IsZero() {
			t.Errorf("无效时段生效: %+v", bad)
		}
	}
}

func TestNormalize(t *testing.T) {
	bad := []Schedule{
		{Kind: "monthly"},
		{Kind: Daily, Start: "24:00", Duration: 5},
		{Kind: Daily, Start: "03:00"},
		{Kind: Daily, Start: "03:00", Duration: MaxMinutes + 1},
		{Kind: Weekly, Start: "03:00", Duration: 5},
		{Kind: Weekly, Start: "03:00", Duration: 5, Days: []int{7}},
		{Kind: Once, Start: "2026-12-20T10:00:00Z"},
		{Kind: Once, Start: "2026-12-20T10:00:00Z", End: "2026-12-20T10:00:00Z"},
	}
	for i, s := range bad {
		if s.Normalize() == nil {
			t.Errorf("第 %d 项应被拒绝: %+v", i, s)
		}
	}
	w := Schedule{Kind: Weekly, Start: " 03:00 ", End: "x", Duration: 5, Days: []int{5, 1, 5}}
	if err := w.Normalize(); err != nil || w.Start != "03:00" || w.End != "" || !slices.Equal(w.Days, []int{1, 5}) {
		t.Errorf("规范化: %v %+v", err, w)
	}
}
