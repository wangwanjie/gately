package webservice

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/maintwin"
	"github.com/wangwanjie/gately/internal/module"
	"github.com/wangwanjie/gately/internal/webpage"
)

// 维护计划：在设定的时段内，匹配的站点连不上后端时返回维护页（503，附 Retry-After），后端恢复后访客立即能正常访问。
// 期间的连接失败是预期内的：只记调试日志，不计入站点错误数与 5xx 告警，也不发布后端故障事件。
// 开启 Force 后不再尝试连接后端，时段内一律显示维护页，用于升级过程中后端时好时坏的情况。

const (
	maxMaintenance      = 100
	maxMaintenanceSites = 500
	maxMaintenanceHosts = 100
	maxMaintenanceName  = 64
	maxMaintenanceNote  = 200
)

// Maintenance 是一条维护计划，按站点或后端地址匹配，满足任意一项即生效。
type Maintenance struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Enable bool   `json:"enable"`
	// Sites 为适用的站点，写作 "监听key/站点key"，默认站点的站点 key 为 default；站点删除后自动移除，移到其他监听后自动改写
	Sites []string `json:"sites"`
	// Backends 为适用的后端地址：只写 IP 或主机名时匹配该主机的全部端口，带端口时只匹配这个端口。
	// 与站点、分路径规则、按用户分流中填写的后端地址按字面比较，不做域名解析
	Backends []string `json:"backends"`
	// Kind 为重复方式：once（一次性）、daily（每天）、weekly（每周）
	Kind string `json:"kind"`
	// Start：once 为 RFC 3339 时间；daily、weekly 为 "HH:MM"，按实例时区解释
	Start string `json:"start"`
	// End 仅 once 使用（RFC 3339）
	End string `json:"end,omitempty"`
	// Duration 为周期计划的时长（分钟）
	Duration int `json:"duration,omitempty"`
	// Days 为 weekly 生效的星期（0 为周日）
	Days []int `json:"days,omitempty"`
	// Force 为 true 时维护期间一律显示维护页，不再连接后端；默认只在连不上后端时显示
	Force  bool   `json:"force"`
	Remark string `json:"remark,omitempty"`
}

// MaintenanceSite 是维护计划当前匹配到的一个站点。
type MaintenanceSite struct {
	Listener string `json:"listener"`
	Site     string `json:"site"`
	// Label 为“监听名 / 站点名”，默认站点的站点名为 @default
	Label string `json:"label"`
}

// MaintenanceView 是维护计划列表的输出。
type MaintenanceView struct {
	Maintenance
	// Active 表示正在维护，Until 为本次维护的结束时间
	Active bool       `json:"active"`
	Until  *time.Time `json:"until"`
	// NextStart 为下次开始时间，没有时为空
	NextStart *time.Time `json:"nextStart"`
	// Matched 为当前匹配到的站点
	Matched []MaintenanceSite `json:"matched"`
}

// maintHostPattern 限制后端主机名的写法（IP 地址另行解析）。
var maintHostPattern = regexp.MustCompile(`^[\p{L}\p{N}_]([\p{L}\p{N}_.-]*[\p{L}\p{N}_])?$`)

// maintHost 是一个后端地址，port 为空时匹配全部端口。
type maintHost struct{ host, port string }

func (m maintHost) String() string {
	if m.port == "" {
		return m.host
	}
	return net.JoinHostPort(m.host, m.port)
}

func (m maintHost) match(host, port string) bool {
	return m.host == host && (m.port == "" || m.port == port)
}

// canonicalHost 统一主机写法：IP 取标准写法（IPv4 映射地址还原为 IPv4），主机名转为小写并去掉末尾的点。
func canonicalHost(h string) string {
	if a, err := netip.ParseAddr(h); err == nil {
		return a.Unmap().String()
	}
	return strings.TrimSuffix(strings.ToLower(h), ".")
}

// urlHostPort 返回地址的主机与端口，省略端口时按协议取默认值。
func urlHostPort(u *url.URL) (host, port string) {
	port = u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}
	return canonicalHost(u.Hostname()), port
}

// parseMaintHost 解析维护计划中的后端地址：IP、主机名、二者加端口，或直接粘贴的 http(s):// 后端地址。
func parseMaintHost(s string) (maintHost, error) {
	s = strings.TrimSpace(s)
	bad := fmt.Errorf("后端地址 %q 需为 IP 或主机名，可加端口，例如 192.168.1.10 或 192.168.1.10:8080", s)
	if strings.Contains(s, "://") {
		u, err := url.Parse(s)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
			return maintHost{}, bad
		}
		host, port := urlHostPort(u)
		s = net.JoinHostPort(host, port)
	}
	if a, err := netip.ParseAddr(strings.TrimSuffix(strings.TrimPrefix(s, "["), "]")); err == nil {
		return maintHost{host: a.Unmap().String()}, nil
	}
	m := maintHost{host: s}
	if strings.Contains(s, ":") {
		host, port, err := net.SplitHostPort(s)
		n, perr := strconv.Atoi(port)
		if err != nil || perr != nil || n < 1 || n > 65535 {
			return maintHost{}, bad
		}
		m = maintHost{host: host, port: strconv.Itoa(n)}
	}
	m.host = canonicalHost(m.host)
	if _, err := netip.ParseAddr(m.host); err != nil && (len(m.host) > 253 || !maintHostPattern.MatchString(m.host)) {
		return maintHost{}, bad
	}
	return m, nil
}

// schedule 返回计划的维护时段。
func (p *Maintenance) schedule() maintwin.Schedule {
	return maintwin.Schedule{Kind: p.Kind, Start: p.Start, End: p.End, Duration: p.Duration, Days: p.Days}
}

// Validate 校验并规范化维护计划。引用的站点是否存在由 checkMaintenanceLocked 处理。
func (p *Maintenance) Validate() error {
	p.Name = strings.TrimSpace(p.Name)
	p.Remark = strings.TrimSpace(p.Remark)
	if p.Name == "" {
		return errors.New("名称不能为空")
	}
	if utf8.RuneCountInString(p.Name) > maxMaintenanceName {
		return fmt.Errorf("名称不能超过 %d 个字符", maxMaintenanceName)
	}
	if utf8.RuneCountInString(p.Remark) > maxMaintenanceNote {
		return fmt.Errorf("备注不能超过 %d 个字符", maxMaintenanceNote)
	}
	p.Sites = uniqueList(p.Sites)
	if len(p.Sites) > maxMaintenanceSites {
		return fmt.Errorf("一条维护计划最多选择 %d 个站点", maxMaintenanceSites)
	}
	var hosts []string
	for _, b := range uniqueList(p.Backends) {
		h, err := parseMaintHost(b)
		if err != nil {
			return err
		}
		hosts = append(hosts, h.String())
	}
	p.Backends = uniqueList(hosts)
	if len(p.Backends) > maxMaintenanceHosts {
		return fmt.Errorf("一条维护计划最多填写 %d 个后端地址", maxMaintenanceHosts)
	}
	// 接口输出空列表而不是 null
	if p.Sites == nil {
		p.Sites = []string{}
	}
	if p.Backends == nil {
		p.Backends = []string{}
	}
	sc := p.schedule()
	if err := sc.Normalize(); err != nil {
		return err
	}
	p.Start, p.End, p.Duration, p.Days = sc.Start, sc.End, sc.Duration, sc.Days
	return nil
}

// maintPlan 是编译后的维护计划。
type maintPlan struct {
	sched maintwin.Schedule
	sites map[string]bool
	hosts []maintHost
	force bool
}

// maintSpan 是一次维护的起止时间。
type maintSpan struct{ from, to time.Time }

// maintStore 保存启用的维护计划，供全部站点在处理请求时查询；计划修改后整体替换。nil 表示没有计划。
type maintStore struct {
	plans atomic.Pointer[[]maintPlan]
	// force 表示有计划开启了 Force，没有时请求路径上只多一次原子读
	force atomic.Bool
	// now 供测试替换时间，nil 时为 time.Now
	now func() time.Time
}

// set 替换维护计划。配置文件可能被手工编辑：无效的后端地址忽略，无效的时段永不生效。
func (s *maintStore) set(list []Maintenance) {
	plans := []maintPlan{}
	force := false
	for i := range list {
		p := &list[i]
		if !p.Enable {
			continue
		}
		mp := maintPlan{sched: p.schedule(), sites: map[string]bool{}, force: p.Force}
		mp.sched.Days = slices.Clone(p.Days)
		for _, k := range p.Sites {
			mp.sites[k] = true
		}
		for _, b := range p.Backends {
			if h, err := parseMaintHost(b); err == nil {
				mp.hosts = append(mp.hosts, h)
			}
		}
		force = force || p.Force
		plans = append(plans, mp)
	}
	s.plans.Store(&plans)
	s.force.Store(force)
}

// match 返回当前覆盖该站点或后端的维护时段，有多个时取结束最晚的，没有时返回 nil。
// host 为空时只按站点匹配；forceOnly 为 true 时只看开启了 Force 的计划。
func (s *maintStore) match(site, host, port string, forceOnly bool) *maintSpan {
	if s == nil || (forceOnly && !s.force.Load()) {
		return nil
	}
	plans := s.plans.Load()
	if plans == nil || len(*plans) == 0 {
		return nil
	}
	now := time.Now()
	if s.now != nil {
		now = s.now()
	}
	var out *maintSpan
	for i := range *plans {
		p := &(*plans)[i]
		if forceOnly && !p.force {
			continue
		}
		if !p.sites[site] && (host == "" || !slices.ContainsFunc(p.hosts, func(h maintHost) bool { return h.match(host, port) })) {
			continue
		}
		if from, to, ok := p.sched.Active(now, time.Local); ok && (out == nil || to.After(out.to)) {
			out = &maintSpan{from: from, to: to}
		}
	}
	return out
}

// maintained 返回后端 u 当前所处的维护时段，不在维护中时返回 nil。
func (p *pool) maintained(u *upstream) *maintSpan {
	if p.maint == nil || u == nil {
		return nil
	}
	host, port := urlHostPort(u.url)
	return p.maint.match(p.siteRef, host, port, false)
}

// forced 返回要求一律显示维护页的维护时段，后端 u 可以正常使用时返回 nil。
func (p *pool) forced(u *upstream) *maintSpan {
	if p.maint == nil || !p.maint.force.Load() {
		return nil
	}
	host, port := urlHostPort(u.url)
	return p.maint.match(p.siteRef, host, port, true)
}

// unforced 在维护计划没有要求一律显示维护页的后端中选一个：优先可用的非备用后端，其次可用的备用后端，
// 都不可用时仍尝试其余后端；没有这样的后端时返回 nil。
func (p *pool) unforced() *upstream {
	now := time.Now()
	var primary, backup, rest []*upstream
	for _, u := range p.ups {
		switch {
		case p.forced(u) != nil:
		case !u.usable(now):
			rest = append(rest, u)
		case u.backup:
			backup = append(backup, u)
		default:
			primary = append(primary, u)
		}
	}
	for _, c := range [][]*upstream{primary, backup, rest} {
		if len(c) > 0 {
			return weightedIndex(c, rand.Uint64())
		}
	}
	return nil
}

// serveForcedMaintenance 处理开启了 Force 的维护计划：站点本身在计划中时直接返回维护页（任何类型的站点都适用）；
// 只有后端在计划中时跳过响应缓存交给反向代理，由它按实际选中的后端决定。返回 true 表示已处理。
func (h *siteHandler) serveForcedMaintenance(w http.ResponseWriter, r *http.Request) bool {
	if h.auth == nil || h.auth.maint == nil || !h.auth.maint.force.Load() {
		return false
	}
	if span := h.auth.maint.match(h.site.scope, "", "", true); span != nil {
		h.writeMaintenance(w, r, span)
		return true
	}
	if h.uncached == nil {
		return false
	}
	for _, p := range h.pools() {
		if slices.ContainsFunc(p.ups, func(u *upstream) bool { return p.forced(u) != nil }) {
			h.uncached.ServeHTTP(w, r)
			return true
		}
	}
	return false
}

// writeMaintenance 返回维护页：503 加 Retry-After（到维护结束的秒数），浏览器看到起止时间，样式沿用站点的错误页设置。
func (h *siteHandler) writeMaintenance(w http.ResponseWriter, r *http.Request, span *maintSpan) {
	if a, ok := r.Context().Value(ctxKeyActiveReq{}).(*activeReq); ok {
		a.maint.Store(true)
	}
	now := time.Now()
	if h.auth != nil && h.auth.maint != nil && h.auth.maint.now != nil {
		now = h.auth.maint.now()
	}
	wait := int64(span.to.Sub(now)/time.Second) + 1
	w.Header().Set("Retry-After", strconv.FormatInt(max(wait, 1), 10))
	h.errPage.write(w, r, maintenanceProblem(span))
}

// maintenanceProblem 返回维护页的内容，时间按实例时区显示并注明与 UTC 的偏移。
func maintenanceProblem(span *maintSpan) webpage.Problem {
	const layout = "2006-01-02 15:04"
	from, to := span.from.In(time.Local), span.to.In(time.Local)
	return webpage.Problem{Code: http.StatusServiceUnavailable, Maintenance: true, Title: "站点正在维护",
		Detail: fmt.Sprintf("计划维护时间：%s 至 %s（%s）。维护完成后即可恢复访问，请稍后再来。", from.Format(layout), to.Format(layout), to.Format("UTC-07:00"))}
}

// siteBackends 返回站点实际会用到的全部后端：站点后端、分路径规则与按用户分流的后端。
func siteBackends(s *Site) []string {
	var out []string
	if s.Type == TypeClose {
		return nil
	}
	if s.Type == TypeProxy {
		out = append(out, s.Targets...)
	}
	if s.Type == TypeProxy || s.Type == TypeStatic {
		for _, l := range s.Locations {
			if l.Deny == "" {
				out = append(out, l.Targets...)
			}
		}
	}
	for _, u := range s.UserRoutes {
		out = append(out, u.Targets...)
	}
	return out
}

// maintenanceSitesLocked 返回计划当前匹配到的站点。
func (m *Module) maintenanceSitesLocked(p *Maintenance) []MaintenanceSite {
	var hosts []maintHost
	for _, b := range p.Backends {
		if h, err := parseMaintHost(b); err == nil {
			hosts = append(hosts, h)
		}
	}
	uses := func(s *Site) bool {
		if len(hosts) == 0 {
			return false
		}
		return slices.ContainsFunc(siteBackends(s), func(t string) bool {
			spec, err := parseUpstream(t)
			if err != nil {
				return false
			}
			host, port := urlHostPort(spec.URL)
			return slices.ContainsFunc(hosts, func(h maintHost) bool { return h.match(host, port) })
		})
	}
	out := []MaintenanceSite{}
	for i := range m.cfg.Listeners {
		l := &m.cfg.Listeners[i]
		for j := range l.Sites {
			s := &l.Sites[j]
			if slices.Contains(p.Sites, l.Key+"/"+s.Key) || uses(s) {
				out = append(out, MaintenanceSite{Listener: l.Key, Site: s.Key, Label: listenerSiteLabel(l, s)})
			}
		}
		if slices.Contains(p.Sites, l.Key+"/default") || uses(&l.Default) {
			out = append(out, MaintenanceSite{Listener: l.Key, Site: "default", Label: defaultSiteLabel(l, defaultSiteMarker)})
		}
	}
	return out
}

func (m *Module) viewMaintenanceLocked(p *Maintenance) any {
	v := MaintenanceView{Maintenance: *p, Matched: m.maintenanceSitesLocked(p)}
	if !p.Enable {
		return v
	}
	now, sc := time.Now(), p.schedule()
	if _, to, ok := sc.Active(now, time.Local); ok {
		to = to.In(time.Local)
		v.Active, v.Until = true, &to
	}
	if t := sc.NextStart(now, time.Local); !t.IsZero() {
		t = t.In(time.Local)
		v.NextStart = &t
	}
	return v
}

// siteRefsLocked 返回全部站点的标识“监听key/站点key”。
func (m *Module) siteRefsLocked() map[string]bool {
	out := map[string]bool{}
	for i := range m.cfg.Listeners {
		l := &m.cfg.Listeners[i]
		out[l.Key+"/default"] = true
		for j := range l.Sites {
			out[l.Key+"/"+l.Sites[j].Key] = true
		}
	}
	return out
}

// checkMaintenanceLocked 去掉已不存在的站点，并要求至少有一个站点或后端地址。
func (m *Module) checkMaintenanceLocked(p *Maintenance) error {
	known := m.siteRefsLocked()
	p.Sites = slices.DeleteFunc(p.Sites, func(k string) bool { return !known[k] })
	if len(p.Sites) == 0 && len(p.Backends) == 0 {
		return errors.New("请至少选择一个站点或填写一个后端地址")
	}
	return nil
}

// pruneMaintSitesLocked 移除维护计划中已删除的站点：站点 key 可能被之后新建的站点复用，留着引用会让新站点意外进入维护。
// 有改动时换成新的切片，调用方可以保留旧切片用于回滚。
func (m *Module) pruneMaintSitesLocked() {
	if len(m.cfg.Maintenance) == 0 {
		return
	}
	known := m.siteRefsLocked()
	m.rewriteMaintSitesLocked(func(k string) string {
		if known[k] {
			return k
		}
		return ""
	})
}

// renameMaintSitesLocked 在站点移到其他监听后改写维护计划中的引用，renamed 把旧标识映射到新标识。
func (m *Module) renameMaintSitesLocked(renamed map[string]string) {
	if len(renamed) == 0 {
		return
	}
	m.rewriteMaintSitesLocked(func(k string) string {
		if to, ok := renamed[k]; ok {
			return to
		}
		return k
	})
}

// rewriteMaintSitesLocked 用 fn 改写维护计划中的站点标识，返回空串表示移除；没有变化时不动原切片。
func (m *Module) rewriteMaintSitesLocked(fn func(string) string) {
	var next []Maintenance
	for i := range m.cfg.Maintenance {
		old := m.cfg.Maintenance[i].Sites
		sites := make([]string, 0, len(old))
		for _, k := range old {
			if k = fn(k); k != "" {
				sites = append(sites, k)
			}
		}
		if slices.Equal(old, sites) {
			continue
		}
		if next == nil {
			next = slices.Clone(m.cfg.Maintenance)
		}
		next[i].Sites = sites
	}
	if next != nil {
		m.cfg.Maintenance = next
	}
}

// registerMaintenance 注册维护计划接口。计划保存后由 saveLocked 更新运行中的计划，不重启监听。
func (m *Module) registerMaintenance(r module.Router) {
	plans := &crud.Collection[Maintenance]{
		Mu:       &m.mu,
		Items:    &m.cfg.Maintenance,
		Save:     m.saveLocked,
		Key:      func(p *Maintenance) *string { return &p.Key },
		Enabled:  func(p *Maintenance) *bool { return &p.Enable },
		Validate: func(p *Maintenance) error { return p.Validate() },
		Check:    m.checkMaintenanceLocked,
		View:     m.viewMaintenanceLocked,
		Max:      maxMaintenance,
	}
	plans.Register(r, "/maintenance")
}
