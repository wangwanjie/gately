package sitediag

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// 连接错误的类别，界面按类别给出原因说明。
const (
	ErrTimeout     = "timeout"
	ErrCanceled    = "canceled"
	ErrRefused     = "refused"
	ErrReset       = "reset"
	ErrUnreachable = "unreachable"
	ErrDNS         = "dns"
	ErrTLS         = "tls"
	ErrOther       = "other"
)

// ClassifyErr 把拨号与请求错误归类。
func ClassifyErr(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, context.Canceled) {
		return ErrCanceled
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, os.ErrDeadlineExceeded) {
		return ErrTimeout
	}
	var de *net.DNSError
	if errors.As(err, &de) {
		if de.IsTimeout {
			return ErrTimeout
		}
		return ErrDNS
	}
	switch {
	case errors.Is(err, syscall.ECONNREFUSED):
		return ErrRefused
	case errors.Is(err, syscall.ECONNRESET), errors.Is(err, syscall.EPIPE):
		return ErrReset
	case errors.Is(err, syscall.ENETUNREACH), errors.Is(err, syscall.EHOSTUNREACH):
		return ErrUnreachable
	}
	var (
		ce  *tls.CertificateVerificationError
		rhe tls.RecordHeaderError
		ua  x509.UnknownAuthorityError
		hn  x509.HostnameError
		ci  x509.CertificateInvalidError
	)
	if errors.As(err, &ce) || errors.As(err, &rhe) || errors.As(err, &ua) || errors.As(err, &hn) || errors.As(err, &ci) {
		return ErrTLS
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return ErrTimeout
	}
	// 部分平台的错误没有包装系统错误码，按文字兜底
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "connection refused"):
		return ErrRefused
	case strings.Contains(msg, "connection reset"), strings.Contains(msg, "broken pipe"):
		return ErrReset
	case strings.Contains(msg, "no route to host"), strings.Contains(msg, "network is unreachable"):
		return ErrUnreachable
	case strings.Contains(msg, "tls:"), strings.Contains(msg, "x509:"):
		return ErrTLS
	case strings.Contains(msg, "timeout"):
		return ErrTimeout
	}
	return ErrOther
}

// formatSeconds 把时长格式化为秒数文字（最多一位小数）。
func formatSeconds(d time.Duration) string {
	return strconv.FormatFloat(d.Seconds(), 'f', -1, 64)
}

// FormatSeconds 是 formatSeconds 的导出版本，供调用方填写证据参数。
func FormatSeconds(d time.Duration) string {
	return formatSeconds(d.Round(100 * time.Millisecond))
}

// Millis 把时长格式化为毫秒数文字。
func Millis(d time.Duration) string {
	return strconv.FormatInt(d.Milliseconds(), 10)
}

// ExpiringDays 为证书即将到期的提醒天数。
const ExpiringDays = 7

// Fingerprint 返回证书的 SHA-256 指纹（十六进制）。
func Fingerprint(leaf *x509.Certificate) string {
	if leaf == nil {
		return ""
	}
	sum := sha256.Sum256(leaf.Raw)
	return hex.EncodeToString(sum[:])
}

// LeafOf 返回 tls.Certificate 的叶子证书，解析失败时返回 nil。
func LeafOf(c *tls.Certificate) *x509.Certificate {
	if c == nil {
		return nil
	}
	if c.Leaf != nil {
		return c.Leaf
	}
	if len(c.Certificate) == 0 {
		return nil
	}
	leaf, err := x509.ParseCertificate(c.Certificate[0])
	if err != nil {
		return nil
	}
	return leaf
}

// CheckLeaf 检查证书对域名 name 是否有效：名称是否匹配、是否过期或尚未生效、是否即将到期。
// 证书链是否被浏览器信任取决于访客设备，这里只记录签发者与是否自签。
func CheckLeaf(c *Check, leaf *x509.Certificate, name string, now time.Time) {
	if leaf == nil {
		c.Add("cert.unparsable", StatusError)
		return
	}
	names := leaf.DNSNames
	for _, ip := range leaf.IPAddresses {
		names = append(names, ip.String())
	}
	if len(names) == 0 && leaf.Subject.CommonName != "" {
		names = []string{leaf.Subject.CommonName}
	}
	days := int(leaf.NotAfter.Sub(now).Hours() / 24)
	c.Add("cert.summary", StatusInfo,
		"names", strings.Join(limitList(names, 6), ", "),
		"issuer", issuerName(leaf),
		"notAfter", leaf.NotAfter.UTC().Format(time.RFC3339),
		"days", strconv.Itoa(days))
	if name != "" {
		if err := leaf.VerifyHostname(name); err != nil {
			c.Add("cert.nameMismatch", StatusError, "domain", name)
		} else {
			c.Add("cert.nameOk", StatusOK, "domain", name)
		}
	}
	switch {
	case now.After(leaf.NotAfter):
		c.Add("cert.expired", StatusError, "notAfter", leaf.NotAfter.UTC().Format(time.RFC3339))
	case now.Before(leaf.NotBefore):
		c.Add("cert.notYetValid", StatusError, "notBefore", leaf.NotBefore.UTC().Format(time.RFC3339))
	case leaf.NotAfter.Sub(now) < ExpiringDays*24*time.Hour:
		c.Add("cert.expiring", StatusWarn, "days", strconv.Itoa(days))
	default:
		c.Add("cert.valid", StatusOK, "days", strconv.Itoa(days))
	}
	if isSelfSigned(leaf) {
		c.Add("cert.selfSigned", StatusWarn)
	}
}

// issuerName 返回签发者的可读名称。
func issuerName(leaf *x509.Certificate) string {
	if leaf.Issuer.CommonName != "" {
		if len(leaf.Issuer.Organization) > 0 && !strings.Contains(leaf.Issuer.CommonName, leaf.Issuer.Organization[0]) {
			return leaf.Issuer.Organization[0] + " " + leaf.Issuer.CommonName
		}
		return leaf.Issuer.CommonName
	}
	if len(leaf.Issuer.Organization) > 0 {
		return leaf.Issuer.Organization[0]
	}
	return leaf.Issuer.String()
}

// isSelfSigned 判断证书是否自签（签发者与主体相同且能用自身公钥验证签名）。
func isSelfSigned(leaf *x509.Certificate) bool {
	if leaf.Issuer.String() != leaf.Subject.String() {
		return false
	}
	// 叶子证书通常不是 CA，不能用 CheckSignatureFrom（它要求签发者有证书签名权限），直接校验签名
	return leaf.CheckSignature(leaf.SignatureAlgorithm, leaf.RawTBSCertificate, leaf.Signature) == nil
}

func limitList(list []string, n int) []string {
	if len(list) <= n {
		return list
	}
	out := append([]string{}, list[:n]...)
	return append(out, "…")
}

// AuthKind 是站点配置的认证方式。
type AuthKind string

const (
	AuthNone    AuthKind = "none"
	AuthBasic   AuthKind = "basic"
	AuthWeb     AuthKind = "web"
	AuthForward AuthKind = "forward"
)

// AuthResponse 是未带任何凭据访问站点得到的响应。
type AuthResponse struct {
	Status   int
	Location string
	// Challenge 为 WWW-Authenticate 响应头
	Challenge string
}

// FromHTTP 从响应中提取认证判断需要的字段。
func FromHTTP(resp *http.Response) AuthResponse {
	return AuthResponse{Status: resp.StatusCode, Location: resp.Header.Get("Location"), Challenge: resp.Header.Get("WWW-Authenticate")}
}

// CheckAuth 按站点的认证方式判断未登录访问得到的响应是否符合预期。loginPrefix 为网页认证登录页的路径前缀。
func CheckAuth(c *Check, kind AuthKind, resp AuthResponse, loginPrefix string) {
	st := strconv.Itoa(resp.Status)
	loc := redactLocation(resp.Location)
	switch {
	case resp.Status == http.StatusForbidden:
		// 403 多为 IP 访问控制、国家过滤或敲门准入拒绝了本机来源，认证跳转无法验证
		c.Add("auth.forbidden", StatusWarn, "status", st)
		return
	case resp.Status == http.StatusMisdirectedRequest:
		c.Add("auth.misdirected", StatusWarn, "status", st)
		return
	}
	switch kind {
	case AuthBasic:
		switch {
		case resp.Status == http.StatusUnauthorized && strings.HasPrefix(strings.ToLower(resp.Challenge), "basic"):
			c.Add("auth.basicChallenge", StatusOK)
		case resp.Status == http.StatusUnauthorized:
			c.Add("auth.unauthorized", StatusOK, "status", st)
		case resp.Status < 400:
			c.Add("auth.notEnforced", StatusWarn, "status", st)
		default:
			c.Add("auth.unexpected", StatusWarn, "status", st)
		}
	case AuthWeb:
		switch {
		case isRedirect(resp.Status) && isLoginRedirect(resp.Location, loginPrefix):
			c.Add("auth.loginRedirect", StatusOK, "location", loc)
		case resp.Status == http.StatusUnauthorized:
			c.Add("auth.unauthorized", StatusOK, "status", st)
		case isRedirect(resp.Status):
			c.Add("auth.redirectElsewhere", StatusWarn, "status", st, "location", loc)
		case resp.Status < 400:
			c.Add("auth.notEnforced", StatusWarn, "status", st)
		default:
			c.Add("auth.unexpected", StatusWarn, "status", st)
		}
	case AuthForward:
		switch {
		case resp.Status == http.StatusUnauthorized:
			c.Add("auth.forwardChallenge", StatusOK, "status", st)
		case isRedirect(resp.Status):
			c.Add("auth.forwardRedirect", StatusOK, "status", st, "location", loc)
		case resp.Status >= 500:
			// 转发认证服务不可达时 Gately 返回 5xx，访客一律无法访问
			c.Add("auth.forwardDown", StatusError, "status", st)
		case resp.Status < 400:
			c.Add("auth.notEnforced", StatusWarn, "status", st)
		default:
			c.Add("auth.unexpected", StatusWarn, "status", st)
		}
	default:
		switch {
		case resp.Status == http.StatusUnauthorized:
			c.Add("auth.backendAuth", StatusInfo, "status", st)
		case isRedirect(resp.Status):
			c.Add("auth.redirect", StatusInfo, "status", st, "location", loc)
		case resp.Status >= 500:
			c.Add("auth.serverError", StatusWarn, "status", st)
		case resp.Status >= 400:
			c.Add("auth.publicStatus", StatusInfo, "status", st)
		default:
			c.Add("auth.public", StatusOK, "status", st)
		}
	}
}

func isRedirect(code int) bool {
	return code == http.StatusMovedPermanently || code == http.StatusFound || code == http.StatusSeeOther ||
		code == http.StatusTemporaryRedirect || code == http.StatusPermanentRedirect
}

// isLoginRedirect 判断跳转地址是否为 Gately 网页认证的登录页（相对路径或同站绝对地址）。
func isLoginRedirect(location, prefix string) bool {
	if location == "" || prefix == "" {
		return false
	}
	u, err := url.Parse(location)
	if err != nil {
		return false
	}
	return strings.HasPrefix(u.Path, prefix+"/login")
}

// redactLocation 去掉跳转地址中的查询串与用户信息，避免把令牌、state 等写进报告。
func redactLocation(location string) string {
	if location == "" {
		return ""
	}
	u, err := url.Parse(location)
	if err != nil {
		return ""
	}
	u.User = nil
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	return u.String()
}
