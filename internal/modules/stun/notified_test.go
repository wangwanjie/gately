package stun

import (
	"context"
	"net/netip"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/stunaddr"
	"github.com/wangwanjie/gately/internal/webhook"
)

// 重建运行实例（重启、保存规则）后，地址未变时「仅地址变化时通知」不再重复通知；地址变化时仍通知。
func TestWebhookOnlyOnChangeSurvivesRebuild(t *testing.T) {
	e := newTestEnv(t)
	dir := t.TempDir()
	rule := Rule{Name: "notified-test", Key: "notified-test", WebhookOnlyOnChange: true,
		Webhook: webhook.Config{Enable: true, URL: e.hook.URL + "/?a=1", Method: "GET"}}
	_, lg := testLogger()
	a := netip.MustParseAddrPort("1.2.3.4:5000")
	b := netip.MustParseAddrPort("1.2.3.4:5001")

	build := func() *runner {
		r := newRunner(rule, e.settings(), lg)
		st := loadNotified(dir)
		r.notified, r.lastNotified = st, st.get(rule.Key)
		return r
	}
	count := func(want int) {
		t.Helper()
		waitFor(t, "Webhook 次数", func() bool { return len(e.hooks()) == want })
		time.Sleep(200 * time.Millisecond)
		if got := len(e.hooks()); got != want {
			t.Fatalf("Webhook 次数 %d，期望 %d", got, want)
		}
	}
	defer stunaddr.Delete(rule.Key)
	ctx := context.Background()
	r := build()
	r.publish(ctx, a)
	r.publish(ctx, a)
	count(1)
	build().publish(ctx, a) // 重建后地址相同
	count(1)
	build().publish(ctx, b) // 地址变化
	count(2)
	build().publish(ctx, b)
	count(2)
}

// 新增或修改 Webhook 后地址未变也通知一次；有 Webhook 调用失败时不落盘，重建后会再通知。
func TestWebhookOnlyOnChangeRenotifies(t *testing.T) {
	e := newTestEnv(t)
	dir := t.TempDir()
	rule := Rule{Name: "renotify-test", Key: "renotify-test", WebhookOnlyOnChange: true,
		Webhook: webhook.Config{Enable: true, URL: e.hook.URL + "/?a=1", Method: "GET"}}
	_, lg := testLogger()
	a := netip.MustParseAddrPort("1.2.3.4:6000")
	ctx := context.Background()
	defer stunaddr.Delete(rule.Key)

	build := func(rl Rule) (*runner, *notifiedStore) {
		r := newRunner(rl, e.settings(), lg)
		st := loadNotified(dir)
		r.notified, r.lastNotified = st, st.get(rl.Key)
		return r, st
	}
	count := func(want int) {
		t.Helper()
		waitFor(t, "Webhook 次数", func() bool { return len(e.hooks()) == want })
		time.Sleep(200 * time.Millisecond)
		if got := len(e.hooks()); got != want {
			t.Fatalf("Webhook 次数 %d，期望 %d", got, want)
		}
	}

	r, _ := build(rule)
	r.publish(ctx, a)
	count(1)
	// 改了 Webhook 地址：地址相同也要通知新的目标
	rule.Webhook.URL = e.hook.URL + "/?a=2"
	r, _ = build(rule)
	r.publish(ctx, a)
	count(2)
	r, _ = build(rule)
	r.publish(ctx, a)
	count(2)

	// 启用一个会失败的全局 Webhook：本次通知（自有 Webhook 成功）后不落盘
	rule.UseGlobalWebhook = true
	settings := e.settings()
	settings.Webhook = webhook.Config{Enable: true, URL: "http://127.0.0.1:1/", Method: "GET"}
	r = newRunner(rule, settings, lg)
	st := loadNotified(dir)
	r.notified, r.lastNotified = st, st.get(rule.Key)
	before := st.get(rule.Key)
	r.publish(ctx, a)
	count(3)
	if got := loadNotified(dir).get(rule.Key); got != before {
		t.Fatalf("有 Webhook 失败时不应更新已通知记录: %q -> %q", before, got)
	}
	// 重建后再次通知
	r = newRunner(rule, settings, lg)
	st = loadNotified(dir)
	r.notified, r.lastNotified = st, st.get(rule.Key)
	r.publish(ctx, a)
	count(4)
}
