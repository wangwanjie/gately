// Package waf 实现基于 Coraza 与 OWASP 核心规则集（CRS）的 Web 应用防火墙，
// 以实例形式供 Web 服务的站点引用。
package waf

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"github.com/wangwanjie/gately/internal/events"
	"io/fs"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"

	"github.com/corazawaf/coraza/v3"
	txhttp "github.com/corazawaf/coraza/v3/http"
	"github.com/corazawaf/coraza/v3/types"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

// ID 是模块标识。
const ID = "waf"

// 规则集类型
const (
	RuleCRS    = "crs"
	RuleCustom = "custom"
)

// 工作模式
const (
	ModeBlock  = "block"
	ModeDetect = "detect"
)

// 请求体超过检查上限时的处理方式
const (
	// BodyLimitReject 直接拒绝（413），与 Coraza 默认行为一致
	BodyLimitReject = "reject"
	// BodyLimitPartial 只检查前面不超过上限的部分，其余内容原样转发，适合上传大文件的站点
	BodyLimitPartial = "partial"
)

// 请求体检查上限（MB）：0 表示沿用 Coraza 默认的 12.5 MB；Coraza 硬性上限为 1 GiB
const (
	defaultBodyLimitBytes = 13107200
	maxBodyLimitMB        = 1024
)

// 参数个数与上传文件个数的上限。Coraza 3.9 起超过上限的请求按请求体解析失败拦截（400），之前是超出部分不检查、照常放行；
// 引擎默认的 1000 个参数、100 个文件会误拦批量接口提交的较大 JSON 与整个文件夹的上传，这里放宽。
// 检查耗时与参数个数成正比（5000 个约 0.8 秒 CPU），再放宽容易被用来消耗 CPU；
// 个别站点需要更多时，可在自定义规则组里写同名指令覆盖。
const (
	argumentsLimit  = 5000
	uploadFileLimit = 1000
)

// CRS 4 默认的受限请求头（REQUEST-901 中 tx.restricted_headers_basic 的默认值）。
// Expect 始终放行：curl、WebDAV 客户端上传较大的内容时会带 Expect: 100-continue，Go 的 HTTP 服务会自行处理；
// WebDAV 兼容模式另外放行锁与断点续传用到的 Lock-Token、If、Content-Range。
var (
	restrictedHeaders       = "/content-encoding/ /proxy/ /lock-token/ /content-range/ /if/ /x-http-method-override/ /x-http-method/ /x-method-override/ /x-middleware-subrequest/"
	restrictedHeadersWebDAV = "/content-encoding/ /proxy/ /x-http-method-override/ /x-http-method/ /x-method-override/ /x-middleware-subrequest/"
	webdavMethods           = "GET HEAD POST OPTIONS PUT PATCH DELETE PROPFIND PROPPATCH MKCOL COPY MOVE LOCK UNLOCK"
)

// skipBodyRuleBaseID 是“按路径跳过请求体检查”生成规则的起始 ID，webdavRuleBaseID 是 WebDAV 兼容模式规则的起始 ID，
// 都避开 CRS 使用的 9xxxxx 段
const (
	skipBodyRuleBaseID = 8810000
	webdavRuleBaseID   = 8811000
)

// RuleSet 是实例中的一组规则。
type RuleSet struct {
	Enable bool   `json:"enable"`
	Remark string `json:"remark"`
	Type   string `json:"type"`
	// Param：CRS 类型为规则文件名列表（每行一个，留空表示全部）；自定义类型为 SecLang 指令
	Param string `json:"param"`
	// Exclude 只用于 CRS 类型：为 true 时启用 Param 所列文件以外的全部规则文件，为 false 时只启用所列文件
	Exclude bool `json:"exclude"`
}

// crsFiles 返回 CRS 类型规则组要加载的规则文件。没有列出文件时，两种方式都是全部启用。
func (rs *RuleSet) crsFiles() []string {
	listed := splitLines(rs.Param)
	if len(listed) == 0 {
		return CRSFiles()
	}
	if !rs.Exclude {
		return listed
	}
	skip := map[string]bool{}
	for _, f := range listed {
		skip[f] = true
	}
	var out []string
	for _, f := range CRSFiles() {
		if !skip[f] {
			out = append(out, f)
		}
	}
	return out
}

// Instance 是一个 WAF 实例。
type Instance struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Group 为列表中的分组名称，只影响管理界面的展示，留空为未分组
	Group  string `json:"group"`
	Enable bool   `json:"enable"`
	Mode   string `json:"mode"`
	// Paranoia 为 CRS 偏执等级 1~4，越高越严格、误报越多
	Paranoia          int       `json:"paranoia"`
	InboundThreshold  int       `json:"inboundThreshold"`
	OutboundThreshold int       `json:"outboundThreshold"`
	RuleSets          []RuleSet `json:"ruleSets"`
	// BodyLimitMB 是请求体检查上限（MB），0 表示默认 12.5 MB
	BodyLimitMB int `json:"bodyLimitMB"`
	// BodyLimitAction 是请求体超过上限时的处理方式：reject（默认）或 partial
	BodyLimitAction string `json:"bodyLimitAction"`
	// SkipBodyPaths 是不检查请求体的路径前缀，每行一个（如 /api/upload）；请求头、URL 与参数仍照常检查
	SkipBodyPaths string `json:"skipBodyPaths"`
	// WebDAV 为 true 时放行 WebDAV 与上传用到的方法、请求头与任意内容类型，供网盘、WebDAV 等站点使用
	WebDAV bool `json:"webdav"`
	// RegexPrefilter 控制是否启用 Coraza 的正则预过滤（SecRxPreFilter）：先用字面量快速排除不可能命中的正则，
	// 可降低约 16% 的检测 CPU。nil（存量配置）视为开启
	RegexPrefilter *bool `json:"regexPrefilter"`
	// SafeLine 为接入雷池检测引擎的设置，可与规则组同时使用：先经雷池检测，再经规则组检查
	SafeLine SafeLine `json:"safeline"`
	Remark   string   `json:"remark"`
}

type fileConfig struct {
	Instances []Instance `json:"instances"`
}

// CRSFiles 返回内置 CRS 的规则文件列表。
func CRSFiles() []string {
	entries, _ := fs.ReadDir(crsFS, crsDir)
	var out []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".conf") {
			out = append(out, e.Name())
		}
	}
	return out
}

// fillDefaults 为留空（零值）的参数补默认值，不做校验、不会失败。保存时由 Validate 开头调用；
// 从配置文件加载时也调用，手工编辑或外部生成的配置缺这些字段时不会以零值运行
// （异常分阈值 0 时拦截模式下所有请求都被拦，规则组类型为空时不按 CRS 加载初始化设置，
// 雷池检测超时 0 时每次检测立即超时）。
func (in *Instance) fillDefaults() {
	if in.Mode == "" {
		in.Mode = ModeBlock
	}
	if in.Paranoia == 0 {
		in.Paranoia = 1
	}
	if in.InboundThreshold <= 0 {
		in.InboundThreshold = 5
	}
	if in.OutboundThreshold <= 0 {
		in.OutboundThreshold = 4
	}
	if in.RegexPrefilter == nil {
		on := true
		in.RegexPrefilter = &on
	}
	if in.BodyLimitAction == "" {
		in.BodyLimitAction = BodyLimitReject
	}
	for i := range in.RuleSets {
		if in.RuleSets[i].Type == "" {
			in.RuleSets[i].Type = RuleCRS
		}
	}
	in.SafeLine.fillDefaults()
}

// Validate 校验实例并补全默认值。
func (in *Instance) Validate() error {
	if err := in.validate(); err != nil {
		return err
	}
	return in.tryCompile()
}

// tryCompile 试编译一次，尽早发现自定义规则的语法错误。编译会执行规则里的指令（如打开 SecAuditLog 指定的文件），
// 因此经接口提交的实例要先通过 authorizeFileDirectives。
func (in *Instance) tryCompile() error {
	if _, err := compile(*in, nil); err != nil {
		return fmt.Errorf("规则编译失败: %w", err)
	}
	return nil
}

func (in *Instance) validate() error {
	in.fillDefaults()
	if err := crud.NormalizeGroup(&in.Group); err != nil {
		return err
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return errors.New("名称不能为空")
	}
	switch in.Mode {
	case ModeBlock, ModeDetect:
	default:
		return fmt.Errorf("未知模式 %q", in.Mode)
	}
	if in.Paranoia < 1 || in.Paranoia > 4 {
		return errors.New("偏执等级应为 1~4")
	}
	if in.BodyLimitMB < 0 || in.BodyLimitMB > maxBodyLimitMB {
		return fmt.Errorf("请求体检查上限应为 0~%d MB", maxBodyLimitMB)
	}
	switch in.BodyLimitAction {
	case BodyLimitReject, BodyLimitPartial:
	default:
		return fmt.Errorf("未知的请求体超限处理方式 %q", in.BodyLimitAction)
	}
	paths := splitLines(in.SkipBodyPaths)
	for _, p := range paths {
		// 路径会写进 SecRule 的操作符参数，只允许不含空白、引号与反斜杠的绝对路径
		if !strings.HasPrefix(p, "/") || strings.ContainsAny(p, " \t\"\\'") {
			return fmt.Errorf("跳过请求体检查的路径 %q 无效，应以 / 开头且不含空格、引号或反斜杠", p)
		}
	}
	in.SkipBodyPaths = strings.Join(paths, "\n")
	known := map[string]bool{}
	for _, f := range CRSFiles() {
		known[f] = true
	}
	for i := range in.RuleSets {
		rs := &in.RuleSets[i]
		switch rs.Type {
		case RuleCRS:
			for _, f := range splitLines(rs.Param) {
				if !known[f] {
					return fmt.Errorf("未知的 CRS 规则文件 %q", f)
				}
			}
		case RuleCustom:
			// 排除只对 CRS 规则文件有意义
			rs.Exclude = false
		default:
			return fmt.Errorf("未知的规则类型 %q", rs.Type)
		}
	}
	if err := in.SafeLine.validate(); err != nil {
		return err
	}
	_, err := in.directives()
	return err
}

// hasRuleSets 判断实例是否有启用的规则组。
func (in *Instance) hasRuleSets() bool {
	for _, rs := range in.RuleSets {
		if rs.Enable {
			return true
		}
	}
	return false
}

func splitLines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// lfiRulesFile 是 CRS 的本地文件包含（LFI）规则文件。
const lfiRulesFile = "REQUEST-930-APPLICATION-ATTACK-LFI.conf"

// jsonNamesLFIExclusion 让规则 930120 不再检查 JSON 请求体的字段名。
// Coraza 把 JSON 字段名展开为 json.credentials.secret、json.default.forwardAuth 这样的形式，
// 其中的 “.credentials”“.forward”“.history”“.profile” 等片段会命中 CRS 的敏感文件名单，
// 导致提交普通 JSON（例如 Gately 自身的 DDNS、Web 服务配置）被判为文件访问攻击而拦截。
// 字段值仍按原规则检查，攻击载荷通常位于值中，不受影响。
const jsonNamesLFIExclusion = "SecRuleUpdateTargetById 930120 \"!ARGS_NAMES:/^json\\./\"\n"

// prefilterOn 返回是否启用正则预过滤，未设置时默认开启。
func (in *Instance) prefilterOn() bool {
	return in.RegexPrefilter == nil || *in.RegexPrefilter
}

// correlationRulesFile 是 CRS 的汇总报告规则文件。
const correlationRulesFile = "RESPONSE-980-CORRELATION.conf"

// quietCorrelation 关掉 980170 的命中日志。它在请求结束后汇总各项异常分，不参与拦截；
// Coraza 3.9 起各阶段的规则默认都写日志，保留它会让每个命中规则的请求多记一条、命中次数多算一次。
// 只改日志动作、不移除规则，用户自定义规则里引用它的指令仍然有效。
const quietCorrelation = "SecRuleUpdateActionById 980170 \"nolog\"\n"

// directives 生成实例的 SecLang 指令。
func (in *Instance) directives() (string, error) {
	var b strings.Builder
	// SecRxPreFilter 必须出现在全部规则（含 coraza.conf-recommended 中的规则）之前才对后续正则生效
	if in.prefilterOn() {
		b.WriteString("SecRxPreFilter On\n")
	}
	b.WriteString("Include " + corazaConfigFile + "\n")
	if in.Mode == ModeDetect {
		b.WriteString("SecRuleEngine DetectionOnly\n")
	} else {
		b.WriteString("SecRuleEngine On\n")
	}
	// 响应体检查开销较大，只检查请求
	b.WriteString("SecResponseBodyAccess Off\n")
	// 请求体检查上限与超限处理方式；partial 只检查前面的部分，其余内容由 Coraza 原样转发给后端
	limit := int64(defaultBodyLimitBytes)
	if in.BodyLimitMB > 0 {
		limit = int64(in.BodyLimitMB) << 20
	}
	fmt.Fprintf(&b, "SecRequestBodyLimit %d\n", limit)
	if in.BodyLimitAction == BodyLimitPartial {
		b.WriteString("SecRequestBodyLimitAction ProcessPartial\n")
	} else {
		b.WriteString("SecRequestBodyLimitAction Reject\n")
	}
	fmt.Fprintf(&b, "SecArgumentsLimit %d\nSecUploadFileLimit %d\n", argumentsLimit, uploadFileLimit)
	// WebDAV 兼容模式：PUT 与 application/octet-stream 的请求体是文件内容，按表单参数解析只会产生误报，不再检查
	if in.WebDAV {
		fmt.Fprintf(&b, "SecRule REQUEST_METHOD \"@streq PUT\" \"id:%d,phase:1,pass,t:none,nolog,ctl:requestBodyAccess=Off\"\n", webdavRuleBaseID)
		fmt.Fprintf(&b, "SecRule REQUEST_HEADERS:Content-Type \"@beginsWith application/octet-stream\" \"id:%d,phase:1,pass,t:none,nolog,ctl:requestBodyAccess=Off\"\n", webdavRuleBaseID+1)
	}
	// 按路径关闭请求体检查：在阶段 1 用 ctl 关掉请求体访问，Coraza 便不再缓冲和检查请求体
	// 含 .. 的路径（/api/upload/../login）实际指向别处，照常检查；ctl 写在链的最后一条，两个条件都满足才执行
	for i, p := range splitLines(in.SkipBodyPaths) {
		fmt.Fprintf(&b, "SecRule REQUEST_FILENAME \"@beginsWith %s\" \"id:%d,phase:1,pass,t:none,nolog,chain\"\n", p, skipBodyRuleBaseID+i)
		b.WriteString("SecRule REQUEST_FILENAME \"!@rx (?i)(?:[/\\x5c]|%2f|%5c)(?:\\.|%2e){2}\" \"t:none,ctl:requestBodyAccess=Off\"\n")
	}
	hasCRS := false
	for _, rs := range in.RuleSets {
		if rs.Enable && rs.Type == RuleCRS {
			hasCRS = true
		}
	}
	if hasCRS {
		b.WriteString("Include " + crsSetupFile + "\n")
		fmt.Fprintf(&b, "SecAction \"id:900000,phase:1,pass,t:none,nolog,setvar:tx.blocking_paranoia_level=%d\"\n", in.Paranoia)
		fmt.Fprintf(&b, "SecAction \"id:900110,phase:1,pass,t:none,nolog,setvar:tx.inbound_anomaly_score_threshold=%d,setvar:tx.outbound_anomaly_score_threshold=%d\"\n",
			in.InboundThreshold, in.OutboundThreshold)
		// 以下变量须在 REQUEST-901 初始化之前设置，CRS 只在未设置时才写入默认值
		headers := restrictedHeaders
		if in.WebDAV {
			headers = restrictedHeadersWebDAV
			fmt.Fprintf(&b, "SecAction \"id:900200,phase:1,pass,t:none,nolog,setvar:'tx.allowed_methods=%s'\"\n", webdavMethods)
		}
		fmt.Fprintf(&b, "SecAction \"id:900250,phase:1,pass,t:none,nolog,setvar:'tx.restricted_headers_basic=%s'\"\n", headers)
	}
	included := map[string]bool{}
	include := func(f string) {
		if !included[f] {
			included[f] = true
			b.WriteString("Include " + crsDir + "/" + f + "\n")
			if f == lfiRulesFile {
				b.WriteString(jsonNamesLFIExclusion)
			}
			if f == correlationRulesFile {
				b.WriteString(quietCorrelation)
			}
		}
	}
	for _, rs := range in.RuleSets {
		if !rs.Enable {
			continue
		}
		if rs.Type == RuleCustom {
			b.WriteString(rs.Param + "\n")
			continue
		}
		files := rs.crsFiles()
		// 初始化与阻断判定规则是 CRS 工作的前提，按需自动补上并保持正确顺序
		include("REQUEST-901-INITIALIZATION.conf")
		for _, f := range files {
			if !strings.HasSuffix(f, "BLOCKING-EVALUATION.conf") && !strings.HasPrefix(f, "RESPONSE-980") {
				include(f)
			}
		}
		include("REQUEST-949-BLOCKING-EVALUATION.conf")
		for _, f := range files {
			include(f)
		}
	}
	if hasCRS && in.WebDAV {
		// 上传的文件可能是任意内容类型（图片、压缩包等），部分客户端 PUT 时也不带 Content-Type，
		// 不再按 CRS 的内容类型白名单（920420）与缺少 Content-Type（920340）拦截
		b.WriteString("SecRuleRemoveById 920420 920340\n")
	}
	return b.String(), nil
}

// compile 编译实例，onMatch 在规则命中时回调。
func compile(in Instance, onMatch func(types.MatchedRule)) (coraza.WAF, error) {
	d, err := in.directives()
	if err != nil {
		return nil, err
	}
	cfg := coraza.NewWAFConfig().WithRootFS(crsFS).WithDirectives(d)
	if onMatch != nil {
		cfg = cfg.WithErrorCallback(onMatch)
	}
	w, err := coraza.NewWAF(cfg)
	// 构建时去掉了 @validateSchema 时，Coraza 只报 “operator validateSchema not found”，这里换成说明原因与处理办法的提示
	if err != nil && !validateSchemaAvailable && strings.Contains(err.Error(), "operator validateSchema not found") {
		return nil, errValidateSchemaUnavailable
	}
	return w, err
}

// errValidateSchemaUnavailable 是自定义规则用到 @validateSchema、而本次构建没有包含该操作符时的错误。
var errValidateSchemaUnavailable = errors.New("自定义规则使用了 @validateSchema 操作符，当前版本为减小程序体积没有包含它，请删除或改写用到它的规则")

type compiled struct {
	// waf 为规则组编译出的 Coraza 实例；只用雷池、没有启用规则组时为空，不再经过 Coraza
	waf coraza.WAF
	// safe 为雷池检测，未启用时为空
	safe    *safelineChecker
	enabled bool
	name    string
	blocked atomic.Int64
	matched atomic.Int64
}

// Module 是 WAF 模块。
type Module struct {
	mu     sync.Mutex
	store  *config.Store
	logs   *logbuf.Buffer
	cfg    fileConfig
	state  sync.Map // key -> *compiled
	errors map[string]string
}

// New 创建模块。
func New() *Module { return &Module{errors: map[string]string{}} }

// ID 实现 module.Module。
func (m *Module) ID() string { return ID }

// Title 实现 module.Module。
func (m *Module) Title() string { return "WAF 防火墙" }

// Init 实现 module.Module。
func (m *Module) Init(env module.Env) error {
	m.store, m.logs = env.Store, env.Logs
	if _, err := m.store.Load(ID, &m.cfg); err != nil {
		return err
	}
	// 加载后补全留空参数的默认值再编译规则；只改内存，不回写文件，下次保存时随其他改动一并写入
	for i := range m.cfg.Instances {
		m.cfg.Instances[i].fillDefaults()
	}
	for _, in := range m.cfg.Instances {
		m.buildLocked(in.Key)
	}
	return nil
}

// Start 实现 module.Module。
func (m *Module) Start(context.Context) error { return nil }

// Stop 实现 module.Module。
func (m *Module) Stop() error { return nil }

func (m *Module) saveLocked() error { return m.store.Save(ID, m.cfg) }

// buildLocked 重新编译实例；编译失败时保留错误并让引用该实例的站点直接放行。
func (m *Module) buildLocked(key string) {
	var inst *Instance
	for i := range m.cfg.Instances {
		if m.cfg.Instances[i].Key == key {
			inst = &m.cfg.Instances[i]
		}
	}
	// 旧实例的雷池连接池不再使用，关闭空闲连接；进行中的检测结束后归还的连接也会关闭
	if old, ok := m.state.Load(key); ok && old.(*compiled).safe != nil {
		defer old.(*compiled).safe.client.close()
	}
	if inst == nil {
		m.state.Delete(key)
		delete(m.errors, key)
		return
	}
	log := m.logs.Logger(inst.Name).With(logbuf.Fields{logbuf.FieldObj: inst.Key})
	c := &compiled{enabled: inst.Enable, name: inst.Name}
	if old, ok := m.state.Load(key); ok {
		c.blocked.Store(old.(*compiled).blocked.Load())
		c.matched.Store(old.(*compiled).matched.Load())
	}
	if inst.SafeLine.Enable {
		c.safe = newSafeLineChecker(inst, log)
		// 与拦截计数一样，修改实例后保留累计的检测失败次数
		if old, ok := m.state.Load(key); ok && old.(*compiled).safe != nil {
			c.safe.errors.Store(old.(*compiled).safe.errors.Load())
		}
		if !inst.hasRuleSets() {
			delete(m.errors, key)
			m.state.Store(key, c)
			return
		}
	}
	w, err := compile(*inst, func(r types.MatchedRule) {
		c.matched.Add(1)
		// 只记录有明确消息的规则命中，过滤 CRS 内部的计分规则
		if r.Message() != "" {
			log.With(matchFields(r)).Warnf("%s", r.ErrorLog())
		}
	})
	if err != nil {
		m.errors[key] = err.Error()
		log.Errorf("编译失败: %v", err)
		if c.safe != nil {
			// 规则组编译失败时雷池检测照常生效，只是不执行规则组
			m.state.Store(key, c)
			return
		}
		m.state.Delete(key)
		return
	}
	delete(m.errors, key)
	c.waf = trackedWAF{w}
	m.state.Store(key, c)
}

// Middleware 返回经过指定实例检查的处理器。实例不存在、停用或编译失败时直接放行，
// 每次请求时读取最新实例，修改 WAF 配置后无需重启 Web 服务。
func (m *Module) Middleware(key string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		v, ok := m.state.Load(key)
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		c := v.(*compiled)
		if !c.enabled {
			next.ServeHTTP(w, r)
			return
		}
		// 先经雷池检测：拦截或检测引擎不可用且设置为拒绝时已写出响应
		if c.safe != nil && !c.safe.check(w, r, c) {
			return
		}
		if c.waf == nil {
			next.ServeHTTP(w, r)
			return
		}
		r, done := trackRequest(r)
		defer done()
		rec := &blockRecorder{ResponseWriter: w, info: r.Context().Value(ctxKeyReqInfo{}).(*reqInfo)}
		txhttp.WrapHandler(c.waf, next).ServeHTTP(rec, r)
		if !rec.interrupted {
			return
		}
		httpx.MarkWAFBlocked(r)
		c.blocked.Add(1)
		events.Publish(blockedEvent(c.name, r))
		if rec.held {
			// drop 等动作：Coraza 只为 deny 取状态码，其余中断在请求阶段写 200、在响应阶段沿用后端的状态码并清空正文；
			// 这次写出已被拦下，在 Web 服务内交给站点按拒绝方式收尾（403 或断开连接），其他调用方直接回 403。
			// 响应阶段中断时 Coraza 已清空后端的响应头并设置 Content-Length: 0，这里去掉，避免与拒绝响应的正文冲突
			w.Header().Del("Content-Length")
			if !httpx.MarkWAFDropped(r) {
				http.Error(w, "403 Forbidden", http.StatusForbidden)
			}
		}
	})
}

// maxEventText 为拦截事件中域名、路径的最大字符数，超出部分截断。
const maxEventText = 300

// blockedEvent 返回 WAF 拦截事件。域名与路径来自访客，会进入通知（Webhook、各推送渠道）与日志：
// 控制字符（换行等）换成转义形式，过长时截断；各通知渠道另按自己的格式转义。
func blockedEvent(source string, r *http.Request) events.Event {
	host, path := eventText(r.Host), eventText(r.URL.Path)
	return events.Event{
		Type:    events.WAFBlocked,
		Source:  source,
		Level:   events.LevelWarn,
		Title:   "WAF 拦截了请求",
		Message: r.Method + " " + host + path,
		Fields:  map[string]string{"ip": r.RemoteAddr, "host": host, "path": path},
	}
}

// eventText 把访客文本中的控制字符换成 Go 字符串转义形式（如 \n），并截断到 maxEventText 个字符。
func eventText(s string) string {
	var b strings.Builder
	n := 0
	for _, c := range s {
		if n >= maxEventText {
			b.WriteString("…")
			break
		}
		n++
		if unicode.IsControl(c) || c == '\u2028' || c == '\u2029' {
			q := strconv.QuoteRune(c)
			b.WriteString(q[1 : len(q)-1])
			continue
		}
		b.WriteRune(c)
	}
	return b.String()
}

// blockRecorder 包在 Coraza 外层，接收 Coraza 写给访客的响应头，据事务的中断状态识别 WAF 拦截。
// 后端自己返回 403 等不算拦截；deny 中断由 Coraza 写出规则的状态码，其余中断（drop 等）的写出被拦下交给调用方处理。
type blockRecorder struct {
	http.ResponseWriter
	info *reqInfo
	// wrote 表示响应头已写出（或连接已劫持）
	wrote bool
	// interrupted 表示写出响应头时事务已被规则中断（任一阶段）；held 表示该次写出属于非 deny 中断，已被拦下
	interrupted, held bool
}

func (b *blockRecorder) WriteHeader(code int) {
	if !b.wrote && code >= 200 && b.info != nil && b.info.tx != nil && b.info.tx.IsInterrupted() {
		b.interrupted = true
		if it := b.info.tx.Interruption(); it == nil || it.Action != "deny" {
			b.wrote = true
			b.held = true
			return
		}
	}
	if code >= 200 {
		b.wrote = true
	}
	b.ResponseWriter.WriteHeader(code)
}

func (b *blockRecorder) Write(p []byte) (int, error) {
	if b.held {
		// 被拦下的中断响应不再写出正文（Coraza 中断后本就不写正文，这里兜底）
		return len(p), nil
	}
	b.wrote = true
	return b.ResponseWriter.Write(p)
}

// Unwrap 让 WebSocket 升级等能访问底层连接。
func (b *blockRecorder) Unwrap() http.ResponseWriter { return b.ResponseWriter }

// Flush 透传刷新。Coraza 用类型断言判断下游能力，必须显式实现，否则流式响应会被缓冲。
func (b *blockRecorder) Flush() {
	_ = http.NewResponseController(b.ResponseWriter).Flush()
}

// Hijack 透传连接劫持，使经过 WAF 的站点仍能升级 WebSocket。
func (b *blockRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	b.wrote = true
	return http.NewResponseController(b.ResponseWriter).Hijack()
}

// InstanceInfo 是供其他模块选择实例的简要信息。
type InstanceInfo struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// Instances 返回实例列表。
func (m *Module) Instances() []InstanceInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]InstanceInfo, 0, len(m.cfg.Instances))
	for _, in := range m.cfg.Instances {
		out = append(out, InstanceInfo{Key: in.Key, Name: in.Name})
	}
	return out
}

// HasInstance 判断实例是否存在，供 Web 服务批量设置 WAF 引用时校验。
func (m *Module) HasInstance(key string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, in := range m.cfg.Instances {
		if in.Key == key {
			return true
		}
	}
	return false
}

// InstanceView 是带统计的实例。
type InstanceView struct {
	Instance
	Error   string `json:"error,omitempty"`
	Blocked int64  `json:"blocked"`
	Matched int64  `json:"matched"`
	// SafeLineError 为最近一次雷池检测失败的原因，正常时为空；SafeLineErrors 为累计失败次数
	SafeLineError  string `json:"safelineError,omitempty"`
	SafeLineErrors int64  `json:"safelineErrors"`
}

func (m *Module) viewLocked(in *Instance) any {
	v := InstanceView{Instance: *in, Error: m.errors[in.Key]}
	if c, ok := m.state.Load(in.Key); ok {
		cc := c.(*compiled)
		v.Blocked = cc.blocked.Load()
		v.Matched = cc.matched.Load()
		if cc.safe != nil {
			v.SafeLineError = cc.safe.status()
			v.SafeLineErrors = cc.safe.errors.Load()
		}
	}
	return v
}

// Routes 实现 module.Module。
func (m *Module) Routes(r module.Router) {
	insts := &crud.Collection[Instance]{
		Mu:       &m.mu,
		Items:    &m.cfg.Instances,
		Save:     m.saveLocked,
		Key:      func(in *Instance) *string { return &in.Key },
		Enabled:  func(in *Instance) *bool { return &in.Enable },
		Group:    func(in *Instance) *string { return &in.Group },
		Validate: func(in *Instance) error { return in.validate() },
		// 先确认允许使用读写文件的指令，再试编译：编译本身就会创建或打开这些文件
		Authorize: authorizeFileDirectives,
		Check:     func(in *Instance) error { return in.tryCompile() },
		View:      m.viewLocked,
		Changed:   m.buildLocked,
		Removed:   m.buildLocked,
	}
	insts.Register(r, "/instances")
	// 测试雷池检测引擎：心跳确认连接，再送检示例攻击确认能识别
	r.HandleFunc("POST /safeline/test", func(w http.ResponseWriter, req *http.Request) {
		var s SafeLine
		if err := httpx.ReadJSON(req, &s); err != nil {
			httpx.Error(w, http.StatusBadRequest, "%s", err.Error())
			return
		}
		res, err := TestSafeLine(s)
		if err != nil {
			httpx.Error(w, http.StatusBadGateway, "%s", err.Error())
			return
		}
		httpx.OK(w, res)
	})
	r.HandleFunc("GET /crs", func(w http.ResponseWriter, req *http.Request) {
		httpx.OK(w, CRSFiles())
	})
	r.HandleFunc("GET /crs/{file}", func(w http.ResponseWriter, req *http.Request) {
		name := path.Base(req.PathValue("file"))
		data, err := fs.ReadFile(crsFS, crsDir+"/"+name)
		if err != nil {
			httpx.Error(w, http.StatusNotFound, "规则文件不存在")
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		_, _ = w.Write(data)
	})
}
