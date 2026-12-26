package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// 受信任设备：管理员输入验证码登录时可以勾选“在此设备上不再要求验证码”，浏览器随之得到一个信任凭据，
// 有效期内用密码登录时不再要求两步验证码。凭据只替代验证码这一步：密码照常校验，失败照常计入登录限流，
// 也不能当作会话令牌使用。
//
// 凭据绑定当前密码、两步验证密钥与会话纪元，修改密码、重新设置或关闭两步验证、退出所有设备、
// 命令行重置、恢复备份后立即失效；普通的退出登录不影响。

// TOTPTrustCookie 是信任凭据的 Cookie 名称。
const TOTPTrustCookie = "gately_totp_trust"

const (
	// defaultTOTPTrustDays 是未设置时的有效天数
	defaultTOTPTrustDays = 7
	// maxTOTPTrustDays 是有效天数的上限
	maxTOTPTrustDays = 365
)

// totpTrustPayload 是信任凭据的内容。
type totpTrustPayload struct {
	User string `json:"u"`
	// Iat 为签发时间：有效期按校验时的设置计算，缩短天数或关闭该功能对已签发的凭据同样生效
	Iat int64 `json:"i"`
	// Exp 为签发时确定的到期时间：之后调大天数不会让已经过期的凭据重新有效
	Exp int64 `json:"e"`
	// Ver、Epoch 与会话令牌的含义相同；TOTP 为两步验证密钥的摘要
	Ver   string `json:"v"`
	TOTP  string `json:"t"`
	Epoch int64  `json:"n,omitempty"`
}

// totpTrustMAC 计算信任凭据的签名。前缀使它与会话令牌、桥接凭据的签名互不通用。
func totpTrustMAC(secret, p string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("totp-trust|" + p))
	return mac.Sum(nil)
}

// totpTrustDays 返回账号设置的有效天数，未设置时为默认值，0 表示不允许信任设备。
func (a Account) totpTrustDays() int {
	if a.TOTPTrustDays == nil {
		return defaultTOTPTrustDays
	}
	return *a.TOTPTrustDays
}

// TOTPTrustDays 返回受信任设备免验证码的天数，0 表示每次登录都要求验证码。
func (m *Manager) TOTPTrustDays() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.acc.totpTrustDays()
}

// CheckTOTPTrustDays 检查天数是否在允许范围内。
func CheckTOTPTrustDays(days int) error {
	if days < 0 || days > maxTOTPTrustDays {
		return errors.New("两步验证有效期应在 0 到 365 天之间")
	}
	return nil
}

// SetTOTPTrustDays 修改受信任设备免验证码的天数并持久化，对已签发的凭据同样生效。
func (m *Manager) SetTOTPTrustDays(days int) error {
	if err := CheckTOTPTrustDays(days); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.acc.totpTrustDays() == days {
		return nil
	}
	next := m.acc
	next.TOTPTrustDays = &days
	if err := m.save(next); err != nil {
		return err
	}
	m.acc = next
	return nil
}

// issueTOTPTrust 为刚通过验证码的管理员签发信任凭据；未启用两步验证或天数为 0 时返回空串。
func issueTOTPTrust(acc Account, now time.Time) (string, time.Time) {
	days := acc.totpTrustDays()
	if acc.TOTPSecret == "" || days <= 0 {
		return "", time.Time{}
	}
	exp := now.AddDate(0, 0, days)
	body, _ := json.Marshal(totpTrustPayload{User: acc.Username, Iat: now.Unix(), Exp: exp.Unix(), Ver: hashVersion(acc.PasswordHash),
		TOTP: hashVersion(acc.TOTPSecret), Epoch: acc.SessionEpoch})
	p := base64.RawURLEncoding.EncodeToString(body)
	return p + "." + base64.RawURLEncoding.EncodeToString(totpTrustMAC(acc.SessionSecret, p)), exp
}

// totpTrusted 判断信任凭据对账号当前状态是否有效。
func totpTrusted(acc Account, value string, now time.Time) bool {
	days := acc.totpTrustDays()
	if value == "" || acc.TOTPSecret == "" || days <= 0 {
		return false
	}
	p, sig, found := strings.Cut(value, ".")
	if !found {
		return false
	}
	got, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil || !hmac.Equal(got, totpTrustMAC(acc.SessionSecret, p)) {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(p)
	if err != nil {
		return false
	}
	var pl totpTrustPayload
	if err := json.Unmarshal(raw, &pl); err != nil {
		return false
	}
	if now.Unix() >= pl.Exp || !now.Before(time.Unix(pl.Iat, 0).AddDate(0, 0, days)) {
		return false
	}
	return pl.User == acc.Username && pl.Ver == hashVersion(acc.PasswordHash) && pl.TOTP == hashVersion(acc.TOTPSecret) && pl.Epoch == acc.SessionEpoch
}

// VerifyTOTPTrust 判断信任凭据是否由本实例签发且仍然有效。
func (m *Manager) VerifyTOTPTrust(value string) bool {
	m.mu.RLock()
	acc := m.acc
	m.mu.RUnlock()
	return totpTrusted(acc, value, m.now())
}
