package events

import (
	"testing"
	"time"
)

func TestPublishFillsDefaultsAndUnsubscribe(t *testing.T) {
	b := NewBus()
	got := make(chan Event, 2)
	cancel := b.Subscribe(func(e Event) {
		got <- e
	})
	b.Publish(Event{Type: DDNSChanged})
	select {
	case e := <-got:
		if e.Level != LevelInfo || e.Time.IsZero() {
			t.Fatalf("默认值未补全: %+v", e)
		}
	case <-time.After(time.Second):
		t.Fatal("未收到事件")
	}
	cancel()
	b.Publish(Event{Type: DDNSChanged})
	select {
	case <-got:
		t.Fatal("取消订阅后仍收到事件")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestLevelRank(t *testing.T) {
	if !(LevelRank(LevelError) > LevelRank(LevelWarn) && LevelRank(LevelWarn) > LevelRank(LevelInfo)) {
		t.Fatal("级别顺序错误")
	}
}

func TestMatchType(t *testing.T) {
	cases := []struct {
		patterns []string
		typ      string
		want     bool
	}{
		{[]string{"*"}, SSLExpiring, true},
		{[]string{"ddns.*"}, DDNSFailed, true},
		{[]string{"ddns.*"}, SSLExpiring, false},
		{[]string{SSLExpiring}, SSLExpiring, true},
		{[]string{SSLExpiring, "waf.*"}, WAFBlocked, true},
		// 无效的匹配式不命中
		{[]string{"["}, DDNSFailed, false},
		{nil, DDNSFailed, false},
	}
	for _, c := range cases {
		if got := MatchType(c.patterns, c.typ); got != c.want {
			t.Errorf("MatchType(%v, %q) = %v，期望 %v", c.patterns, c.typ, got, c.want)
		}
	}
}

func TestLevelAtLeast(t *testing.T) {
	if !LevelAtLeast(LevelError, LevelWarn) || !LevelAtLeast(LevelWarn, LevelWarn) || LevelAtLeast(LevelInfo, LevelWarn) {
		t.Fatal("级别比较错误")
	}
	// 留空的最低级别按 info 处理
	if !LevelAtLeast(LevelInfo, "") {
		t.Fatal("留空最低级别应按 info 处理")
	}
}
