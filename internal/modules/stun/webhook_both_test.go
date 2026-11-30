package stun

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/wangwanjie/gately/internal/webhook"
)

// 勾选「使用全局」与自有 Webhook 启用互不排斥：两个都开时都会调用，且全局在前。
func TestWebhooksBothAndEither(t *testing.T) {
	global := webhook.Config{Enable: true, URL: "http://global.invalid/"}
	own := webhook.Config{Enable: true, URL: "http://own.invalid/"}
	cases := []struct {
		name   string
		rule   Rule
		global webhook.Config
		want   []string
	}{
		{"两个都开", Rule{UseGlobalWebhook: true, Webhook: own}, global, []string{"http://global.invalid/", "http://own.invalid/"}},
		{"只用全局", Rule{UseGlobalWebhook: true}, global, []string{"http://global.invalid/"}},
		{"只用自有", Rule{Webhook: own}, global, []string{"http://own.invalid/"}},
		{"全局未启用", Rule{UseGlobalWebhook: true, Webhook: own}, webhook.Config{URL: "http://global.invalid/"}, []string{"http://own.invalid/"}},
		{"都不开", Rule{}, global, nil},
	}
	for _, c := range cases {
		r := &runner{rule: c.rule, settings: Settings{Webhook: c.global}}
		got := r.webhooks()
		if len(got) != len(c.want) {
			t.Fatalf("%s: 数量 %d，期望 %d", c.name, len(got), len(c.want))
		}
		for i, h := range got {
			if h.cfg.URL != c.want[i] {
				t.Fatalf("%s: 第 %d 个为 %s，期望 %s", c.name, i, h.cfg.URL, c.want[i])
			}
		}
	}
}

// 旧配置（缺 webhookBoth 标记）里「使用全局」规则残留的自有 Webhook 在加载时关闭，
// 升级后不会突然多发一路通知；已带标记的新配置按原样保留两个都开。
func TestMigrateWebhookBoth(t *testing.T) {
	own := webhook.Config{Enable: true, URL: "http://own.invalid/"}
	old := fileConfig{Rules: []Rule{{UseGlobalWebhook: true, Webhook: own}, {Webhook: own}}}
	old.migrateWebhookBoth()
	if old.Rules[0].Webhook.Enable {
		t.Fatal("使用全局的旧规则应关闭残留的自有 Webhook")
	}
	if !old.Rules[1].Webhook.Enable {
		t.Fatal("未使用全局的规则不应被改动")
	}
	if !old.WebhookBoth {
		t.Fatal("迁移后应写入标记")
	}
	// 用户之后把两个都开并保存，再次加载不再迁移
	old.Rules[0].Webhook.Enable = true
	old.migrateWebhookBoth()
	if !old.Rules[0].Webhook.Enable {
		t.Fatal("带标记的配置不应再次迁移")
	}
}

// 端到端：同时勾选全局 Webhook 并启用自有 Webhook，地址变化时两个接收端各收到一次通知。
func TestWebhookGlobalAndOwnEndToEnd(t *testing.T) {
	e := newTestEnv(t)
	var mu sync.Mutex
	var globalHits, ownHits int
	global := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		globalHits++
		mu.Unlock()
	}))
	defer global.Close()
	own := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		ownHits++
		mu.Unlock()
	}))
	defer own.Close()

	rule := Rule{
		Name: "both", Enable: true, Protocol: ProtoTCP4,
		Bind:              Bind{Mode: BindIP, IP: "127.0.0.1"},
		UseGlobalServers:  true,
		TargetAddresses:   []string{"127.0.0.1"},
		TargetPort:        e.tcpEcho.Addr().(*net.TCPAddr).Port,
		HeartbeatInterval: 500, StunTimeout: 2000, RetryInterval: 500, AutoRetry: true,
		UseGlobalWebhook: true,
		Webhook:          webhook.Config{Enable: true, URL: own.URL, Method: "GET"},
	}
	if err := rule.Validate(); err != nil {
		t.Fatal(err)
	}
	settings := e.settings()
	settings.Webhook = webhook.Config{Enable: true, URL: global.URL, Method: "GET"}
	_, lg := testLogger()
	r := newRunner(rule, settings, lg)
	r.start(context.Background())
	defer r.stop()

	waitFor(t, "两个 Webhook 都被调用", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return globalHits >= 1 && ownHits >= 1
	})
}

// Lucky 规则勾选全局 Webhook 时残留的自有 Webhook 在导入时关闭，避免导入后两处同时通知
func TestConvertLuckyGlobalWebhookDisablesOwn(t *testing.T) {
	raw := json.RawMessage(`[
	 {"Name":"g","Enable":true,"StunType":"tcp4","UseGlobalStunServerList":true,"TargetAddressList":["192.168.1.2"],"TargetPort":22,
	  "GlobalWebhook":true,"WebhookEnable":true,"WebhookURL":"http://stale.invalid/"},
	 {"Name":"o","Enable":true,"StunType":"tcp4","UseGlobalStunServerList":true,"TargetAddressList":["192.168.1.2"],"TargetPort":23,
	  "WebhookEnable":true,"WebhookURL":"http://own.invalid/"}
	]`)
	rules, _, _, err := convertLuckyRules(raw, nil)
	if err != nil || len(rules) != 2 {
		t.Fatalf("导入失败: %v %d", err, len(rules))
	}
	if !rules[0].UseGlobalWebhook || rules[0].Webhook.Enable {
		t.Fatalf("勾选全局的规则应关闭残留的自有 Webhook: %+v", rules[0].Webhook)
	}
	if !rules[1].Webhook.Enable {
		t.Fatalf("未勾选全局的规则应保留自有 Webhook: %+v", rules[1].Webhook)
	}
}
