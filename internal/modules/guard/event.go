package guard

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/i18n"
)

// maxEventFilterLines 与 maxEventFilterLineLen 限制内部事件过滤/排除规则的容量，防止大配置拖慢事件分发
const (
	maxEventFilterLines   = 50
	maxEventFilterLineLen = 200
)

// eventSources 是可作为规则来源的内部事件（事件中必须带有来源 IP）及其可用于「字段=关键词」的字段，
// 与各模块发布事件时填写的 Fields 保持一致。来源 IP 不列入：按子串比较会让 1.2.3.4 命中 1.2.3.40，应使用白名单。
var eventSources = map[string][]string{
	events.AuthFailed:     {},
	events.WAFBlocked:     {"host", "path", "reason"},
	events.KnockFailed:    {"identity", "reason", "via"},
	events.FileAuthFailed: {"service", "user"},
}

// eventFieldsOf 返回事件类型可用的字段；target 为空（只测试样例、未指定事件类型）时返回全部字段。
func eventFieldsOf(target string) []string {
	if target != "" {
		return eventSources[target]
	}
	var out []string
	for _, fields := range eventSources {
		out = append(out, fields...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// eventRule 是一行过滤或排除条件，text 已转为小写；field 为空时为纯关键词。
type eventRule struct {
	field string
	text  string
}

// eventMatcher 是编译后的内部事件条件。
type eventMatcher struct {
	filters []eventRule
	ignores []eventRule
}

// isEventFieldKey 判断等号左边是否像字段名，例如「/search?q=」不是，整行按关键词处理。
func isEventFieldKey(k string) bool {
	if k == "" {
		return false
	}
	for _, c := range k {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}

// hasHostPlaceholder 判断一行是否为带来源地址的日志正则。
func hasHostPlaceholder(l string) bool {
	return strings.Contains(l, "<HOST>") || strings.Contains(l, "(?P<host>") || strings.Contains(l, "(?<host>")
}

// compileEventRules 编译条件，每行一条：关键词，或「字段=关键词」。
// 写错的字段名永远不会命中，规则看似启用却从不封禁，因此直接报错并列出可用字段。
func compileEventRules(text, target string) ([]eventRule, error) {
	fields := eventFieldsOf(target)
	var out []eventRule
	for _, l := range splitLines(text) {
		if hasHostPlaceholder(l) {
			return nil, fmt.Errorf("条件 %q 无效：事件自带来源 IP，请填写关键词或「字段=关键词」，不使用 <HOST> 正则", l)
		}
		k, v, ok := strings.Cut(l, "=")
		k = strings.ToLower(strings.TrimSpace(k))
		if !ok || !isEventFieldKey(k) {
			out = append(out, eventRule{text: strings.ToLower(l)})
			continue
		}
		if !slices.Contains(fields, k) {
			if len(fields) == 0 {
				return nil, fmt.Errorf("条件 %q 无效：该事件没有可用字段，请直接填写关键词", l)
			}
			return nil, fmt.Errorf("条件 %q 无效：该事件的可用字段为 %s", l, strings.Join(fields, ", "))
		}
		if v = strings.TrimSpace(v); v == "" {
			return nil, fmt.Errorf("条件 %q 缺少关键词", l)
		}
		out = append(out, eventRule{field: k, text: strings.ToLower(v)})
	}
	return out, nil
}

// newEventMatcher 编译内部事件规则的过滤与排除条件。
func newEventMatcher(j Jail) (*eventMatcher, error) {
	filters, err := compileEventRules(j.Filter, j.Target)
	if err != nil {
		return nil, err
	}
	ignores, err := compileEventRules(j.Ignore, j.Target)
	if err != nil {
		return nil, err
	}
	return &eventMatcher{filters: filters, ignores: ignores}, nil
}

// match 判断事件是否计数：过滤条件为空表示全部匹配，命中任一排除条件则不计数。
// 纯关键词匹配 reason 与 path，都没有时匹配 Message，避免访客可控的路径混入域名等其他字段的判断。
func (m *eventMatcher) match(e events.Event) bool {
	if len(m.filters) == 0 && len(m.ignores) == 0 {
		return true
	}
	var texts []string
	hit := func(rules []eventRule) bool {
		for _, r := range rules {
			if r.field != "" {
				if strings.Contains(strings.ToLower(e.Fields[r.field]), r.text) {
					return true
				}
				continue
			}
			if texts == nil {
				texts = eventTexts(e)
			}
			for _, t := range texts {
				if strings.Contains(t, r.text) {
					return true
				}
			}
		}
		return false
	}
	return (len(m.filters) == 0 || hit(m.filters)) && !hit(m.ignores)
}

// eventTexts 返回纯关键词要比较的文本（小写）。原因与消息在内部为中文，日志按服务端语言显示，
// 用户照着日志填写关键词，因此译文也参与比较。
func eventTexts(e events.Event) []string {
	// WAF 拦截只有路径、请求快筛拦截两者都有：都参与比较，按路径写的过滤与排除条件对两种拦截同样有效
	text, path := e.Fields["reason"], e.Fields["path"]
	var out []string
	if path != "" {
		out = append(out, strings.ToLower(path))
		if text == "" {
			return out
		}
	}
	if text == "" {
		text = e.Message
	}
	out = append(out, strings.ToLower(text))
	if tr := i18n.TrLines(i18n.ServerLang(), text); tr != text {
		out = append(out, strings.ToLower(tr))
	}
	return out
}

// validateEvent 校验内部事件规则：Target 为受支持的事件类型，Filter 与 Ignore 为可选的关键词或「字段=关键词」条件。
func (j *Jail) validateEvent() error {
	if _, ok := eventSources[j.Target]; !ok {
		return fmt.Errorf("不支持的事件类型 %q", j.Target)
	}
	if err := checkEventRuleSize(j.Filter, j.Ignore); err != nil {
		return err
	}
	if _, err := newEventMatcher(*j); err != nil {
		return err
	}
	j.Filter = strings.Join(splitLines(j.Filter), "\n")
	j.Ignore = strings.Join(splitLines(j.Ignore), "\n")
	j.AnyStatus, j.UnknownHost = false, false
	return j.validateCount()
}

// checkEventRuleSize 检查过滤与排除条件的行数和每行长度。
func checkEventRuleSize(filter, ignore string) error {
	if err := checkEventRuleLines(filter, fmt.Errorf("过滤规则最多 %d 行", maxEventFilterLines), fmt.Errorf("过滤规则每行最多 %d 个字符", maxEventFilterLineLen)); err != nil {
		return err
	}
	return checkEventRuleLines(ignore, fmt.Errorf("排除规则最多 %d 行", maxEventFilterLines), fmt.Errorf("排除规则每行最多 %d 个字符", maxEventFilterLineLen))
}

func checkEventRuleLines(text string, tooMany, tooLong error) error {
	lines := splitLines(text)
	if len(lines) > maxEventFilterLines {
		return tooMany
	}
	for _, l := range lines {
		if utf8.RuneCountInString(l) > maxEventFilterLineLen {
			return tooLong
		}
	}
	return nil
}

// eventRulesVersion 是事件规则条件的写法版本：1 起为关键词或「字段=关键词」，更早的版本保存的是从未生效的日志正则。
const eventRulesVersion = 1

// dropLegacyEventFilter 清掉旧版本保存在事件规则里的日志正则，返回是否有改动。
// 旧版本计数时既不使用过滤规则也不使用排除规则；按关键词解释后，过滤规则永远不会命中，排除规则可能报错或命中全部事件，
// 规则会在升级后悄悄停止封禁。旧版本的过滤规则只能留空或带 <HOST>，填了其他内容的是新写法，保持不变。
func (j *Jail) dropLegacyEventFilter() bool {
	if j.Source != SourceEvent || (j.Filter == "" && j.Ignore == "") {
		return false
	}
	if lines := splitLines(j.Filter); len(lines) > 0 && !slices.ContainsFunc(lines, hasHostPlaceholder) {
		return false
	}
	j.Filter, j.Ignore = "", ""
	return true
}

// parseTestEvent 把一行样例解析为事件：「字段=值」（可用空格分隔多个）、以 / 开头的路径，或原因文本。
func parseTestEvent(l string) events.Event {
	fields := map[string]string{}
	for _, p := range strings.Fields(l) {
		k, v, ok := strings.Cut(p, "=")
		if !ok || !isEventFieldKey(k) {
			fields = nil
			break
		}
		fields[strings.ToLower(k)] = v
	}
	if fields != nil {
		return events.Event{Message: l, Fields: fields}
	}
	if k, v, ok := strings.Cut(l, "="); ok && isEventFieldKey(k) {
		return events.Event{Message: l, Fields: map[string]string{strings.ToLower(k): v}}
	}
	if strings.HasPrefix(l, "/") {
		return events.Event{Message: l, Fields: map[string]string{"path": l}}
	}
	return events.Event{Message: l, Fields: map[string]string{"reason": l}}
}
