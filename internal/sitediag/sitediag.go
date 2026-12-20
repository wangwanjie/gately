// Package sitediag 为 Web 站点体检提供与模块无关的判断逻辑：解析结果分析、CDN 识别、错误归类、
// 证书检查、认证跳转判断与带上限的并发执行。
//
// 体检的全部探测都在 Gately 所在主机发起（本机视角），结论只代表从本机看到的情况：
// 本机请求可能被视为可信来源而跳过 WAF、认证或封禁，也看不到外网访客经过的运营商、CDN 与端口映射。
// 外网验证只预留 ExternalProber 接口，本轮不接入任何第三方探测服务，不会把用户的域名发给外部。
//
// 每条证据由 Code 与 Params 组成，界面按 Code 翻译，后端不输出自然语言结论。
package sitediag

import (
	"context"
	"sync"
	"time"
)

// Status 是一项检查或一条证据的状态。
type Status string

const (
	// StatusOK 正常
	StatusOK Status = "ok"
	// StatusWarn 可能影响访问，需要留意
	StatusWarn Status = "warn"
	// StatusError 确定无法正常访问
	StatusError Status = "error"
	// StatusInfo 说明性信息，不影响结论
	StatusInfo Status = "info"
	// StatusSkip 不适用或缺少前提而未检查
	StatusSkip Status = "skip"
)

// rank 为状态的严重程度，汇总时取最严重的一项。
func (s Status) rank() int {
	switch s {
	case StatusError:
		return 4
	case StatusWarn:
		return 3
	case StatusOK:
		return 2
	case StatusInfo:
		return 1
	}
	return 0
}

// Worse 返回两个状态中更严重的一个。
func Worse(a, b Status) Status {
	if b.rank() > a.rank() {
		return b
	}
	return a
}

// 检查项标识，按界面展示顺序排列。
const (
	IDDNS     = "dns"
	IDEntry   = "entry"
	IDCert    = "cert"
	IDBackend = "backend"
	IDAuth    = "auth"
	IDRecent  = "recent"
)

// VantageLocal 表示探测从 Gately 所在主机发起。
const VantageLocal = "local"

// 跳转目标的种类，界面据此打开对应的对象。
const (
	// LinkCert 打开证书页并按 Query 筛选
	LinkCert = "cert"
	// LinkCertAdd 打开证书页的新增表单并预填域名 Query
	LinkCertAdd = "certAdd"
	// LinkListener 打开站点所属监听的编辑框
	LinkListener = "listener"
	// LinkSite 打开站点编辑框（Query 非空时为同一监听下另一个站点的 key）
	LinkSite = "site"
	// LinkVisitors 打开访客审计并按站点筛选
	LinkVisitors = "visitors"
)

// Evidence 是一条检查证据：Code 为界面翻译键，Params 为插值参数。
type Evidence struct {
	Code   string            `json:"code"`
	Status Status            `json:"status"`
	Params map[string]string `json:"params,omitempty"`
}

// Link 是异常可以跳转到的对象。
type Link struct {
	Kind  string `json:"kind"`
	Query string `json:"query,omitempty"`
}

// Check 是一项检查的结果。At 为检查完成的时刻，DurationMs 为耗时。
type Check struct {
	ID         string     `json:"id"`
	Status     Status     `json:"status"`
	Evidence   []Evidence `json:"evidence"`
	Links      []Link     `json:"links,omitempty"`
	At         time.Time  `json:"at"`
	DurationMs int64      `json:"durationMs"`
	start      time.Time
}

// NewCheck 开始一项检查并记下开始时刻。
func NewCheck(id string) *Check {
	return &Check{ID: id, Evidence: []Evidence{}, start: time.Now()}
}

// Add 追加一条证据，kv 为成对的参数名与参数值。
func (c *Check) Add(code string, st Status, kv ...string) {
	var params map[string]string
	if len(kv) >= 2 {
		params = make(map[string]string, len(kv)/2)
		for i := 0; i+1 < len(kv); i += 2 {
			params[kv[i]] = kv[i+1]
		}
	}
	c.Evidence = append(c.Evidence, Evidence{Code: code, Status: st, Params: params})
}

// Link 追加一个跳转目标，相同的目标只保留一个。
func (c *Check) Link(kind, query string) {
	for _, l := range c.Links {
		if l.Kind == kind && l.Query == query {
			return
		}
	}
	c.Links = append(c.Links, Link{Kind: kind, Query: query})
}

// Worst 返回目前证据中最严重的状态，没有证据时为 skip。
func (c *Check) Worst() Status {
	st := StatusSkip
	for _, e := range c.Evidence {
		st = Worse(st, e.Status)
	}
	return st
}

// Finish 按证据汇总状态并记下完成时刻与耗时：取最严重的证据状态，没有证据时为 skip。
func (c *Check) Finish() Check {
	c.Status = c.Worst()
	c.At = time.Now()
	if !c.start.IsZero() {
		c.DurationMs = c.At.Sub(c.start).Milliseconds()
	}
	return *c
}

// External 是外网验证的状态。本轮只预留接口，Configured 恒为 false，界面显示“未配置外部探测”。
type External struct {
	Configured bool       `json:"configured"`
	Evidence   []Evidence `json:"evidence,omitempty"`
}

// ExternalProber 是外网探测的预留接口：从 Gately 以外的位置访问域名与端口并返回证据。
// 实现必须由管理员单独配置并授权后才可启用，且只发送管理员确认过的域名。
type ExternalProber interface {
	Probe(ctx context.Context, domain string, port int) ([]Evidence, error)
}

// Report 是一次站点体检的结果。
type Report struct {
	Listener string `json:"listener"`
	Site     string `json:"site"`
	// Domain 为本次探测使用的域名（通配域名换成一个具体子域名），Domains 为站点可选的域名
	Domain  string   `json:"domain"`
	Domains []string `json:"domains"`
	// Vantage 为探测位置，本轮固定为 local（本机视角）
	Vantage string `json:"vantage"`
	// Trust 为本机请求可能被视为可信来源的原因代码，界面据此提醒结论的局限
	Trust      []string  `json:"trust"`
	External   External  `json:"external"`
	Status     Status    `json:"status"`
	StartedAt  time.Time `json:"startedAt"`
	FinishedAt time.Time `json:"finishedAt"`
	Checks     []Check   `json:"checks"`
}

// Summarize 按各项检查汇总报告状态。
func (r *Report) Summarize() {
	st := StatusSkip
	for _, c := range r.Checks {
		st = Worse(st, c.Status)
	}
	r.Status = st
}

// Parallel 以最多 limit 个并发执行任务，全部结束后返回。任务需自行响应 ctx 的取消与超时；
// ctx 已取消时尚未开始的任务不再执行。
func Parallel(ctx context.Context, limit int, tasks ...func(context.Context)) {
	if limit < 1 {
		limit = 1
	}
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for _, task := range tasks {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			wg.Wait()
			return
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			if ctx.Err() != nil {
				return
			}
			task(ctx)
		}()
	}
	wg.Wait()
}
