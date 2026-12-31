package webservice

import (
	"fmt"
	"net/http"
	"net/textproto"
	"strings"
	"sync/atomic"

	"golang.org/x/net/http/httpguts"

	"github.com/wangwanjie/gately/internal/logbuf"
)

const (
	// logHeaderFieldPrefix 为访问日志附加请求头在结构化字段表中的键前缀，避免与内置字段重名
	logHeaderFieldPrefix = "req."
	// maxLogRequestHeaders 限制可配置的访问日志附加请求头数量
	maxLogRequestHeaders = 16
	// maxLogHeaderFieldKey 为 syslog RFC 5424 SD-PARAM-NAME 允许的最大长度（32 字节）
	maxLogHeaderFieldKey = 32
	// maxLogCustomHeaderLen 限制单个附加请求头记录的字符数，防止超长头膨胀日志
	maxLogCustomHeaderLen = 256
)

// sensitiveLogHeaders 为禁止写入访问日志的敏感或系统特殊请求头（按小写匹配）。
// 其中 sec-websocket-protocol 常被浏览器应用用来在 WebSocket 握手时携带会话令牌。
var sensitiveLogHeaders = map[string]bool{
	"authorization":          true,
	"proxy-authorization":    true,
	"cookie":                 true,
	"set-cookie":             true,
	"x-api-key":              true,
	"api-key":                true,
	"x-auth-token":           true,
	"sec-websocket-key":      true,
	"sec-websocket-protocol": true,
	"transfer-encoding":      true,
	"trailer":                true,
}

type compiledLogHeader struct {
	header   string
	fieldKey string
}

// logHeaderHolder 保存预编译后的访问日志附加请求头列表，全局设置保存时原子替换，热路径无锁读取。
type logHeaderHolder struct {
	list atomic.Pointer[[]compiledLogHeader]
}

// normalizeLogRequestHeaders 校验并规范化访问日志附加请求头列表。
// 保留用户填写的大小写便于界面显示，按规范头名去重并拒绝敏感凭据头与超长名称。
func normalizeLogRequestHeaders(headers []string) ([]string, error) {
	if len(headers) == 0 {
		return nil, nil
	}
	var names []string
	seen := make(map[string]bool, len(headers))
	for _, raw := range headers {
		h := strings.TrimSpace(raw)
		if h == "" {
			continue
		}
		if !httpguts.ValidHeaderFieldName(h) {
			return nil, fmt.Errorf("无效的请求头名称 %q", h)
		}
		canon := textproto.CanonicalMIMEHeaderKey(h)
		lower := strings.ToLower(h)
		if sensitiveLogHeaders[lower] {
			return nil, fmt.Errorf("请求头 %s 可能包含凭据或由服务器处理，不能记录到访问日志", canon)
		}
		fieldKey := logHeaderFieldPrefix + lower
		if len(fieldKey) > maxLogHeaderFieldKey {
			return nil, fmt.Errorf("请求头名称 %q 过长（最多 %d 个字符）", h, maxLogHeaderFieldKey-len(logHeaderFieldPrefix))
		}
		if seen[canon] {
			continue
		}
		if len(names) >= maxLogRequestHeaders {
			return nil, fmt.Errorf("访问日志附加请求头最多 %d 个", maxLogRequestHeaders)
		}
		seen[canon] = true
		names = append(names, h)
	}
	return names, nil
}

func compileLogRequestHeaders(headers []string) []compiledLogHeader {
	names, err := normalizeLogRequestHeaders(headers)
	if err != nil || len(names) == 0 {
		return nil
	}
	out := make([]compiledLogHeader, len(names))
	for i, h := range names {
		out[i] = compiledLogHeader{
			header:   textproto.CanonicalMIMEHeaderKey(h),
			fieldKey: logHeaderFieldPrefix + strings.ToLower(h),
		}
	}
	return out
}

func (l *logHeaderHolder) set(headers []string) {
	compiled := compileLogRequestHeaders(headers)
	if len(compiled) == 0 {
		l.list.Store(nil)
		return
	}
	l.list.Store(&compiled)
}

// appendTo 将请求中非空的已配置请求头追加到 fields；未配置时一次原子加载即返回。
func (l *logHeaderHolder) appendTo(r *http.Request, fields logbuf.Fields) {
	p := l.list.Load()
	if p == nil || r == nil {
		return
	}
	for _, item := range *p {
		var raw string
		if item.header == "Host" {
			raw = r.Host
		} else {
			vals := r.Header[item.header]
			if len(vals) == 1 {
				raw = vals[0]
			} else if len(vals) > 1 {
				raw = strings.Join(vals, ", ")
			}
		}
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		fields[item.fieldKey] = safeLogHeaderValue(raw)
	}
}

// safeLogHeaderValue 截断附加请求头的值并清洗换行与控制字符，防止伪造日志或破坏行格式。
func safeLogHeaderValue(s string) string {
	s = clip(s, maxLogCustomHeaderLen)
	hasCtrl := false
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			hasCtrl = true
			break
		}
	}
	if !hasCtrl {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			b.WriteByte(' ')
		} else {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}
