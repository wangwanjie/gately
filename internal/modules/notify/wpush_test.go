package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/events"
)

// WPush：JSON 请求带 apikey、标题、Markdown 正文与接收渠道；业务码非 0（错误也是 HTTP 200）视为失败。
func TestWPushSend(t *testing.T) {
	var got map[string]any
	respond := `{"code":0,"message":"success","data":"1126950958891274240","success":true}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = nil
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got)
		_, _ = w.Write([]byte(respond))
	}))
	defer srv.Close()

	msg := NewMessage(events.Event{Type: events.WAFBlocked, Title: "WAF 拦截了请求", Level: events.LevelWarn, Time: time.Now(),
		Message: "GET a.test/[x](http://evil)<img src=x>`c`\\"}, "")
	ch := Channel{Kind: KindWPush, URL: srv.URL, Secret: "WPUSHkey", Target: "wechat,app"}
	if err := send(context.Background(), ch, msg); err != nil {
		t.Fatal(err)
	}
	if got["apikey"] != "WPUSHkey" || got["channel"] != "wechat,app" || got["title"] != msg.Title {
		t.Fatalf("请求字段不对: %+v", got)
	}
	content, _ := got["content"].(string)
	want := "GET a.test/\\[x\\](http://evil)\\<img src=x\\>\\`c\\`\\\\  \n"
	if !strings.HasPrefix(content, want) {
		t.Fatalf("正文应转义 Markdown 链接/HTML/代码并换成硬换行: %q", content)
	}

	// 未填接收渠道时不带 channel，由 WPush 使用默认的 wechat
	if err := send(context.Background(), Channel{Kind: KindWPush, URL: srv.URL, Secret: "k"}, msg); err != nil {
		t.Fatal(err)
	}
	if _, has := got["channel"]; has {
		t.Fatalf("未填接收渠道时不应发送 channel: %+v", got)
	}

	respond = `{"code":422,"message":"您尚未配置 app 渠道","success":false}`
	err := send(context.Background(), ch, msg)
	if err == nil || !strings.Contains(err.Error(), "您尚未配置 app 渠道") {
		t.Fatalf("业务码非 0 应失败并带上原因: %v", err)
	}
}

func TestWPushValidate(t *testing.T) {
	if (&Channel{Name: "a", Kind: KindWPush}).Validate() == nil {
		t.Fatal("缺少 API Key 应校验失败")
	}
	for _, bad := range []string{"wechat;app", "微信", "wechat,app&x=1", "1app"} {
		c := Channel{Name: "a", Kind: KindWPush, Secret: "k", Target: bad}
		if c.Validate() == nil {
			t.Errorf("接收渠道 %q 应校验失败", bad)
		}
	}
	c := Channel{Name: "a", Kind: KindWPush, Secret: "k", Target: " WeChat， app ,, wechat_work "}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if c.Target != "wechat,app,wechat_work" {
		t.Fatalf("接收渠道应规范化: %q", c.Target)
	}
	c = Channel{Name: "a", Kind: KindWPush, Secret: "k"}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
