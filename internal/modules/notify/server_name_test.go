package notify

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/servername"
)

func TestNewMessageServerName(t *testing.T) {
	msg := NewMessage(events.Event{Type: events.DDNSChanged, Title: "解析已更新", Level: events.LevelInfo}, "fnOS-B760")
	if !strings.HasPrefix(msg.Title, "[Gately · fnOS-B760] ") {
		t.Fatalf("标题应带服务器名称: %q", msg.Title)
	}
	if !strings.Contains(msg.Text, "fnOS-B760") {
		t.Fatalf("正文应带服务器名称: %q", msg.Text)
	}
	if msg.vars()["server"] != "fnOS-B760" {
		t.Fatalf("Webhook 变量 server 不符: %q", msg.vars()["server"])
	}
	// 没有服务器名称时保持原来的格式
	msg = NewMessage(events.Event{Type: events.DDNSChanged, Title: "解析已更新", Level: events.LevelInfo}, "")
	if !strings.HasPrefix(msg.Title, "[Gately] ") {
		t.Fatalf("无名称时标题格式不符: %q", msg.Title)
	}
}

func TestDeliverUsesServerName(t *testing.T) {
	// 通知标题使用全局服务器名称
	servername.Set("fnOS-C246")
	t.Cleanup(func() { servername.Set("") })
	m, _ := newTestModule(fileConfig{
		Channels: []Channel{{Key: "a", Name: "A", Enable: true}},
		Rules:    []Rule{{Key: "r", Name: "r", Enable: true, Events: []string{"waf.*"}, Channels: []string{"a"}}},
	})
	m.log = nil
	var title string
	m.sender = func(_ context.Context, _ Channel, msg Message) error {
		title = msg.Title
		return nil
	}
	m.handleSync(events.Event{Type: events.WAFBlocked, Level: events.LevelWarn, Time: time.Now()})
	if !strings.HasPrefix(title, "[Gately · fnOS-C246] ") {
		t.Fatalf("投递的标题应带全局服务器名称: %q", title)
	}
}
