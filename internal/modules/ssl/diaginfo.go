package ssl

import (
	"strings"
	"time"
)

// 没有可用证书覆盖域名的原因，供 Web 服务的站点体检区分“未签发”与其他情况。
const (
	// MissingObtaining 证书正在申请
	MissingObtaining = "obtaining"
	// MissingFailed 证书申请失败，detail 为最近一次的错误
	MissingFailed = "failed"
	// MissingExpired 覆盖域名的证书都已过期，detail 为最晚的到期时间（RFC 3339）
	MissingExpired = "expired"
	// MissingDisabled 覆盖域名的证书已停用
	MissingDisabled = "disabled"
	// MissingPending 已添加证书但尚未签发（自动续签关闭或还没到首次申请的时间）
	MissingPending = "pending"
)

// CertMissingReason 说明为什么没有可用证书覆盖 name：返回原因（见 Missing* 常量，没有任何相关证书时为空）、
// 证书的名称（备注或 key，供界面定位）与补充说明。只读取配置与运行状态，不发起任何网络请求。
func (m *Module) CertMissingReason(name string) (reason, cert, detail string) {
	name = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(name), "."))
	if name == "" {
		return "", "", ""
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	// 按优先级记录第一张命中的证书：正在申请 > 申请失败 > 已过期 > 已停用 > 尚未签发
	rank := map[string]int{MissingObtaining: 5, MissingFailed: 4, MissingExpired: 3, MissingDisabled: 2, MissingPending: 1}
	var latest time.Time
	// valid 表示有启用且未过期的证书覆盖该域名，此时不是缺少证书，不作解释
	valid := false
	for i := range m.cfg.Certs {
		c := &m.cfg.Certs[i]
		var domains []string
		var notAfter time.Time
		if c.CertPEM != "" {
			if info, err := certInfo(c.CertPEM); err == nil {
				domains, notAfter = info.Domains, info.NotAfter
			}
		}
		if len(domains) == 0 && c.Source == SourceACME {
			domains = c.ACME.Domains
		}
		if !certCovers(domains, name) {
			continue
		}
		var r, d string
		st := m.states[c.Key]
		switch {
		case !c.Enable:
			r = MissingDisabled
		case st != nil && st.Obtaining:
			r = MissingObtaining
		case st != nil && st.LastError != "" && (c.CertPEM == "" || time.Now().After(notAfter)):
			r, d = MissingFailed, st.LastError
		case c.CertPEM != "" && !notAfter.IsZero() && time.Now().After(notAfter):
			r = MissingExpired
			if notAfter.After(latest) {
				latest = notAfter
			}
			d = latest.UTC().Format(time.RFC3339)
		case c.CertPEM == "":
			r = MissingPending
		default:
			valid = true
			continue
		}
		if rank[r] > rank[reason] {
			reason, detail = r, d
			cert = c.Name
			if cert == "" {
				cert = c.Remark
			}
			if cert == "" {
				cert = c.Key
			}
		} else if r == MissingExpired && reason == MissingExpired {
			detail = latest.UTC().Format(time.RFC3339)
		}
	}
	if valid {
		return "", "", ""
	}
	return reason, cert, detail
}

// certCovers 判断证书域名列表是否覆盖 name：精确相同，或 *.根域名 覆盖其下一级子域名。
func certCovers(domains []string, name string) bool {
	for _, d := range domains {
		d = strings.ToLower(strings.TrimSpace(d))
		if d == name {
			return true
		}
		if rest, ok := strings.CutPrefix(d, "*."); ok {
			if i := strings.IndexByte(name, '.'); i > 0 && name[i+1:] == rest {
				return true
			}
		}
	}
	return false
}
