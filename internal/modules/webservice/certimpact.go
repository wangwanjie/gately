package webservice

// 证书变更影响（管理体验第 5 阶段 5A 的证书替代匹配）：删除或停用一张证书前，列出当前由它提供 HTTPS 的站点域名，
// 以及去掉它之后握手会改用哪张证书（没有替代时这些域名将无法建立 HTTPS 连接）。
// 证书的选择由证书模块的 CertFor 计算，与握手时 GetCertificate 使用同一套选择与查找规则；
// 站点域名到证书名称的转换与站点行显示证书、网络自检相同（certCheckName）。只读，不改变任何配置。

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/modules/ssl"
)

// certMatcher 是证书模块提供的证书选择查询（*ssl.Module 实现）。
type certMatcher interface {
	CertFor(names []string, without string) map[string]ssl.CertMatch
}

// CertImpactSite 是一个当前使用该证书的站点域名。
type CertImpactSite struct {
	Listener     string `json:"listener"`
	ListenerName string `json:"listenerName"`
	Site         string `json:"site"`
	SiteName     string `json:"siteName"`
	Default      bool   `json:"default,omitempty"`
	Domain       string `json:"domain"`
	// Enabled 为站点与所在监听是否都已启用
	Enabled bool `json:"enabled"`
	// Alternative 为去掉该证书后握手会选用的证书；为空表示没有替代，该域名将无法建立 HTTPS 连接
	Alternative *ssl.CertMatch `json:"alternative,omitempty"`
}

// CertImpact 是一张证书的变更影响。
type CertImpact struct {
	Cert  string           `json:"cert"`
	Sites []CertImpactSite `json:"sites"`
	// Revision 为 Web 服务监听配置与证书选择结果的摘要，配置变化后不同，删除或停用前据此重新核对
	Revision string `json:"revision"`
}

// handleCertImpact 处理 GET /cert-impact?cert=证书key。
func (m *Module) handleCertImpact(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSpace(r.URL.Query().Get("cert"))
	if key == "" {
		httpx.Error(w, http.StatusBadRequest, "缺少证书")
		return
	}
	cm, ok := m.certs.(certMatcher)
	if !ok || cm == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "证书模块不可用")
		return
	}
	httpx.OK(w, m.certImpact(cm, key))
}

// certImpact 计算证书 key 的变更影响。
func (m *Module) certImpact(cm certMatcher, key string) CertImpact {
	type ref struct {
		site CertImpactSite
		name string
	}
	var refs []ref
	var names []string
	m.mu.Lock()
	for _, l := range m.cfg.Listeners {
		if !l.TLS {
			continue
		}
		all := append([]Site{}, l.Sites...)
		if l.Default.Enable {
			all = append(all, l.Default)
		}
		for i, s := range all {
			isDefault := i == len(l.Sites)
			for _, d := range s.Domains {
				name, ok := certCheckName(d)
				if !ok {
					continue
				}
				refs = append(refs, ref{name: name, site: CertImpactSite{Listener: l.Key, ListenerName: l.Name, Site: s.Key, SiteName: siteLabel(s),
					Default: isDefault, Domain: d, Enabled: l.Enable && s.Enable}})
				names = append(names, name)
			}
		}
	}
	m.mu.Unlock()
	// 在模块锁之外查询证书模块，避免两个模块的锁相互嵌套
	cur := cm.CertFor(names, "")
	alt := cm.CertFor(names, key)
	out := CertImpact{Cert: key, Sites: []CertImpactSite{}}
	for _, rf := range refs {
		if cur[rf.name].Key != key {
			continue
		}
		s := rf.site
		if a, ok := alt[rf.name]; ok {
			s.Alternative = &a
		}
		out.Sites = append(out.Sites, s)
	}
	sum := sha256.New()
	_ = json.NewEncoder(sum).Encode(out.Sites)
	out.Revision = hex.EncodeToString(sum.Sum(nil)[:12])
	return out
}
