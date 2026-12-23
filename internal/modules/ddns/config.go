package ddns

import (
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/dnscreds"
	"github.com/wangwanjie/gately/internal/dnsprovider"
	"github.com/wangwanjie/gately/internal/ipsource"
	"github.com/wangwanjie/gately/internal/stunaddr"
	"github.com/wangwanjie/gately/internal/webhook"
)

// 记录值中可用的变量
const (
	VarIPv4 = "{ipv4Addr}"
	VarIPv6 = "{ipv6Addr}"
)

// 支持的记录类型
var validTypes = map[string]bool{"A": true, "AAAA": true, "CNAME": true, "TXT": true}

// 主机记录只允许字母数字、短横线、下划线、点、通配符和 @
var reSub = regexp.MustCompile(`^(@|\*|[A-Za-z0-9_*]([A-Za-z0-9_.*-]*[A-Za-z0-9_])?)$`)

// 域名格式的宽松校验
var reZone = regexp.MustCompile(`^([A-Za-z0-9-]+\.)+[A-Za-z0-9-]+$`)

// Record 是任务中的一条解析记录。
type Record struct {
	Key    string `json:"key"`
	Enable bool   `json:"enable"`
	// Zone 为主域名（在服务商处托管的域名），例如 example.com
	Zone string `json:"zone"`
	// Sub 为主机记录，根域名填 @
	Sub  string `json:"sub"`
	Type string `json:"type"`
	// Value 支持变量 {ipv4Addr} {ipv6Addr}，以及 {STUN_规则名_PORT} {STUN_规则名_IP} {STUN_规则名_ADDR}
	Value string `json:"value"`
	TTL   int    `json:"ttl"`
	Line  string `json:"line"`
	// Remark 为记录备注，同步时写到支持备注的服务商处；留空时使用任务备注
	Remark string `json:"remark"`
	// Group 为任务内记录列表中的分组名称，只影响管理界面的展示，留空为未分组
	Group string `json:"group"`
	// Proxied 为这条记录的代理状态（Cloudflare 的橙色/灰色云朵），仅支持逐条设置代理的服务商使用；
	// 留空（null）表示跟随任务凭据中的“代理状态”设置
	Proxied *bool `json:"proxied,omitempty"`
}

// Task 是一个 DDNS 任务：一组记录共用 IP 来源与服务商凭据。
type Task struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Enable bool   `json:"enable"`
	// Group 为列表中的分组名称，只影响管理界面的展示，留空为未分组
	Group       string                  `json:"group"`
	IPv4        ipsource.Source         `json:"ipv4"`
	IPv6        ipsource.Source         `json:"ipv6"`
	Provider    string                  `json:"provider"`
	Credentials dnsprovider.Credentials `json:"credentials"`
	// CredentialKey 引用已保存的 DNS 服务商凭据（见 dnscreds），非空时服务商取自凭据、Credentials 留空，
	// 每次同步时按 key 解析，修改凭据后随即生效
	CredentialKey string   `json:"credentialKey,omitempty"`
	Records       []Record `json:"records"`
	// Interval 为检查周期（秒）
	Interval int `json:"interval"`
	// ForceInterval 为强制向服务商同步的周期（秒），0 表示只在 IP 变化时同步
	ForceInterval int            `json:"forceInterval"`
	HTTPTimeout   int            `json:"httpTimeout"`
	Webhook       webhook.Config `json:"webhook"`
	Remark        string         `json:"remark"`
	// loadErr 记录从配置文件加载时的校验错误（不落盘）。非空的任务不会启动，
	// 避免手工编辑的配置缺字段时以零值运行（如超时为 0 时每次取 IP 立即超时）；
	// 通过界面或 API 保存任务时重新校验并清空。
	loadErr string
}

// Settings 是模块级配置。
type Settings struct {
	Enable bool `json:"enable"`
	// DeleteRemote 为删除记录或任务时“同时从服务商删除解析”勾选框的默认值
	DeleteRemote bool `json:"deleteRemote"`
}

type fileConfig struct {
	Settings Settings `json:"settings"`
	Tasks    []Task   `json:"tasks"`
}

const (
	minInterval     = 30
	defaultInterval = 300
	defaultForce    = 3600
	defaultTimeout  = 20
	// maxRemarkLen 为写到服务商的备注最大字符数，与 Cloudflare 免费套餐记录备注的上限一致
	maxRemarkLen = 100
	// DefaultRemark 为记录备注与任务备注都留空时写到服务商处的备注
	DefaultRemark = "GatelyDDNS"
)

// normalizeLoaded 对从配置文件加载的任务逐个执行 Validate，补全默认值并规范化字段，
// 返回校验失败的任务说明。保存过的配置已经过校验，重复执行不改变合法值；
// 手工编辑或外部工具生成的配置可能缺字段（例如没有 httpTimeout），在这里补上。
// 校验失败的任务保持原样并记下 loadErr，不让一个坏任务拖累整个模块。
func normalizeLoaded(tasks []Task) []string {
	var bad []string
	for i := range tasks {
		cand := tasks[i]
		// Validate 会就地改写记录，先复制一份，失败时原任务不被改成半成品
		cand.Records = append([]Record(nil), tasks[i].Records...)
		if err := cand.Validate(); err != nil {
			tasks[i].loadErr = err.Error()
			name := tasks[i].Name
			if name == "" {
				name = tasks[i].Key
			}
			bad = append(bad, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		tasks[i] = cand
	}
	return bad
}

// proxiableType 判断记录类型能否开启代理：只有地址记录与 CNAME 可以。
func proxiableType(typ string) bool {
	return typ == "A" || typ == "AAAA" || typ == "CNAME"
}

// resolved 返回服务商与凭据已按 CredentialKey 解析的任务副本，供同步与删除解析使用；
// 没有引用凭据时原样返回。返回的副本带有凭据明文，不要用于输出。
func (t Task) resolved() (Task, error) {
	if t.CredentialKey == "" {
		return t, nil
	}
	provider, cred, err := dnscreds.Default.Resolve(t.CredentialKey)
	if err != nil {
		return t, err
	}
	t.Provider, t.Credentials = provider, cred
	return t, nil
}

// credentialUsers 返回各任务对已保存凭据的引用（凭据 key → 任务），登记到 dnscreds 供删除与更换服务商时检查。
func credentialUsers(tasks []Task) map[string][]dnscreds.User {
	out := map[string][]dnscreds.User{}
	for _, t := range tasks {
		if t.CredentialKey != "" {
			out[t.CredentialKey] = append(out[t.CredentialKey], dnscreds.User{Module: ID, Key: t.Key, Name: t.Name})
		}
	}
	return out
}

// proxiedOf 返回记录生效的代理状态设置，用于判断修改任务后是否需要重新同步：
// 记录自身指定的优先（"true"/"false"），否则为凭据中的“代理状态”（Cloudflare 的 proxied，留空为不管理）。
func (t *Task) proxiedOf(r Record) string {
	if r.Proxied != nil {
		return strconv.FormatBool(*r.Proxied)
	}
	return strings.ToLower(strings.TrimSpace(t.Credentials.Extra["proxied"]))
}

// remarkOf 返回同步到服务商的备注：记录备注优先，留空时用任务备注，再留空用默认备注 DefaultRemark
// （含从 Lucky 迁移来的记录，原先服务商处的 LuckyDDNS 会被改为默认备注）；
// 过长时截断，避免因备注超出服务商限制导致解析更新失败。
func (t *Task) remarkOf(r Record) string {
	s := strings.TrimSpace(r.Remark)
	if s == "" {
		s = strings.TrimSpace(t.Remark)
	}
	if s == "" {
		s = DefaultRemark
	}
	if utf8.RuneCountInString(s) > maxRemarkLen {
		s = string([]rune(s)[:maxRemarkLen])
	}
	return s
}

// needs 返回任务是否需要获取 IPv4 / IPv6。
func (t *Task) needs() (v4, v6 bool) {
	for _, r := range t.Records {
		if !r.Enable {
			continue
		}
		if strings.Contains(r.Value, VarIPv4) {
			v4 = true
		}
		if strings.Contains(r.Value, VarIPv6) {
			v6 = true
		}
	}
	return
}

// stunRefs 判断已启用的记录值、Webhook 是否引用了指定 STUN 规则（按规则名或 key）的变量。
func (t *Task) stunRefs(rules ...string) (inRecords, inWebhook bool) {
	refs := func(s string) bool {
		for _, rule := range rules {
			if rule != "" && stunaddr.References(s, rule) {
				return true
			}
		}
		return false
	}
	for _, r := range t.Records {
		if r.Enable && refs(r.Value) {
			inRecords = true
			break
		}
	}
	if t.Webhook.Enable {
		for _, s := range webhookTexts(t.Webhook) {
			if refs(s) {
				inWebhook = true
				break
			}
		}
	}
	return
}

// Validate 校验并补全默认值。
func (t *Task) Validate() error {
	t.loadErr = ""
	t.Name = strings.TrimSpace(t.Name)
	if err := crud.NormalizeGroup(&t.Group); err != nil {
		return err
	}
	t.CredentialKey = strings.TrimSpace(t.CredentialKey)
	if t.CredentialKey != "" {
		_, provider, ok := dnscreds.Default.Lookup(t.CredentialKey)
		if !ok {
			return dnscreds.ErrNotFound
		}
		// 引用凭据时不保存就地填写的凭据，服务商与凭据保持一致，列表、线路与代理设置据此判断
		t.Provider, t.Credentials = provider, dnsprovider.Credentials{}
	}
	meta, ok := dnsprovider.Lookup(t.Provider)
	if !ok {
		return fmt.Errorf("不支持的 DNS 服务商 %q", t.Provider)
	}
	if t.Interval == 0 {
		t.Interval = defaultInterval
	}
	if t.Interval < minInterval {
		return fmt.Errorf("检查周期不能小于 %d 秒", minInterval)
	}
	if t.ForceInterval < 0 || t.HTTPTimeout < 0 {
		return errors.New("周期与超时不能为负数")
	}
	if t.HTTPTimeout == 0 {
		t.HTTPTimeout = defaultTimeout
	}
	if len(t.Records) == 0 {
		return errors.New("至少添加一条记录")
	}
	seen := map[string]bool{}
	for i := range t.Records {
		r := &t.Records[i]
		if err := r.validate(); err != nil {
			return fmt.Errorf("第 %d 条记录: %w", i+1, err)
		}
		// 服务商不支持逐条设置代理，或记录类型不能开启代理（如 TXT）时清掉，避免配置里残留不生效的设置
		if r.Proxied != nil && (!meta.SupportsProxied || !proxiableType(r.Type)) {
			r.Proxied = nil
		}
		id := r.Type + " " + r.Sub + "." + r.Zone + " " + r.Line
		if seen[id] {
			return fmt.Errorf("记录 %s %s 重复", r.Type, r.Sub+"."+r.Zone)
		}
		seen[id] = true
	}
	// 记录 key 需唯一，用于跟踪同步状态；插在中间的新记录（例如复制的记录）不能抢走已有记录的 key
	crud.AssignKeys(len(t.Records), func(i int) *string { return &t.Records[i].Key }, "r")
	v4, v6 := t.needs()
	if v4 && !t.IPv4.Enable {
		return errors.New("有记录使用 {ipv4Addr}，请启用 IPv4 获取")
	}
	if v6 && !t.IPv6.Enable {
		return errors.New("有记录使用 {ipv6Addr}，请启用 IPv6 获取")
	}
	if err := t.IPv4.Validate(); err != nil {
		return fmt.Errorf("IPv4 获取: %w", err)
	}
	// DHCPv6 租约只提供 IPv6 地址
	if t.IPv4.Enable && t.IPv4.Type == ipsource.TypeDHCPLease {
		return errors.New("IPv4 获取: DHCPv6 租约只能用于获取 IPv6 地址")
	}
	if err := t.IPv6.Validate(); err != nil {
		return fmt.Errorf("IPv6 获取: %w", err)
	}
	return t.Webhook.Validate()
}

func (r *Record) validate() error {
	if err := crud.NormalizeGroup(&r.Group); err != nil {
		return err
	}
	r.Zone = strings.ToLower(strings.Trim(strings.TrimSpace(r.Zone), "."))
	// 域名不区分大小写，服务商处一般以小写保存；主机记录统一小写，避免按名称查询时因大小写不同查不到已有记录
	r.Sub = strings.ToLower(strings.TrimSpace(r.Sub))
	r.Type = strings.ToUpper(strings.TrimSpace(r.Type))
	r.Value = strings.TrimSpace(r.Value)
	if r.Sub == "" {
		r.Sub = "@"
	}
	if !reZone.MatchString(r.Zone) {
		return fmt.Errorf("主域名 %q 无效", r.Zone)
	}
	if !reSub.MatchString(r.Sub) {
		return fmt.Errorf("主机记录 %q 无效", r.Sub)
	}
	if !validTypes[r.Type] {
		return fmt.Errorf("不支持的记录类型 %q", r.Type)
	}
	if r.Value == "" {
		switch r.Type {
		case "A":
			r.Value = VarIPv4
		case "AAAA":
			r.Value = VarIPv6
		default:
			return errors.New("记录值不能为空")
		}
	}
	// 不含变量的 A/AAAA 记录值需要是合法地址
	if !strings.Contains(r.Value, "{") {
		if r.Type == "A" || r.Type == "AAAA" {
			a, err := netip.ParseAddr(r.Value)
			if err != nil || (r.Type == "A") != a.Is4() {
				return fmt.Errorf("记录值 %q 不是有效的 %s 地址", r.Value, r.Type)
			}
		}
	}
	if r.TTL < 0 {
		return errors.New("TTL 不能为负数")
	}
	return nil
}
