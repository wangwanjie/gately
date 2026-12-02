// Package servername 保存 Gately 对外展示的服务器名称。
//
// 管理员可以在概览页自定义名称，设置后通知、邮件、Webhook 等所有需要区分服务器的地方统一使用它；
// 未设置时回退到系统主机名。名称保存在全局设置中，由 app 在设置变化时调用 Set 更新。
package servername

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"unicode"
	"unicode/utf8"
)

// MaxLen 为自定义名称的最大字符数
const MaxLen = 64

// custom 保存自定义名称，空串表示未设置
var custom atomic.Value

// hostname 返回系统主机名；测试可替换。
var hostname = os.Hostname

// Normalize 去掉首尾空白并校验自定义名称。名称会写进邮件标题等头部，拒绝换行等控制字符，防止头部注入。
func Normalize(name string) (string, error) {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > MaxLen {
		return "", fmt.Errorf("服务器名称不能超过 %d 个字符", MaxLen)
	}
	if strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return "", errors.New("服务器名称不能包含控制字符")
	}
	return name, nil
}

// Set 设置自定义名称，空串恢复为系统主机名。
func Set(name string) {
	custom.Store(strings.TrimSpace(name))
}

// Custom 返回自定义名称，未设置时为空串。
func Custom() string {
	v, _ := custom.Load().(string)
	return v
}

// Hostname 返回系统主机名，取不到时为空串。
func Hostname() string {
	h, err := hostname()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(h)
}

// Get 返回生效的服务器名称：设置了自定义名称时用它，否则用系统主机名，都取不到时为空串。
func Get() string {
	if c := Custom(); c != "" {
		return c
	}
	return Hostname()
}
