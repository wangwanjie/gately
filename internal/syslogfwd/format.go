package syslogfwd

import (
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wangwanjie/gately/internal/logbuf"
)

const (
	appName = "gately"
	// sdID 为 RFC 5424 结构化数据的标识。自定义标识要求带企业编号，这里用 RFC 5612 保留给示例的 32473
	sdID = "gately@32473"
	// maxLine 为一条 syslog 消息的最大字节数：rsyslog 默认上限为 8 KB，超出部分截断
	maxLine = 8000
	// maxHostname 为 RFC 5424 允许的主机名长度
	maxHostname = 255
	// maxFields 限制结构化数据占用的字节数，给正文留出空间；放不下的字段略去
	maxFields = 4000
)

// facilities 为可选的设施名称与编号
var facilities = map[string]int{
	"user": 1, "daemon": 3,
	"local0": 16, "local1": 17, "local2": 18, "local3": 19,
	"local4": 20, "local5": 21, "local6": 22, "local7": 23,
}

// severity 把日志级别换算为 syslog 严重程度，未知级别按 info。
func severity(level string) int {
	switch level {
	case logbuf.LevelError:
		return 3
	case logbuf.LevelWarn:
		return 4
	case logbuf.LevelDebug:
		return 7
	}
	return 6
}

// Record 是待转发的一条日志，Source 与 Message 已按服务端语言翻译。
type Record struct {
	Time    time.Time
	Level   string
	Module  string
	Source  string
	Message string
	Fields  logbuf.Fields
}

// formatLine 按配置的格式拼出一条 syslog 消息（不含结尾换行）。
// 正文为「[模块] [来源] 内容」：两种格式都带上模块，服务器只保存正文时也能看出日志来自哪里。
func formatLine(cfg *Config, host string, pid int, r *Record) []byte {
	b := make([]byte, 0, 128+len(r.Message))
	b = append(b, '<')
	b = strconv.AppendInt(b, int64(facilities[cfg.Facility]*8+severity(r.Level)), 10)
	b = append(b, '>')
	if cfg.Format == FormatRFC3164 {
		b = r.Time.AppendFormat(b, "Jan _2 15:04:05 ")
		b = append(b, host...)
		b = append(b, ' ')
		b = append(b, appName...)
		b = append(b, '[')
		b = strconv.AppendInt(b, int64(pid), 10)
		b = append(b, "]: "...)
	} else {
		b = append(b, "1 "...)
		b = r.Time.AppendFormat(b, "2006-01-02T15:04:05.000000Z07:00")
		b = append(b, ' ')
		b = append(b, host...)
		b = append(b, ' ')
		b = append(b, appName...)
		b = append(b, ' ')
		b = strconv.AppendInt(b, int64(pid), 10)
		b = append(b, ' ')
		b = append(b, token(r.Module, 32)...)
		b = append(b, ' ')
		b = appendFields(b, r.Fields)
		b = append(b, ' ')
	}
	if r.Module != "" {
		b = append(b, '[')
		b = appendText(b, r.Module)
		b = append(b, "] "...)
	}
	if r.Source != "" {
		b = append(b, '[')
		b = appendText(b, r.Source)
		b = append(b, "] "...)
	}
	b = appendText(b, strings.TrimRight(r.Message, "\r\n"))
	return truncate(b, maxLine)
}

// appendFields 追加结构化数据，没有字段时为 "-"。
func appendFields(b []byte, fields logbuf.Fields) []byte {
	keys := make([]string, 0, len(fields))
	for k, v := range fields {
		if v != "" && k != "" && token(k, 32) == k {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		return append(b, '-')
	}
	// 顺序固定，便于服务器端按文本匹配。附加请求头排在最后：值由访客控制，
	// 总长超出 maxFields 时只略去它们，访客不能靠加长请求头挤掉状态码、站点等字段
	sort.Slice(keys, func(i, j int) bool {
		a, b := strings.HasPrefix(keys[i], logbuf.FieldReqPrefix), strings.HasPrefix(keys[j], logbuf.FieldReqPrefix)
		if a != b {
			return b
		}
		return keys[i] < keys[j]
	})
	b = append(b, '[')
	b = append(b, sdID...)
	start := len(b)
	for _, k := range keys {
		mark := len(b)
		b = append(b, ' ')
		b = append(b, k...)
		b = append(b, `="`...)
		for _, c := range strings.ToValidUTF8(fields[k], "?") {
			switch {
			case c == '"' || c == '\\' || c == ']':
				b = append(b, '\\', byte(c))
			case c < 0x20 || c == 0x7f:
				b = append(b, ' ')
			default:
				b = utf8.AppendRune(b, c)
			}
		}
		b = append(b, '"')
		if len(b)-start > maxFields {
			b = b[:mark]
		}
	}
	return append(b, ']')
}

// appendText 追加正文，控制字符换成空格：TCP 以换行分隔消息，日志里的换行会让服务器拆成多条，
// 来自访客的内容也不能借此伪造出另一条日志。
func appendText(b []byte, s string) []byte {
	for _, c := range s {
		if c < 0x20 || c == 0x7f {
			c = ' '
		}
		b = utf8.AppendRune(b, c)
	}
	return b
}

// token 返回可以放进消息头的名称：只保留可见 ASCII，并去掉在结构化数据里有特殊含义的字符，为空时返回 "-"。
func token(s string, limit int) string {
	s = strings.Map(func(c rune) rune {
		if c <= 0x20 || c >= 0x7f || c == '=' || c == ']' || c == '"' {
			return -1
		}
		return c
	}, s)
	if len(s) > limit {
		s = s[:limit]
	}
	if s == "" {
		return "-"
	}
	return s
}

// truncate 把消息截到 n 字节以内，不切开 UTF-8 字符。
func truncate(b []byte, n int) []byte {
	if len(b) <= n {
		return b
	}
	for n > 0 && !utf8.RuneStart(b[n]) {
		n--
	}
	return b[:n]
}
