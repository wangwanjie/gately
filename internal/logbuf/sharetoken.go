package logbuf

import (
	"regexp"
	"strings"
)

// shareTokenPattern 匹配查询串中 Web 服务分享链接的令牌（参数名 _gs，可能经过百分号编码）。
var shareTokenPattern = regexp.MustCompile(`(?i)([?&](?:_|%5f)(?:g|%67)(?:s|%73)=)[^&\s"'<>]+`)

// MaskShareToken 把文本中分享链接的令牌替换为 ***。凭令牌即可通过站点认证，而日志对只读账号与只有读权限的令牌可见。
func MaskShareToken(s string) string {
	if strings.IndexByte(s, '?') < 0 {
		return s
	}
	return shareTokenPattern.ReplaceAllString(s, "${1}***")
}
