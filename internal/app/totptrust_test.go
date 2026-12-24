package app

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/httpx"
)

// testTOTP 按 RFC 6238 计算当前验证码（SHA1、6 位、30 秒）。
func testTOTP(t *testing.T, secret string) string {
	t.Helper()
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha1.New, key)
	_ = binary.Write(mac, binary.BigEndian, time.Now().Unix()/30)
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 15
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(sum[off:])&0x7fffffff)%1000000)
}

// 登录接口：勾选信任设备后写入 Cookie，退出登录后只凭密码即可登录；其他浏览器仍要验证码；设置接口可读写天数。
func TestLoginTrustDevice(t *testing.T) {
	a, srv, c := loginApp(t)
	secret := auth.NewTOTPSecret()
	if err := a.auth.SetTOTP("test-password", "", secret); err != nil {
		t.Fatal(err)
	}
	login := func(cl *http.Client, extra map[string]any) (int, map[string]any) {
		body := map[string]any{"username": "admin", "password": "test-password"}
		for k, v := range extra {
			body[k] = v
		}
		code, data := doJSON(t, cl, "POST", srv.URL+"/api/login", body)
		out := map[string]any{}
		_ = json.Unmarshal(data, &out)
		return code, out
	}
	code, out := login(c, nil)
	if code != http.StatusUnauthorized || out["totpRequired"] != true || out["totpTrustDays"] != float64(7) {
		t.Fatalf("应要求验证码并返回默认 7 天: %d %v", code, out)
	}
	if code, out = login(c, map[string]any{"code": testTOTP(t, secret), "trustDevice": true}); code != 200 {
		t.Fatalf("验证码登录失败 %d %v", code, out)
	}
	u, _ := url.Parse(srv.URL)
	trust := ""
	for _, ck := range c.Jar.Cookies(u) {
		if ck.Name == auth.TOTPTrustCookie {
			trust = ck.Value
		}
	}
	if trust == "" || !httpx.OwnAdminCookie(auth.TOTPTrustCookie, trust) || httpx.OwnAdminCookie(auth.TOTPTrustCookie, trust+"x") {
		t.Fatal("应写入本实例可识别的信任 Cookie")
	}
	if code, _ := doJSON(t, c, "POST", srv.URL+"/api/logout", nil); code != 200 {
		t.Fatal("登出失败")
	}
	if code, out = login(c, nil); code != 200 {
		t.Fatalf("受信任设备应免验证码 %d %v", code, out)
	}
	jar, _ := cookiejar.New(nil)
	if code, _ = login(&http.Client{Jar: jar}, nil); code != http.StatusUnauthorized {
		t.Fatalf("其他浏览器应要求验证码 %d", code)
	}

	// 设置接口
	_, data := doJSON(t, c, "GET", srv.URL+"/api/system/settings", nil)
	var s map[string]any
	if err := json.Unmarshal(data, &s); err != nil || s["totpTrustDays"] != float64(7) {
		t.Fatalf("设置应返回 7 天: %v %v", s["totpTrustDays"], err)
	}
	s["totpTrustDays"] = 366
	if code, _ := doJSON(t, c, "PUT", srv.URL+"/api/system/settings", s); code != http.StatusBadRequest {
		t.Fatalf("超出范围应被拒 %d", code)
	}
	s["totpTrustDays"] = 0
	if code, body := doJSON(t, c, "PUT", srv.URL+"/api/system/settings", s); code != 200 {
		t.Fatalf("保存失败 %d %s", code, body)
	}
	// 省略该字段的旧客户端不会改动它
	delete(s, "totpTrustDays")
	if code, body := doJSON(t, c, "PUT", srv.URL+"/api/system/settings", s); code != 200 || a.auth.TOTPTrustDays() != 0 {
		t.Fatalf("省略字段应保持 0 天 %d %s", code, body)
	}
	if code, out = login(c, nil); code != http.StatusUnauthorized || out["totpTrustDays"] != float64(0) {
		t.Fatalf("关闭后已信任的设备也应要求验证码 %d %v", code, out)
	}
}
