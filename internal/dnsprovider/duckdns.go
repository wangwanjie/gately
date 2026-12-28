package dnsprovider

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// 本文件实现 DuckDNS（https://www.duckdns.org/spec.jsp）。它只有一个更新接口，限制如下：
//   - 每个域名各有一条 A、AAAA、TXT，TXT 对其下所有子域名生效（_acme-challenge.foo 与 foo 共用一条）；
//   - clear=true 会同时清除 A 与 AAAA，不能只清除其中一种；
//   - 没有查询接口，当前地址只能向权威 DNS 查询。

const duckdnsZone = "duckdns.org"

// duckdnsTXTInterval 与 DuckDNS 的 TXT TTL（60 秒）一致。
const duckdnsTXTInterval = 60 * time.Second

// duckdnsRestoreTimeout 是清除后恢复另一种地址的总时限。
const duckdnsRestoreTimeout = 30 * time.Second

type duckdns struct {
	token    string
	hc       *http.Client
	endpoint string
	// nameservers 为权威 DNS（host:port），留空使用官方服务器，测试中替换
	nameservers []string
	// current 缓存删除过程中各域名的地址（键为 "类型 域名"）。同一次操作先后删除 A 与 AAAA 时，
	// 权威 DNS 可能还没有更新，不能重新查询，否则会把刚删除的地址恢复回去。
	// 每次删除操作使用新的实例并逐条调用，不需要加锁
	current map[string]string
}

var (
	_ SingleTXTProvider = (*duckdns)(nil)
	_ recordDeleter     = (*duckdns)(nil)
)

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

// findRecords 向权威 DNS 查询当前地址。A 与 AAAA 都要查到结果：清除时两种会一起被清掉，另一种需要恢复。
func (d *duckdns) findRecords(ctx context.Context, r Record) ([]remoteRecord, error) {
	name, err := duckdnsName(r.FQDN())
	if err != nil {
		return nil, err
	}
	// 下级名称与账号域名共用解析，清除会连带清掉账号域名的地址，它可能由另一条记录在使用
	if base := name + "." + duckdnsZone; !strings.EqualFold(r.FQDN(), base) {
		return nil, fmt.Errorf("%s 与 %s 共用 DuckDNS 的解析，不能单独删除", r.FQDN(), base)
	}
	if _, ok := d.current[r.Type+" "+name]; !ok {
		v4, err := d.lookup(ctx, name, dnsmessage.TypeA)
		if err != nil {
			return nil, err
		}
		v6, err := d.lookup(ctx, name, dnsmessage.TypeAAAA)
		if err != nil {
			return nil, err
		}
		if d.current == nil {
			d.current = make(map[string]string)
		}
		d.current["A "+name], d.current["AAAA "+name] = v4, v6
	}
	v := d.current[r.Type+" "+name]
	if v == "" {
		return nil, nil
	}
	return []remoteRecord{{id: name, values: []string{v}}}, nil
}

// removeRecord 清除域名的地址，并恢复不在本次删除范围内的另一种地址。
func (d *duckdns) removeRecord(ctx context.Context, r Record, rec remoteRecord) error {
	name := rec.id
	if err := d.update(ctx, url.Values{"domains": {name}, "clear": {"true"}}); err != nil {
		return err
	}
	d.current[r.Type+" "+name] = ""
	other := "AAAA"
	if r.Type == "AAAA" {
		other = "A"
	}
	v := d.current[other+" "+name]
	if v == "" {
		return nil
	}
	// 清除已经生效，即使请求方此时断开也要把另一种地址写回去
	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), duckdnsRestoreTimeout)
	defer cancel()
	if _, err := UpsertWithRetry(rctx, d, Record{Zone: duckdnsZone, Sub: name, Type: other, Value: v}); err != nil {
		return fmt.Errorf("DuckDNS 只能同时清除 A 与 AAAA，清除后恢复 %s %s 失败，请手动恢复: %w", other, v, err)
	}
	return nil
}

// lookup 依次向权威 DNS 查询 name 的地址，没有记录时返回空字符串。
func (d *duckdns) lookup(ctx context.Context, name string, typ dnsmessage.Type) (string, error) {
	servers := d.nameservers
	if len(servers) == 0 {
		servers = []string{"ns1.duckdns.org:53", "ns2.duckdns.org:53", "ns3.duckdns.org:53"}
	}
	var errs []error
	for _, s := range servers {
		v, err := queryAuthoritative(ctx, s, name+"."+duckdnsZone+".", typ)
		if err == nil {
			return v, nil
		}
		errs = append(errs, err)
	}
	return "", fmt.Errorf("向 DuckDNS 的权威 DNS 查询 %s 的当前地址失败，未删除: %w", name, errors.Join(errs...))
}

// queryAuthoritative 向 server 查询 A 或 AAAA。只接受带权威标志的应答：
// 出站 DNS 被路由器或代理接管时，应答可能是缓存、伪造地址或被过滤掉的 AAAA，据此清除会丢失另一种地址。
func queryAuthoritative(ctx context.Context, server, fqdn string, typ dnsmessage.Type) (string, error) {
	name, err := dnsmessage.NewName(fqdn)
	if err != nil {
		return "", err
	}
	id := uint16(time.Now().UnixNano())
	q := dnsmessage.Message{
		Header:    dnsmessage.Header{ID: id},
		Questions: []dnsmessage.Question{{Name: name, Type: typ, Class: dnsmessage.ClassINET}},
	}
	pkt, err := q.Pack()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "udp", server)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}
	if _, err := conn.Write(pkt); err != nil {
		return "", err
	}
	buf := make([]byte, 1500)
	n, err := conn.Read(buf)
	if err != nil {
		return "", err
	}
	var m dnsmessage.Message
	if err := m.Unpack(buf[:n]); err != nil {
		return "", err
	}
	if !m.Response || m.ID != id {
		return "", fmt.Errorf("%s 返回了不匹配的应答", server)
	}
	if !m.Authoritative {
		return "", fmt.Errorf("%s 的应答不是权威应答，DNS 可能被本地网络接管", server)
	}
	if m.RCode != dnsmessage.RCodeSuccess && m.RCode != dnsmessage.RCodeNameError {
		return "", fmt.Errorf("%s 返回 %s", server, m.RCode)
	}
	for _, a := range m.Answers {
		switch b := a.Body.(type) {
		case *dnsmessage.AResource:
			if typ == dnsmessage.TypeA {
				return netip.AddrFrom4(b.A).String(), nil
			}
		case *dnsmessage.AAAAResource:
			if typ == dnsmessage.TypeAAAA {
				return netip.AddrFrom16(b.AAAA).String(), nil
			}
		}
	}
	return "", nil
}
