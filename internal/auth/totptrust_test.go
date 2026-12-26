package auth

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// trustManager 返回已启用两步验证的管理器、密码、密钥与可拨动的时钟。
func trustManager(t *testing.T) (*Manager, string, string, *time.Time) {
	t.Helper()
	m, pass := newTestManager(t)
	now := time.Now()
	m.now = func() time.Time { return now }
	secret := NewTOTPSecret()
	if err := m.SetTOTP(pass, "", secret); err != nil {
		t.Fatal(err)
	}
	return m, pass, secret, &now
}

// trustLogin 用新的验证码登录并信任设备，返回信任凭据。
func trustLogin(t *testing.T, m *Manager, pass, secret string, now *time.Time) LoginResult {
	t.Helper()
	// 每个时间步的验证码只能用一次，拨到下一步
	*now = now.Add(totpPeriod * time.Second)
	code, _ := totpCode(secret, now.Unix()/totpPeriod)
	res, err := m.LoginWith("1.1.1.1", m.Username(), pass, LoginOptions{Code: code, TrustDevice: true})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestTOTPTrustSkipsCode(t *testing.T) {
	m, pass, secret, now := trustManager(t)
	if d := m.TOTPTrustDays(); d != 7 {
		t.Fatalf("默认应为 7 天，实际 %d", d)
	}
	// 不勾选时不签发
	code, _ := totpCode(secret, now.Unix()/totpPeriod)
	res, err := m.LoginWith("1.1.1.1", "admin", pass, LoginOptions{Code: code})
	if err != nil || res.Trust != "" {
		t.Fatalf("未勾选时不应签发凭据: %+v %v", res, err)
	}
	first := trustLogin(t, m, pass, secret, now)
	if first.Trust == "" || first.ByTrust || !first.TrustExp.Equal(now.AddDate(0, 0, 7)) {
		t.Fatalf("应签发 7 天的凭据: %+v", first)
	}
	// 退出登录不影响信任
	if err := m.Revoke(first.Token); err != nil {
		t.Fatal(err)
	}
	*now = now.AddDate(0, 0, 7).Add(-time.Second)
	res, err = m.LoginWith("1.1.1.1", "admin", pass, LoginOptions{Trust: first.Trust, TrustDevice: true})
	if err != nil || !res.ByTrust || res.Token == "" {
		t.Fatalf("有效期内应免验证码: %+v %v", res, err)
	}
	if res.Trust != "" {
		t.Fatal("凭信任凭据登录不应顺延有效期")
	}
	*now = now.Add(time.Second)
	if _, err := m.LoginWith("1.1.1.1", "admin", pass, LoginOptions{Trust: first.Trust}); !errors.Is(err, ErrTOTPRequired) {
		t.Fatalf("到期后应要求验证码: %v", err)
	}
}

// 信任凭据不能代替密码、不能当会话令牌，填了错误验证码也不会被它放行。
func TestTOTPTrustLimits(t *testing.T) {
	m, pass, secret, now := trustManager(t)
	res := trustLogin(t, m, pass, secret, now)
	if _, err := m.LoginWith("1.1.1.1", "admin", "wrong", LoginOptions{Trust: res.Trust}); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("密码错误应被拒: %v", err)
	}
	if _, err := m.LoginWith("1.1.1.1", "admin", pass, LoginOptions{Code: "000000x", Trust: res.Trust}); err == nil {
		t.Fatal("填写了错误验证码时应被拒")
	}
	if _, ok := m.Identify(res.Trust); ok {
		t.Fatal("信任凭据不能当会话令牌使用")
	}
	if m.VerifyTOTPTrust(res.Token) {
		t.Fatal("会话令牌不能当信任凭据使用")
	}
	p, sig, _ := strings.Cut(res.Trust, ".")
	for _, v := range []string{"", "x", ".", p, p + ".", "A" + p + "." + sig, p + "." + strings.Repeat("A", len(sig))} {
		if m.VerifyTOTPTrust(v) {
			t.Errorf("伪造的凭据不应有效: %q", v)
		}
	}
	// 密码错误照常累计到锁定
	for range maxFailures {
		_, _ = m.LoginWith("2.2.2.2", "admin", "wrong", LoginOptions{Trust: res.Trust})
	}
	if _, err := m.LoginWith("2.2.2.2", "admin", pass, LoginOptions{Trust: res.Trust}); !errors.Is(err, ErrLocked) {
		t.Fatalf("应已锁定: %v", err)
	}
	// 另一个实例签发的凭据无效
	other, opass, osecret, onow := trustManager(t)
	if m.VerifyTOTPTrust(trustLogin(t, other, opass, osecret, onow).Trust) {
		t.Fatal("其他实例的凭据不应有效")
	}
}

func TestTOTPTrustRevocation(t *testing.T) {
	cases := map[string]func(m *Manager, pass, secret string, now *time.Time) error{
		"退出所有设备": func(m *Manager, _, _ string, _ *time.Time) error { return m.RevokeAll() },
		"修改密码": func(m *Manager, pass, _ string, _ *time.Time) error {
			return m.ChangeCredentials(pass, "admin", "Another-pass-2026")
		},
		"更换两步验证密钥": func(m *Manager, pass, _ string, _ *time.Time) error { return m.SetTOTP(pass, "", NewTOTPSecret()) },
		"关闭后用原密钥重新启用": func(m *Manager, pass, secret string, now *time.Time) error {
			*now = now.Add(totpPeriod * time.Second)
			code, _ := totpCode(secret, now.Unix()/totpPeriod)
			if err := m.SetTOTP(pass, code, ""); err != nil {
				return err
			}
			return m.SetTOTP(pass, "", secret)
		},
		"命令行重置": func(m *Manager, _, _ string, _ *time.Time) error {
			return m.ApplyReset(ResetRequest{DisableTOTP: true})
		},
		"天数设为 0": func(m *Manager, _, _ string, _ *time.Time) error { return m.SetTOTPTrustDays(0) },
		"缩短天数": func(m *Manager, _, _ string, now *time.Time) error {
			*now = now.AddDate(0, 0, 2)
			return m.SetTOTPTrustDays(1)
		},
	}
	for name, act := range cases {
		t.Run(name, func(t *testing.T) {
			m, pass, secret, now := trustManager(t)
			res := trustLogin(t, m, pass, secret, now)
			if !m.VerifyTOTPTrust(res.Trust) {
				t.Fatal("操作前凭据应有效")
			}
			if err := act(m, pass, secret, now); err != nil {
				t.Fatal(err)
			}
			if m.VerifyTOTPTrust(res.Trust) {
				t.Fatal("操作后凭据应失效")
			}
		})
	}
}

func TestSetTOTPTrustDays(t *testing.T) {
	var saved Account
	m := NewManager(Account{}, func(a Account) error { saved = a; return nil })
	pass, err := m.EnsureInitialized()
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []int{-1, 366} {
		if err := m.SetTOTPTrustDays(d); err == nil {
			t.Errorf("%d 天应被拒", d)
		}
	}
	if err := m.SetTOTPTrustDays(0); err != nil {
		t.Fatal(err)
	}
	// 0 要与未设置区分开，重新载入后仍为 0
	if NewManager(saved, nil).TOTPTrustDays() != 0 {
		t.Fatal("0 天应持久化")
	}
	secret := NewTOTPSecret()
	if err := m.SetTOTP(pass, "", secret); err != nil {
		t.Fatal(err)
	}
	code, _ := totpCode(secret, time.Now().Unix()/totpPeriod)
	res, err := m.LoginWith("1.1.1.1", "admin", pass, LoginOptions{Code: code, TrustDevice: true})
	if err != nil || res.Trust != "" {
		t.Fatalf("0 天时不应签发凭据: %+v %v", res, err)
	}
}

// 凭据到期后调大天数不会让它重新有效；调大天数也不延长已签发的凭据。
func TestTOTPTrustExpiryFixedAtIssue(t *testing.T) {
	m, pass, secret, now := trustManager(t)
	res := trustLogin(t, m, pass, secret, now)
	if err := m.SetTOTPTrustDays(30); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(6 * 24 * time.Hour)
	if !m.VerifyTOTPTrust(res.Trust) {
		t.Fatal("到期前应有效")
	}
	*now = now.Add(4 * 24 * time.Hour)
	if m.VerifyTOTPTrust(res.Trust) {
		t.Fatal("第 10 天应已过期")
	}
}
