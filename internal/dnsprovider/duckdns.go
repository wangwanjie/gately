package dnsprovider

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// 本文件实现 DuckDNS（https://www.duckdns.org/spec.jsp）。它只有一个更新接口：
//   - 每个域名各有一条 A、AAAA、TXT，TXT 对其下所有子域名生效（_acme-challenge.foo 与 foo 共用一条）。

const duckdnsZone = "duckdns.org"

// duckdnsTXTInterval 与 DuckDNS 的 TXT TTL（60 秒）一致。
const duckdnsTXTInterval = 60 * time.Second

type duckdns struct {
	token    string
	hc       *http.Client
	endpoint string
}

var _ SingleTXTProvider = (*duckdns)(nil)

// update 调用更新接口。令牌在查询串里，返回的错误需要去掉它。
func (d *duckdns) update(ctx context.Context, q url.Values) error {
	q.Set("token", d.token)
	req, err := ctxReq(ctx, http.MethodGet, d.endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return errors.New("DuckDNS: " + redactSecret(err.Error(), d.token))
	}
	resp, err := d.hc.Do(req)
	if err != nil {
		// 只保留原因，请求地址中有令牌；保留错误链供 IsRetryable 判断
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return fmt.Errorf("DuckDNS: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024))
	if err != nil {
		return fmt.Errorf("DuckDNS: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("DuckDNS: %w", &HTTPError{Status: resp.StatusCode, Body: redactSecret(string(body), d.token)})
	}
	switch got := strings.TrimSpace(string(body)); got {
	case "OK":
		return nil
	case "KO":
		// 接口不区分原因，令牌错误与域名不属于该账号都只返回 KO
		return errors.New("DuckDNS 拒绝了请求（KO），请检查 Token 是否正确、域名是否在该账号下")
	default:
		return fmt.Errorf("DuckDNS 返回 %q", redactSecret(got, d.token))
	}
}

// Upsert 调用更新接口。DuckDNS 不提供查询，重复提交由调用方的缓存避免。
func (d *duckdns) Upsert(ctx context.Context, r Record) (string, error) {
	// DuckDNS 的主域名固定为 duckdns.org，子域名即账号下的域名
	q := url.Values{"domains": {strings.TrimSuffix(r.FQDN(), "."+duckdnsZone)}}
	if r.Type == "AAAA" {
		q.Set("ipv6", r.Value)
	} else {
		q.Set("ip", r.Value)
	}
	if err := d.update(ctx, q); err != nil {
		return "", err
	}
	return ActionUpdated, nil
}

// duckdnsName 返回 fqdn 所属的账号域名（duckdns.org 前的一段），
// 例如 _acme-challenge.foo.duckdns.org 与 a.foo.duckdns.org 都返回 foo。
func duckdnsName(fqdn string) (string, error) {
	sub, ok := SubForZone(fqdn, duckdnsZone)
	if !ok || sub == "@" {
		return "", fmt.Errorf("%s 不是 DuckDNS 的域名（应为 <名称>.duckdns.org）", fqdn)
	}
	name := sub[strings.LastIndexByte(sub, '.')+1:]
	if name == "" || name == "_acme-challenge" {
		return "", fmt.Errorf("%s 不是 DuckDNS 的域名（应为 <名称>.duckdns.org）", fqdn)
	}
	return name, nil
}

// AddTXT 写入验证值，会覆盖该域名原有的 TXT。
func (d *duckdns) AddTXT(ctx context.Context, zone, sub, value string) error {
	name, err := duckdnsName(Record{Zone: zone, Sub: sub}.FQDN())
	if err != nil {
		return err
	}
	return d.update(ctx, url.Values{"domains": {name}, "txt": {value}})
}

// DeleteTXT 清除该域名的 TXT。每个域名只有一条，逐个验证时清除的就是刚写入的值；带 txt 参数时 clear 不影响 A/AAAA。
func (d *duckdns) DeleteTXT(ctx context.Context, zone, sub, value string) error {
	name, err := duckdnsName(Record{Zone: zone, Sub: sub}.FQDN())
	if err != nil {
		return err
	}
	return d.update(ctx, url.Values{"domains": {name}, "txt": {value}, "clear": {"true"}})
}

// TXTInterval 等待上一个验证值的缓存过期。
func (d *duckdns) TXTInterval() time.Duration {
	return duckdnsTXTInterval
}

// TXTZone 返回固定的主域名。duckdns.org 本身是公共后缀，按 SOA 识别会被当作不可用的区域。
func (d *duckdns) TXTZone() string {
	return duckdnsZone
}
