// Package notify 实现通知中心：订阅进程内事件，按规则经 Webhook、Telegram、Bark、企业微信、钉钉、飞书、邮件等渠道推送。
package notify

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/auth"
	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/events"
	"github.com/wangwanjie/gately/internal/hooktest"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/proxyx"
	"github.com/wangwanjie/gately/internal/servername"
	"github.com/wangwanjie/gately/internal/webhook"
)

// ID 是模块标识。
const ID = "notify"

// historySize 是内存中保留的投递记录条数。
const historySize = 200

// Channel 是一个通知渠道。各渠道只使用与其类型相关的字段：
//
//	webhook   Webhook
//	telegram  Secret=Bot Token，Target=Chat ID，URL 可选（自建 API 地址）
//	bark      Secret=设备 Key，URL 可选（自建服务地址），CipherMode/CipherKey 可选（推送加密：CBC/ECB/GCM，密钥 16/24/32 字节）
//	wecom     URL=机器人地址
//	dingtalk  URL=机器人地址，Secret=加签密钥（可选）
//	feishu    URL=机器人地址，Secret=签名校验密钥（可选）
//	feishuapp User=App ID，Secret=App Secret，Target=接收者（群 chat_id、用户 open_id/union_id/user_id 或邮箱，逗号分隔），URL 可选（Lark 国际版地址）
//	ntfy      URL 可选（默认 ntfy.sh），Target=主题，Secret=访问令牌（可选）
//	gotify    URL=服务地址，Secret=应用令牌
//	pushover  Secret=应用令牌，Target=用户 Key，URL 可选
//	discord / slack  URL=Webhook 地址
//	serverchan / pushplus  Secret=SendKey / token，URL 可选
//	wpush     Secret=API Key，Target=接收渠道（逗号分隔，可选，默认 wechat），URL 可选
//	smtp      Host/Port/Security/User/Secret=密码/From，Target=收件人（逗号分隔）
type Channel struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Group 为列表中的分组名称，只影响管理界面的展示，留空为未分组
	Group  string `json:"group"`
	Enable bool   `json:"enable"`
	Kind   string `json:"kind"`

	URL      string `json:"url"`
	Secret   string `json:"secret"`
	Target   string `json:"target"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Security string `json:"security"`
	User     string `json:"user"`
	From     string `json:"from"`
	// FromName 为邮件的发件人显示名称（如 Gately），留空只显示发件人邮箱
	FromName string `json:"fromName,omitempty"`
	// InsecureSkipVerify 为 SMTP 使用 TLS/STARTTLS 时不校验服务器证书，用于自签名或证书域名与服务器地址不符的自建邮件服务
	InsecureSkipVerify bool           `json:"insecureSkipVerify,omitempty"`
	Webhook            webhook.Config `json:"webhook"`
	// Proxy 为该渠道使用的代理，留空跟随通知设置中的全局代理；取值见 Settings.Proxy，另外 direct 表示该渠道直连
	Proxy  string `json:"proxy,omitempty"`
	Remark string `json:"remark"`
	// CipherMode 为 Bark 推送加密模式（CBC、ECB、GCM），留空不加密；CipherKey 为加密密钥，长度 16/24/32 字节
	// 决定 AES-128/192/256，须与 Bark 客户端「推送加密」里的设置一致。只对 Bark 渠道有效
	CipherMode string `json:"cipherMode,omitempty"`
	CipherKey  string `json:"cipherKey,omitempty"`
}

// Settings 是通知中心的全局设置。
type Settings struct {
	// Proxy 为各渠道默认使用的代理：留空时 HTTP 渠道遵循 HTTPS_PROXY 等环境变量、邮件直连；
	// update 为复用全局设置中的更新代理；也可以填写 http://、https://、socks5:// 开头的代理地址
	Proxy string `json:"proxy"`
	// Retries 为推送失败后的重试次数，0 为不重试，未设置时为 defaultRetries
	Retries *int `json:"retries,omitempty"`
	// BackfillHours 为重试用尽后等待补推的最长时间（小时）：期间渠道恢复即补发，0 为不补推，未设置时为 defaultBackfillHours
	BackfillHours *int `json:"backfillHours,omitempty"`
}

// Validate 校验并规范化全局设置。
func (s *Settings) Validate() error {
	if s.Retries != nil && (*s.Retries < 0 || *s.Retries > maxRetries) {
		return fmt.Errorf("重试次数应在 0~%d 之间", maxRetries)
	}
	if s.BackfillHours != nil && (*s.BackfillHours < 0 || *s.BackfillHours > maxBackfillHours) {
		return fmt.Errorf("补推保留时长应在 0~%d 小时之间", maxBackfillHours)
	}
	s.Proxy = proxyx.Normalize(s.Proxy)
	// 全局设置没有上一级可以跟随，direct 与留空含义相同，统一保存为留空
	if s.Proxy == proxyx.Direct {
		s.Proxy = ""
	}
	return proxyx.Validate(s.Proxy)
}

// effectiveProxy 返回渠道实际使用的代理设置：渠道未设置时跟随全局设置。
func effectiveProxy(ch Channel, s Settings) string {
	if ch.Proxy != "" {
		return ch.Proxy
	}
	return s.Proxy
}

// Rule 把一组事件路由到若干渠道。
type Rule struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Group 为列表中的分组名称，只影响管理界面的展示，留空为未分组
	Group  string `json:"group"`
	Enable bool   `json:"enable"`
	// Events 为事件类型，支持 path.Match 通配（如 ddns.*），"*" 匹配全部
	Events []string `json:"events"`
	// MinLevel 为最低级别 info / warn / error，留空为 info
	MinLevel string `json:"minLevel"`
	// Channels 为渠道 key 列表
	Channels []string `json:"channels"`
	// Silence 为同一来源同一类型事件的静默秒数，期间重复事件被丢弃，0 表示不去重
	Silence int `json:"silence"`
}

// Record 是一次投递记录。
type Record struct {
	Time    time.Time `json:"time"`
	Type    string    `json:"type"`
	Title   string    `json:"title"`
	Rule    string    `json:"rule"`
	Channel string    `json:"channel"`
	OK      bool      `json:"ok"`
	Error   string    `json:"error,omitempty"`
	// detail 为含对方响应正文的完整错误，见 visibleError
	detail string
	// Attempts 为本次投递共尝试的次数，大于 1 表示经过了重试
	Attempts int `json:"attempts,omitempty"`
	// Queued 表示重试用尽仍失败，已排队等待渠道恢复后补推
	Queued bool `json:"queued,omitempty"`
	// Backfill 表示这是一次补推（之前推送失败、渠道恢复后重新发送）
	Backfill bool `json:"backfill,omitempty"`
	// RID 为触发通知的那次执行或请求的关联 ID（来自事件字段 rid），可据此查看源头与投递的全部日志
	RID string `json:"rid,omitempty"`
}

// msgLog 返回某条通知在某个渠道上的日志写入器：带渠道的稳定 ID 与触发它的执行 ID（如计划任务、证书签发的 rid），
// 日志页按 rid 能把「任务失败 → 通知重试 → 排队 → 补推」串起来
func (m *Module) msgLog(channelKey string, ev events.Event) *logbuf.Logger {
	if m.log == nil {
		// 测试等未设置日志时写到一个丢弃用的缓冲
		return logbuf.New(1, nil).Logger("")
	}
	return m.log.With(logbuf.Fields{logbuf.FieldObj: channelKey, logbuf.FieldRID: ev.Fields["rid"]})
}

type fileConfig struct {
	Settings Settings  `json:"settings"`
	Channels []Channel `json:"channels"`
	Rules    []Rule    `json:"rules"`
}

// channelView 在输出时隐藏密钥，仅告知是否已设置。
type channelView struct {
	Channel
	Secret       string `json:"secret"`
	HasSecret    bool   `json:"hasSecret"`
	CipherKey    string `json:"cipherKey,omitempty"`
	HasCipherKey bool   `json:"hasCipherKey,omitempty"`
}

// fillDefaults 为留空（零值）的参数补默认值，不做校验、不会失败。保存时由 Validate 开头调用；
// 从配置文件加载时也调用，手工编辑或外部生成的邮件渠道缺这些字段时不会以零值发送
// （加密方式为空时按明文连接、密码认证被拒绝，端口为 0 时连接失败）。
func (c *Channel) fillDefaults() {
	if c.Kind != KindSMTP {
		return
	}
	if c.Security == "" {
		c.Security = SecurityStartTLS
	}
	if c.Port == 0 {
		c.Port = map[string]int{SecurityTLS: 465, SecurityStartTLS: 587, SecurityNone: 25}[c.Security]
	}
}

// Validate 校验并规范化渠道配置。
func (c *Channel) Validate() error {
	c.fillDefaults()
	if err := crud.NormalizeGroup(&c.Group); err != nil {
		return err
	}
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return errors.New("渠道名称不能为空")
	}
	c.URL = strings.TrimSpace(c.URL)
	c.Target = strings.TrimSpace(c.Target)
	c.Proxy = proxyx.Normalize(c.Proxy)
	if err := proxyx.Validate(c.Proxy); err != nil {
		return err
	}
	// 渠道的代理统一由 Proxy 决定，Webhook 自身的代理字段不再单独生效
	c.Webhook.Proxy = ""
	// 推送加密只属于 Bark，其他类型残留的值不保留
	if c.Kind != KindBark {
		c.CipherMode, c.CipherKey = "", ""
	}
	switch c.Kind {
	case KindWebhook:
		c.Webhook.Enable = true
		return c.Webhook.Validate()
	case KindTelegram:
		if c.Secret == "" || c.Target == "" {
			return errors.New("Telegram 需要填写 Bot Token 与 Chat ID")
		}
		return validateOptionalURL(c.URL)
	case KindBark:
		if c.Secret == "" {
			return errors.New("Bark 需要填写设备 Key")
		}
		c.CipherMode = strings.ToUpper(strings.TrimSpace(c.CipherMode))
		if err := validateBarkCipher(c.CipherMode, c.CipherKey); err != nil {
			return err
		}
		return validateOptionalURL(c.URL)
	case KindWeCom, KindDingTalk, KindFeishu, KindDiscord, KindSlack:
		return validateRequiredURL(c.URL)
	case KindFeishuApp:
		c.User, c.Secret = strings.TrimSpace(c.User), strings.TrimSpace(c.Secret)
		ids := splitFeishuReceivers(c.Target)
		if c.User == "" || c.Secret == "" || len(ids) == 0 {
			return errors.New("飞书自建应用需要填写 App ID、App Secret 与接收者")
		}
		if len(ids) > maxFeishuReceivers {
			return fmt.Errorf("飞书自建应用的接收者最多 %d 个", maxFeishuReceivers)
		}
		c.Target = strings.Join(ids, ",")
		return validateOptionalURL(c.URL)
	case KindNtfy:
		if c.Target == "" {
			return errors.New("ntfy 需要填写主题")
		}
		return validateOptionalURL(c.URL)
	case KindGotify:
		if c.Secret == "" {
			return errors.New("Gotify 需要填写应用令牌")
		}
		return validateRequiredURL(c.URL)
	case KindPushover:
		if c.Secret == "" || c.Target == "" {
			return errors.New("Pushover 需要填写应用令牌与用户 Key")
		}
		return validateOptionalURL(c.URL)
	case KindServerChan:
		if c.Secret == "" {
			return errors.New("Server酱 需要填写 SendKey")
		}
		return validateOptionalURL(c.URL)
	case KindPushPlus:
		if c.Secret == "" {
			return errors.New("PushPlus 需要填写 token")
		}
		return validateOptionalURL(c.URL)
	case KindWPush:
		if c.Secret == "" {
			return errors.New("WPush 需要填写 API Key")
		}
		c.Target = normalizeWPushChannels(c.Target)
		if c.Target != "" && !wpushChannelsRe.MatchString(c.Target) {
			return errors.New("WPush 接收渠道只能填写渠道代码，多个用逗号分隔，例如 wechat,app")
		}
		return validateOptionalURL(c.URL)
	case KindSMTP:
		c.Host = strings.TrimSpace(c.Host)
		if c.Host == "" || c.Target == "" {
			return errors.New("邮件需要填写服务器与收件人")
		}
		switch c.Security {
		case SecurityNone, SecurityStartTLS, SecurityTLS:
		default:
			return fmt.Errorf("不支持的加密方式 %q", c.Security)
		}
		if c.Port < 1 || c.Port > 65535 {
			return errors.New("SMTP 端口无效")
		}
		if c.From == "" && c.User == "" {
			return errors.New("发件人或用户名至少填写一项")
		}
		return nil
	}
	return fmt.Errorf("不支持的渠道类型 %q", c.Kind)
}

func validateRequiredURL(s string) error {
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("地址无效，需要 http(s):// 开头的完整地址")
	}
	return nil
}

// wpushChannelsRe 匹配 WPush 接收渠道：渠道代码（小写字母、数字、下划线）用逗号分隔。
var wpushChannelsRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}(,[a-z][a-z0-9_]{0,31}){0,15}$`)

// normalizeWPushChannels 去掉渠道代码两侧的空白与空项、转为小写，并兼容中文逗号。
func normalizeWPushChannels(s string) string {
	parts := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r == ',' || r == '，' })
	out := parts[:0]
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, ",")
}

func validateOptionalURL(s string) error {
	if s == "" {
		return nil
	}
	return validateRequiredURL(s)
}

// fillDefaults 为留空的最低级别补默认值（info），不做校验、不会失败。保存时由 Validate 开头调用，加载时也调用。
func (r *Rule) fillDefaults() {
	if r.MinLevel == "" {
		r.MinLevel = events.LevelInfo
	}
}

// Validate 校验并规范化规则。
func (r *Rule) Validate() error {
	r.fillDefaults()
	if err := crud.NormalizeGroup(&r.Group); err != nil {
		return err
	}
	r.Name = strings.TrimSpace(r.Name)
	if r.Name == "" {
		return errors.New("规则名称不能为空")
	}
	var evs []string
	for _, e := range r.Events {
		if e = strings.TrimSpace(e); e == "" {
			continue
		}
		if _, err := path.Match(e, "x"); err != nil {
			return fmt.Errorf("事件匹配式 %q 无效", e)
		}
		evs = append(evs, e)
	}
	if len(evs) == 0 {
		return errors.New("至少选择一个事件")
	}
	r.Events = evs
	switch r.MinLevel {
	case events.LevelInfo, events.LevelWarn, events.LevelError:
	default:
		return fmt.Errorf("不支持的级别 %q", r.MinLevel)
	}
	if len(r.Channels) == 0 {
		return errors.New("至少选择一个渠道")
	}
	if r.Silence < 0 {
		r.Silence = 0
	}
	return nil
}

// matches 判断启用的规则是否命中事件：级别不低于最低级别且类型命中任一事件匹配式。
func (r *Rule) matches(e events.Event) bool {
	if !r.Enable || !events.LevelAtLeast(e.Level, r.MinLevel) {
		return false
	}
	return events.MatchType(r.Events, e.Type)
}

// Module 是通知中心模块。
type Module struct {
	mu    sync.Mutex
	store *config.Store
	logs  *logbuf.Buffer
	log   *logbuf.Logger
	cfg   fileConfig

	// lastSent 记录 规则key|类型|来源 上次投递时间，用于静默去重
	lastSent map[string]time.Time
	history  []Record
	unsub    func()
	// sender 允许测试替换实际投递
	sender func(ctx context.Context, ch Channel, msg Message) error
	now    func() time.Time

	// pend 为重试用尽后等待补推的消息，见 pending.go
	pend pendingQueue
	// ctx 在 Stop 时取消：重试等待中的投递随之转入补推队列
	ctx    context.Context
	cancel context.CancelFunc
	// wake 通知补推协程立即检查（某渠道刚推送成功）
	wake chan struct{}
	// sleep 等待 d 或 ctx 取消，返回是否等满；测试可替换
	sleep func(ctx context.Context, d time.Duration) bool
}

// New 创建模块。
func New() *Module {
	ctx, cancel := context.WithCancel(context.Background())
	return &Module{
		lastSent: map[string]time.Time{}, sender: send, now: time.Now,
		pend: newPendingQueue(), ctx: ctx, cancel: cancel, wake: make(chan struct{}, 1), sleep: sleepCtx,
	}
}

// ID 实现 module.Module。
func (m *Module) ID() string { return ID }

// Title 实现 module.Module。
func (m *Module) Title() string { return "通知中心" }

// Init 实现 module.Module。
func (m *Module) Init(env module.Env) error {
	m.store, m.logs = env.Store, env.Logs
	m.log = m.logs.Logger("通知")
	if _, err := m.store.Load(ID, &m.cfg); err != nil {
		return err
	}
	// 加载后补全留空参数的默认值；只改内存，不回写文件，下次保存时随其他改动一并写入
	for i := range m.cfg.Channels {
		m.cfg.Channels[i].fillDefaults()
	}
	for i := range m.cfg.Rules {
		m.cfg.Rules[i].fillDefaults()
	}
	m.pend.path = pendingPath(m.store.Dir())
	if err := m.pend.load(); err != nil {
		// 补推队列只是尽力而为，文件损坏时丢弃，不影响模块启动
		m.log.Warnf("读取待补推的通知失败，已忽略: %v", err)
	}
	return nil
}

// Start 实现 module.Module：订阅默认事件总线，启动补推协程。
func (m *Module) Start(context.Context) error {
	if m.unsub != nil {
		return nil
	}
	m.mu.Lock()
	if m.ctx.Err() != nil {
		m.ctx, m.cancel = context.WithCancel(context.Background())
	}
	ctx := m.ctx
	m.mu.Unlock()
	m.unsub = events.Subscribe(m.handle)
	go m.backfillLoop(ctx)
	return nil
}

// Stop 实现 module.Module。
func (m *Module) Stop() error {
	if m.unsub != nil {
		m.unsub()
		m.unsub = nil
	}
	// 正在等待重试的投递收到取消后转入补推队列，下次启动继续
	m.mu.Lock()
	m.cancel()
	m.mu.Unlock()
	return nil
}

func (m *Module) saveLocked() error { return m.store.Save(ID, m.cfg) }

// dispatch 是一次待执行的投递。
type dispatch struct {
	rule string
	ch   Channel
}

// plan 在持锁状态下匹配规则并应用静默去重，返回需要投递的渠道。
func (m *Module) plan(e events.Event) []dispatch {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	var out []dispatch
	seen := map[string]bool{}
	for _, r := range m.cfg.Rules {
		if !r.matches(e) {
			continue
		}
		if r.Silence > 0 {
			k := r.Key + "|" + e.Type + "|" + e.Source
			if last, ok := m.lastSent[k]; ok && now.Sub(last) < time.Duration(r.Silence)*time.Second {
				continue
			}
			m.lastSent[k] = now
		}
		for _, ck := range r.Channels {
			// 同一事件命中多条规则时，同一渠道只发一次
			if seen[ck] {
				continue
			}
			for _, ch := range m.cfg.Channels {
				if ch.Key == ck && ch.Enable {
					seen[ck] = true
					// ch 是副本，写入实际使用的代理不影响保存的配置
					ch.Proxy = effectiveProxy(ch, m.cfg.Settings)
					out = append(out, dispatch{rule: r.Name, ch: ch})
				}
			}
		}
	}
	return out
}

func (m *Module) handle(e events.Event) {
	m.process(e, true)
}

// handleSync 同步投递，供测试使用。
func (m *Module) handleSync(e events.Event) {
	m.process(e, false)
}

func (m *Module) process(e events.Event, async bool) {
	// 测试事件只走测试接口，避免重复投递
	if e.Type == events.NotifyTest {
		return
	}
	m.mu.Lock()
	server := servername.Get()
	m.mu.Unlock()
	msg := NewMessage(e, server)
	for _, d := range m.plan(e) {
		if async {
			go m.deliver(d.rule, d.ch, msg)
		} else {
			_ = m.deliver(d.rule, d.ch, msg)
		}
	}
}

// sendOnce 投递一次。
func (m *Module) sendOnce(ch Channel, msg Message) error {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	return redactSecretErr(ch, m.sender(ctx, ch, msg))
}

// redactSecretErr 把错误信息中的渠道密钥替换为 ***。Telegram Bot Token、Bark 设备 Key、Server酱 SendKey 等
// 放在请求地址里，连接失败时 *url.Error 会带出完整地址；错误信息会进入模块日志、投递记录、待补推队列
// （GET /pending 与 notify/pending.json），只读账号与只有读权限的令牌也能看到。
func redactSecretErr(ch Channel, err error) error {
	if err == nil || ch.Secret == "" && ch.CipherKey == "" {
		return err
	}
	// 地址中的密钥可能经过路径或查询参数转义；Bark 加密密钥一并替换
	mask := func(text string) string {
		for _, s := range []string{ch.Secret, url.PathEscape(ch.Secret), url.QueryEscape(ch.Secret), ch.CipherKey} {
			if s != "" {
				text = strings.ReplaceAll(text, s, "***")
			}
		}
		return text
	}
	text := err.Error()
	out := mask(text)
	if out == text {
		return err
	}
	var re *receiverError
	if errors.As(err, &re) {
		return &receiverError{failed: re.failed, rejected: re.rejected, text: out, summary: mask(re.summary)}
	}
	return &maskedError{text: out, summary: mask(errSummary(err))}
}

// maskedError 是替换过渠道密钥的错误，summary 不含对方的响应正文。
type maskedError struct{ text, summary string }

func (e *maskedError) Error() string { return e.text }

// errSummary 返回不含对方响应正文的错误说明，用于日志与令牌可见的记录。渠道地址可以指向内网服务，
// 只有通知权限的令牌若能看到正文，就能借失败的通知读取内网服务的内容。
func errSummary(err error) string {
	var re *receiverError
	if errors.As(err, &re) {
		return re.summary
	}
	var me *maskedError
	if errors.As(err, &me) {
		return me.summary
	}
	return webhook.Summary(err)
}

// errDetail 返回含响应正文的完整错误，与 errSummary 相同时为空。
func errDetail(err error) string {
	if s := err.Error(); s != errSummary(err) {
		return s
	}
	return ""
}

// visibleError 返回给当前身份看的错误：登录会话看到含响应正文的完整错误，API 令牌只看到说明。
func visibleError(r *http.Request, summary, detail string) string {
	if detail != "" && !auth.IsToken(r.Context()) {
		return detail
	}
	return summary
}

// deliver 投递一条消息：失败时按设置重试，重试用尽仍失败则排队等渠道恢复后补推。
func (m *Module) deliver(rule string, ch Channel, msg Message) error {
	m.mu.Lock()
	retries, backfill := m.cfg.Settings.retries(), m.cfg.Settings.backfill()
	stop := m.ctx
	m.mu.Unlock()
	attempts := 0
	var err error
	for {
		attempts++
		if err = m.sendOnce(ch, msg); err == nil {
			break
		}
		var re *receiverError
		if errors.As(err, &re) {
			msg.Receivers = re.failed
		}
		if attempts > retries {
			break
		}
		// 渠道已有等待补推的消息（之前的重试已用尽，渠道仍不可用）：不再逐条等待重试，直接排在后面，
		// 由补推协程按退避统一重试；否则事件多时每条消息各占一个协程等几分钟
		if backfill > 0 && m.pend.has(ch.Key) {
			break
		}
		d := retryDelay(attempts)
		m.msgLog(ch.Key, msg.Event).Warnf("经渠道 %s 推送「%s」失败（第 %d 次），%s 后重试: %v", ch.Name, msg.Title, attempts, d, errSummary(err))
		if !m.sleep(stop, d) {
			// 程序正在停止，不再等待，直接转入补推队列
			break
		}
	}
	rec := Record{Time: m.now(), Type: msg.Event.Type, Title: msg.Title, Rule: rule, Channel: ch.Name, OK: err == nil, Attempts: attempts, RID: msg.Event.Fields["rid"]}
	if err == nil {
		m.msgLog(ch.Key, msg.Event).Infof("经渠道 %s 推送「%s」成功（共尝试 %d 次）", ch.Name, msg.Title, attempts)
	}
	if err != nil {
		rec.Error, rec.detail = errSummary(err), errDetail(err)
		if backfill > 0 && m.enqueue(rule, ch, msg) {
			rec.Queued = true
			m.msgLog(ch.Key, msg.Event).Warnf("经渠道 %s 推送「%s」失败（共 %d 次），已排队，渠道恢复后补推: %v", ch.Name, msg.Title, attempts, errSummary(err))
		} else {
			m.msgLog(ch.Key, msg.Event).Warnf("经渠道 %s 推送「%s」失败: %v", ch.Name, msg.Title, errSummary(err))
		}
	} else if m.pend.has(ch.Key) {
		// 该渠道已恢复，立即补推之前积压的消息
		m.kick(ch.Key)
	}
	m.record(rec)
	return err
}

// record 追加一条投递记录。
func (m *Module) record(rec Record) {
	m.mu.Lock()
	m.history = append(m.history, rec)
	if len(m.history) > historySize {
		m.history = m.history[len(m.history)-historySize:]
	}
	m.mu.Unlock()
}

// Routes 实现 module.Module。
func (m *Module) Routes(r module.Router) {
	channels := &crud.Collection[Channel]{
		Mu:       &m.mu,
		Items:    &m.cfg.Channels,
		Save:     m.saveLocked,
		Key:      func(c *Channel) *string { return &c.Key },
		Enabled:  func(c *Channel) *bool { return &c.Enable },
		Group:    func(c *Channel) *string { return &c.Group },
		Validate: func(c *Channel) error { return c.Validate() },
		// 密钥留空表示保持原值
		Merge: func(old, updated *Channel) {
			if updated.Secret == "" {
				updated.Secret = old.Secret
			}
			// 加密密钥只有在仍启用加密时才沿用旧值，关闭加密（模式留空）后清除。
			// 先规范化模式再判断，只含空白的模式按关闭处理，不会沿用旧密钥后又因模式为空被校验拒绝
			updated.CipherMode = strings.ToUpper(strings.TrimSpace(updated.CipherMode))
			if updated.CipherKey == "" && updated.CipherMode != "" {
				updated.CipherKey = old.CipherKey
			}
		},
		// 复制时只有占位符表示沿用模板的密钥；留空表示副本不要密钥，避免改了目标地址后把模板的密钥发过去
		Copy: func(src, dst *Channel) {
			crud.KeepSecret(src.Secret, &dst.Secret)
			crud.KeepSecret(src.CipherKey, &dst.CipherKey)
		},
		View: func(c *Channel) any {
			return channelView{Channel: *c, HasSecret: c.Secret != "", HasCipherKey: c.CipherKey != ""}
		},
		Secrets: func(c *Channel) map[string]string {
			return map[string]string{"secret": c.Secret, "cipherKey": c.CipherKey}
		},
	}
	channels.Register(r, "/channels")
	rules := &crud.Collection[Rule]{
		Mu:       &m.mu,
		Items:    &m.cfg.Rules,
		Save:     m.saveLocked,
		Key:      func(x *Rule) *string { return &x.Key },
		Enabled:  func(x *Rule) *bool { return &x.Enable },
		Group:    func(x *Rule) *string { return &x.Group },
		Validate: func(x *Rule) error { return x.Validate() },
	}
	rules.Register(r, "/rules")
	r.HandleFunc("GET /settings", m.handleGetSettings)
	r.HandleFunc("PUT /settings", m.handlePutSettings)
	r.HandleFunc("GET /event-types", m.handleEventTypes)
	r.HandleFunc("GET /history", m.handleHistory)
	r.HandleFunc("POST /channels/{key}/test", m.handleTest)
	module.DocOf(r, "GET /settings", module.Doc{Summary: "读取通知设置", Resp: Settings{}})
	module.DocOf(r, "PUT /settings", module.Doc{Summary: "保存通知设置", Req: Settings{}, Resp: Settings{}})
	module.DocOf(r, "GET /event-types", module.Doc{Summary: "可订阅的事件类型", Resp: []events.TypeInfo{}})
	module.DocOf(r, "GET /history", module.Doc{Summary: "最近的投递记录", Resp: []Record{}})
	module.DocOf(r, "POST /channels/{key}/test", module.Doc{Summary: "向渠道发送测试通知"})
	r.HandleFunc("POST /channels/test-webhook", m.handleTestWebhook)
	module.DocOf(r, "POST /channels/test-webhook", module.Doc{Summary: "用（可以尚未保存的）Webhook 渠道配置发送一条测试通知，返回变量取值、渲染后的请求与响应", Req: &testWebhookReq{}, Resp: &hooktest.Result{}})
	r.HandleFunc("GET /pending", m.handlePending)
	r.HandleFunc("DELETE /pending", m.handleClearPending)
	module.DocOf(r, "GET /pending", module.Doc{Summary: "等待补推的通知", Resp: []pendingView{}})
	module.DocOf(r, "DELETE /pending", module.Doc{Summary: "清空等待补推的通知"})
}

func (m *Module) handleGetSettings(w http.ResponseWriter, _ *http.Request) {
	m.mu.Lock()
	s := m.cfg.Settings
	m.mu.Unlock()
	httpx.OK(w, s)
}

func (m *Module) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var s Settings
	if err := httpx.ReadJSON(r, &s); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	if err := s.Validate(); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	old := m.cfg.Settings
	m.cfg.Settings = s
	if err := m.saveLocked(); err != nil {
		m.cfg.Settings = old
		httpx.Error(w, http.StatusInternalServerError, "%v", err)
		return
	}
	httpx.OK(w, s)
}

func (m *Module) handleEventTypes(w http.ResponseWriter, _ *http.Request) {
	httpx.OK(w, events.Catalog)
}

func (m *Module) handleHistory(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Record, 0, len(m.history))
	// 新记录在前
	for i := len(m.history) - 1; i >= 0; i-- {
		rec := m.history[i]
		rec.Error = visibleError(r, rec.Error, rec.detail)
		out = append(out, rec)
	}
	httpx.OK(w, out)
}

func (m *Module) handleTest(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	m.mu.Lock()
	var ch *Channel
	for i := range m.cfg.Channels {
		if m.cfg.Channels[i].Key == key {
			c := m.cfg.Channels[i]
			c.Proxy = effectiveProxy(c, m.cfg.Settings)
			ch = &c
			break
		}
	}
	server := servername.Get()
	m.mu.Unlock()
	if ch == nil {
		httpx.Error(w, http.StatusNotFound, "渠道不存在")
		return
	}
	msg := m.testMessage(server)
	// 测试通知只发一次、不排队补推，立即把结果告诉用户
	err := m.sendOnce(*ch, msg)
	rec := Record{Time: m.now(), Type: msg.Event.Type, Title: msg.Title, Rule: "测试", Channel: ch.Name, OK: err == nil, Attempts: 1}
	if err != nil {
		rec.Error, rec.detail = errSummary(err), errDetail(err)
		m.msgLog(ch.Key, msg.Event).Warnf("经渠道 %s 推送「%s」失败: %v", ch.Name, msg.Title, errSummary(err))
	}
	m.record(rec)
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, "发送失败: %v", err)
		return
	}
	if m.pend.has(ch.Key) {
		m.kick(ch.Key)
	}
	httpx.OK(w, map[string]bool{"ok": true})
}
