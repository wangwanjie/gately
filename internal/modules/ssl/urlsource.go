package ssl

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/proxyx"
)

// 本文件实现「从 URL 拉取」证书来源：下游定期从上游（另一个 Gately 的证书下载接口、WebDAV、OpenList 等）
// 下载证书与私钥，校验通过后替换本地证书，上游暂时离线时继续使用已有证书。

const (
	// urlFetchTimeout 为一次下载的超时
	urlFetchTimeout = 60 * time.Second
	// urlMaxBytes 为单个文件大小上限
	urlMaxBytes = 1 << 20
)

// validateURLSource 校验 URL 来源的配置。
func (c *Cert) validateURLSource() error {
	c.CertURL = strings.TrimSpace(c.CertURL)
	c.KeyURL = strings.TrimSpace(c.KeyURL)
	for _, s := range []string{c.CertURL, c.KeyURL} {
		if s == "" {
			return errors.New("请填写证书与私钥的下载地址")
		}
		u, err := url.Parse(s)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("下载地址需为 http:// 或 https:// 开头的完整地址: %s", s)
		}
	}
	// 地址仍带脱敏占位符：编辑时改了地址的协议、主机或路径，旧的签名参数与密码不能沿用
	for _, s := range []string{c.CertURL, c.KeyURL} {
		if strings.Contains(s, crud.SecretMask) {
			return errors.New("下载地址已修改，请重新填写完整地址（含签名参数或密码）")
		}
	}
	// 明文 HTTP 会让令牌、密码与私钥在网络上可见，只允许发往内网地址
	if strings.TrimSpace(c.URLHeaders) != "" || hasURLUser(c.CertURL) || hasURLUser(c.KeyURL) {
		for _, s := range []string{c.CertURL, c.KeyURL} {
			if u, _ := url.Parse(s); u != nil && u.Scheme == "http" && !isPrivateHost(u.Hostname()) {
				return errors.New("请求头或地址中的密码只能经 https:// 发往公网主机，明文 http:// 仅限内网地址")
			}
		}
	}
	// 请求头仍为占位符：地址的协议或主机变了，旧请求头（常含令牌）不会发给新主机，需重新填写
	if c.URLHeaders == crud.SecretMask {
		return errors.New("下载地址的协议或主机已修改，请重新填写请求头")
	}
	if _, err := parseHeaderLines(c.URLHeaders); err != nil {
		return err
	}
	if c.URLProxy != "" {
		if err := proxyx.Validate(c.URLProxy); err != nil {
			return err
		}
	}
	return nil
}

// hasURLUser 判断地址是否带用户名或密码。
func hasURLUser(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.User != nil
}

// isPrivateHost 判断主机是否为内网地址：回环、私有、链路本地或运营商共享地址的 IP，或不带点的主机名与 .local/.lan/.internal/.home.arpa 结尾的局域网名称。
func isPrivateHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if ip, err := netip.ParseAddr(host); err == nil {
		ip = ip.Unmap()
		return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || netip.MustParsePrefix("100.64.0.0/10").Contains(ip)
	}
	if host == "localhost" || !strings.Contains(host, ".") {
		return true
	}
	for _, suf := range []string{".localhost", ".local", ".lan", ".internal", ".home.arpa"} {
		if strings.HasSuffix(host, suf) {
			return true
		}
	}
	return false
}

// parseHeaderLines 把每行一条的「名称: 值」解析为请求头。
func parseHeaderLines(s string) (http.Header, error) {
	h := http.Header{}
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		name, value, ok := strings.Cut(line, ":")
		name = strings.TrimSpace(name)
		if !ok || name == "" || strings.ContainsAny(name, " \t") {
			return nil, fmt.Errorf("请求头格式应为「名称: 值」: %s", line)
		}
		h.Add(name, strings.TrimSpace(value))
	}
	return h, nil
}

// fetchURLPEM 下载一个 PEM 文件。
func fetchURLPEM(ctx context.Context, client *http.Client, rawURL string, header http.Header) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	for k, vs := range header {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		// 错误信息里的地址可能带签名参数，只保留主机名
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, urlMaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > urlMaxBytes {
		return nil, errors.New("文件过大")
	}
	return data, nil
}

// urlRedirectPolicy 返回下载时的跳转策略：限制跳转次数，拒绝从 HTTPS 降级到 HTTP，
// 跳到其他主机时不带自定义请求头（令牌只发给配置的地址）。
func urlRedirectPolicy(header http.Header) func(*http.Request, []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("重定向次数过多")
		}
		// 不跟随从 HTTPS 降级到 HTTP 的跳转，否则请求头与私钥会以明文传输
		if via[0].URL.Scheme == "https" && req.URL.Scheme != "https" {
			return errors.New("拒绝从 HTTPS 重定向到 HTTP")
		}
		if req.URL.Host != via[0].URL.Host {
			for k := range header {
				req.Header.Del(k)
			}
		}
		return nil
	}
}

// fetchURLCert 下载并校验一对证书与私钥：必须是匹配的 PEM、叶子证书尚未过期。
func fetchURLCert(ctx context.Context, c Cert) (certPEM, keyPEM []byte, err error) {
	header, err := parseHeaderLines(c.URLHeaders)
	if err != nil {
		return nil, nil, err
	}
	client := proxyx.Client(c.URLProxy, urlFetchTimeout, false)
	client.CheckRedirect = urlRedirectPolicy(header)
	certPEM, err = fetchURLPEM(ctx, client, c.CertURL, header)
	if err != nil {
		return nil, nil, fmt.Errorf("下载证书失败: %w", err)
	}
	keyPEM, err = fetchURLPEM(ctx, client, c.KeyURL, header)
	if err != nil {
		return nil, nil, fmt.Errorf("下载私钥失败: %w", err)
	}
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return nil, nil, fmt.Errorf("下载的证书与私钥不匹配或格式错误: %w", err)
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return nil, nil, err
	}
	if time.Now().After(leaf.NotAfter) {
		return nil, nil, fmt.Errorf("下载的证书已于 %s 过期", leaf.NotAfter.Format("2006-01-02"))
	}
	// 上游的证书文件可能是证书与私钥合并的 PEM，只保留证书块
	return certOnlyPEM(certPEM), keyPEM, nil
}

// refreshURLCerts 为所有启用的 URL 来源证书下载并更新；下载在锁外进行。
func (m *Module) refreshURLCerts() {
	m.mu.Lock()
	var keys []string
	if m.cfg.Settings.Enable {
		for i := range m.cfg.Certs {
			if c := m.cfg.Certs[i]; c.Enable && c.Source == SourceURL {
				keys = append(keys, c.Key)
			}
		}
	}
	m.mu.Unlock()
	for _, key := range keys {
		m.refreshURLCert(key)
	}
}

// refreshURLCert 按当前配置下载一张 URL 来源的证书并在内容变化时应用。
// 同一证书同时只下载一次（定时检查与保存后的立即拉取可能重叠）：下载进行中再次触发时记下重跑标记，
// 当前下载结束后按最新配置再拉一次，保存新地址后的立即拉取不会被旧地址的下载吞掉。
func (m *Module) refreshURLCert(key string) {
	m.mu.Lock()
	if m.fetching[key] {
		m.refetch[key] = true
		m.mu.Unlock()
		return
	}
	m.fetching[key] = true
	m.mu.Unlock()
	for {
		m.fetchURLCertOnce(key)
		m.mu.Lock()
		if !m.refetch[key] {
			delete(m.fetching, key)
			m.mu.Unlock()
			return
		}
		delete(m.refetch, key)
		m.mu.Unlock()
	}
}

// fetchURLCertOnce 取当前配置的快照下载一次，下载期间配置有变化时丢弃结果。
func (m *Module) fetchURLCertOnce(key string) {
	m.mu.Lock()
	c := m.findLocked(key)
	if c == nil || !c.Enable || c.Source != SourceURL {
		m.mu.Unlock()
		return
	}
	snapshot := *c
	base := m.baseCtxLocked()
	m.mu.Unlock()
	ctx, cancel := context.WithTimeout(base, 2*urlFetchTimeout+10*time.Second)
	defer cancel()
	certPEM, keyPEM, err := fetchURLCert(ctx, snapshot)
	m.mu.Lock()
	defer m.mu.Unlock()
	c = m.findLocked(key)
	// 下载期间证书可能已被删除、停用或改了地址与请求头（改动会触发重跑）
	if c == nil || !c.Enable || c.Source != SourceURL || c.CertURL != snapshot.CertURL || c.KeyURL != snapshot.KeyURL || c.URLHeaders != snapshot.URLHeaders {
		return
	}
	st := m.stateLocked(key)
	if err != nil {
		st.LastError = err.Error()
		m.logs.Logger(label(c)).Warnf("从 URL 拉取证书失败: %v", err)
		return
	}
	st.LastError = ""
	if string(certPEM) == c.CertPEM && string(keyPEM) == c.KeyPEM {
		return
	}
	c.CertPEM, c.KeyPEM = string(certPEM), string(keyPEM)
	c.UpdatedAt = time.Now()
	_ = m.saveLocked()
	m.logs.Logger(label(c)).Infof("已从 URL 拉取到新证书")
	m.rebuildTLSLocked()
	m.applyMappingLocked(c, true)
	m.scheduleDeploysLocked(c)
}

// baseCtxLocked 返回模块的运行上下文，模块尚未启动时为 Background。调用方需持有 m.mu（Start 在锁内写入 ctx）。
func (m *Module) baseCtxLocked() context.Context {
	if m.ctx == nil {
		return context.Background()
	}
	return m.ctx
}

// maskURL 隐藏地址中的查询参数（常带签名）与用户名密码，供视图展示；无需隐藏时原样返回。
func maskURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.RawQuery == "" && u.User == nil) {
		return raw
	}
	u.User, u.RawQuery, u.Fragment = nil, "", ""
	return u.String() + "?" + crud.SecretMask
}

// keepURLSecrets 编辑或复制时恢复脱敏的下载地址与请求头。
// 请求头只在证书与私钥地址的协议和主机都没变时沿用；否则保留占位符交给校验报错，避免把旧令牌发给新主机。
func keepURLSecrets(old, updated *Cert) {
	keepURL(old.CertURL, &updated.CertURL)
	keepURL(old.KeyURL, &updated.KeyURL)
	if sameOrigin(old.CertURL, updated.CertURL) && sameOrigin(old.KeyURL, updated.KeyURL) {
		crud.KeepSecret(old.URLHeaders, &updated.URLHeaders)
	}
}

// sameOrigin 判断两个地址的协议与主机（含端口）是否相同。
func sameOrigin(a, b string) bool {
	ua, err1 := url.Parse(strings.TrimSpace(a))
	ub, err2 := url.Parse(strings.TrimSpace(b))
	if err1 != nil || err2 != nil || ua.Host == "" {
		return false
	}
	return strings.EqualFold(ua.Scheme, ub.Scheme) && strings.EqualFold(ua.Host, ub.Host)
}

// keepURL 编辑时地址仍为脱敏形式则沿用旧地址。
func keepURL(old string, updated *string) {
	if *updated != old && *updated == maskURL(old) {
		*updated = old
	}
}
