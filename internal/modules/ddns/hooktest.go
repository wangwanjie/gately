package ddns

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/dnsprovider"
	"github.com/wangwanjie/gately/internal/hooktest"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/ipsource"
	"github.com/wangwanjie/gately/internal/stunaddr"
	"github.com/wangwanjie/gately/internal/webhook"
)

// webhookVarOrder 是任务 Webhook 可用变量的展示顺序。
var webhookVarOrder = []string{"ipAddr", "ipv4Addr", "ipv6Addr", "successDomains", "failedDomains", "successDomainsLine", "failedDomainsLine", "taskName", "time"}

// 获取不到地址时测试使用的示例地址（RFC 5737 / RFC 3849 文档地址段）
const (
	sampleIPv4 = "198.51.100.7"
	sampleIPv6 = "2001:db8::7"
)

// webhookVars 返回任务 Webhook 使用的变量（不含 {STUN_规则名_PORT} 等引用变量）。
func webhookVars(taskName, v4, v6 string, success, failed []string) map[string]string {
	// ipAddr 优先取 IPv4，仅有 IPv6 时为 IPv6
	ipAddr := v4
	if ipAddr == "" {
		ipAddr = v6
	}
	return map[string]string{
		"ipv4Addr":           v4,
		"ipv6Addr":           v6,
		"ipAddr":             ipAddr,
		"successDomains":     strings.Join(success, ","),
		"failedDomains":      strings.Join(failed, ","),
		"successDomainsLine": strings.Join(success, "\n"),
		"failedDomainsLine":  strings.Join(failed, "\n"),
		"taskName":           taskName,
		"time":               time.Now().Format("2006-01-02 15:04:05"),
	}
}

// handleTestWebhook 处理 POST /test-webhook：用对话框中（可以尚未保存的）任务配置实际调用一次 Webhook。
// IPv4 / IPv6 按任务的 IP 来源现取（任务记录用不到的地址族与正式同步一样为空），取不到时用示例地址；
// 成功域名为任务中已启用的记录，失败域名为空，二者都是示例值。
func (m *Module) handleTestWebhook(w http.ResponseWriter, r *http.Request) {
	var t Task
	if err := httpx.ReadJSON(r, &t); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	cfg := t.Webhook
	cfg.Enable = true
	if err := cfg.Validate(); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	timeout := time.Duration(t.HTTPTimeout) * time.Second
	if timeout <= 0 {
		timeout = defaultTimeout * time.Second
	}
	samples := []string{"successDomains", "failedDomains", "successDomainsLine", "failedDomainsLine"}
	needV4, needV6 := t.needs()
	fetch := func(need bool, src ipsource.Source, fam ipsource.Family, sample, name string) string {
		if !need {
			return ""
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout*2)
		defer cancel()
		addr, err := ipGetter(ctx, src, fam)
		if err != nil {
			samples = append(samples, name)
			return sample
		}
		return addr.String()
	}
	v4 := fetch(needV4, t.IPv4, ipsource.IPv4, sampleIPv4, "ipv4Addr")
	v6 := fetch(needV6, t.IPv6, ipsource.IPv6, sampleIPv6, "ipv6Addr")
	// ipAddr 取自 IPv4（没有时取 IPv6），跟随其来源是否为示例
	if (v4 != "" && slices.Contains(samples, "ipv4Addr")) || (v4 == "" && slices.Contains(samples, "ipv6Addr")) {
		samples = append(samples, "ipAddr")
	}
	var success []string
	for _, rec := range t.Records {
		if rec.Enable {
			success = append(success, dnsprovider.Record{Zone: rec.Zone, Sub: rec.Sub}.FQDN())
		}
	}
	vars := webhookVars(t.Name, v4, v6, success, nil)
	stunVals, missing := stunaddr.Vars(webhookTexts(cfg)...)
	for k, v := range stunVals {
		vars[k] = v
	}
	res := hooktest.Result{Vars: hooktest.NewVars(webhookVarOrder, vars, samples...)}
	res.MissingStunRules = missing
	trial := webhook.Try(r.Context(), cfg, vars)
	res.Webhook = &trial
	httpx.OK(w, res)
}
