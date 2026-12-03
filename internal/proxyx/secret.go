package proxyx

import (
	"errors"
	"net/url"

	"github.com/wangwanjie/gately/internal/crud"
)

// 代理地址可带 用户名:密码@：接口输出时密码显示为掩码（只读账号与只读令牌看不到明文），
// 提交仍为掩码的地址沿用已保存的密码。

// ErrPassLost 为掩码密码找不到原值时的提示（完整字面量，便于翻译）
var ErrPassLost = errors.New("代理地址中的密码已隐藏且找不到原密码，请重新填写完整的代理地址")

// parts 拆出代理地址中的协议、用户名、密码与主机；没有密码或地址无法解析时 ok 为 false
func parts(raw string) (scheme, user, pass, host string, ok bool) {
	u, err := url.Parse(raw)
	if err != nil || u.User == nil || u.Host == "" {
		return "", "", "", "", false
	}
	pass, has := u.User.Password()
	if !has {
		return "", "", "", "", false
	}
	return u.Scheme, u.User.Username(), pass, u.Host, true
}

// join 按协议、账号与主机重新拼出代理地址（用户名与密码按 URL 规则转义）
func join(scheme, user, pass, host string) string {
	u := url.URL{Scheme: scheme, User: url.UserPassword(user, pass), Host: host}
	return u.String()
}

// Mask 返回密码被掩码的代理地址；没有密码的地址原样返回。
func Mask(raw string) string {
	scheme, user, _, host, ok := parts(raw)
	if !ok {
		return raw
	}
	// 掩码里的 * 经 net/url 会被转义成 %2A，这里自行拼接让界面看到原样的掩码
	return scheme + "://" + url.User(user).String() + ":" + crud.SecretMask + "@" + host
}

// Password 返回代理地址中的明文密码，没有密码时为空。
func Password(raw string) string {
	_, _, pass, _, ok := parts(raw)
	if !ok || pass == crud.SecretMask {
		return ""
	}
	return pass
}

// Keep 把 updated 中仍为掩码密码的代理地址恢复为 old 中同一账号的密码（改了主机或协议也沿用）。
// updated 没有掩码时原样返回；old 中没有同名账号的明文密码时返回 ErrPassLost。
func Keep(old, updated string) (string, error) {
	scheme, user, pass, host, ok := parts(updated)
	if !ok || pass != crud.SecretMask {
		return updated, nil
	}
	if _, ou, op, _, ook := parts(old); ook && ou == user && op != crud.SecretMask {
		return join(scheme, user, op, host), nil
	}
	return "", ErrPassLost
}

// Prepare 校验并规范化保存前的代理设置：direct 与留空等价，统一存为空；
// 密码仍为掩码（调用方没能恢复原密码）时返回 ErrPassLost。
func Prepare(setting string) (string, error) {
	s := Normalize(setting)
	if _, _, pass, _, ok := parts(s); ok && pass == crud.SecretMask {
		return "", ErrPassLost
	}
	if s == Direct {
		s = ""
	}
	if err := Validate(s); err != nil {
		return "", err
	}
	return s, nil
}
