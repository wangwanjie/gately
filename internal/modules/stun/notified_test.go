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
