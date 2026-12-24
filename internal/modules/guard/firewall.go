package guard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/demo"
	"github.com/wangwanjie/gately/internal/nftbin"

	"github.com/wangwanjie/gately/internal/banlist"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/openports"
	"github.com/wangwanjie/gately/internal/trustsrc"
)

// tableName 是 Gately 在 nftables 中使用的表（inet 族，同时处理 IPv4 与 IPv6）
const tableName = "gately"

// 防火墙不可用的原因代码，由前端翻译
const (
	ReasonDisabled   = "disabled"
	ReasonOS         = "os"
	ReasonMissing    = "missing"
	ReasonPermission = "permission"
	ReasonError      = "error"
	// ReasonUnsupported 表示内核没有 nf_tables（如群晖 DSM），补装软件包也无法解决，不再重试
	ReasonUnsupported = "unsupported"
)

// 防火墙轮询参数，可在测试中调整
var (
	pollInterval = 10 * time.Second
	// strictGrace 为 IPv6 严格模式在规则写入后延迟启用的时间，等待各服务开始监听、开放端口同步完成
	strictGrace = 15 * time.Second
	// retryEvery 表示规则写入失败后每隔几次轮询重试一次
	retryEvery = 6
	nftTimeout = 15 * time.Second
)

// nftCandidates 是 PATH 之外查找 nft 的位置：以服务方式运行时 PATH 里常常没有 sbin 目录
var nftCandidates = []string{"/usr/sbin/nft", "/sbin/nft", "/usr/bin/nft"}

// FirewallStatus 是防火墙同步状态。
type FirewallStatus struct {
	// Enabled 为设置中是否开启同步
	Enabled bool `json:"enabled"`
	// Active 为规则是否已写入系统防火墙
	Active bool `json:"active"`
	// Reason 为不可用原因代码，Error 为具体错误
	Reason  string `json:"reason,omitempty"`
	Error   string `json:"error,omitempty"`
	Version string `json:"version,omitempty"`
	// Backend 为写入规则使用的防火墙：nftables，或内核没有 nf_tables 时的 iptables（legacy + ipset）
	Backend string `json:"backend,omitempty"`
	// Dropped 为各类规则丢弃的数据包数：ban（封禁表）、deny（网段与永久封禁）；
	// 旧版本由内核直接封禁诱饵端口与扫描来源时还有 trap、scan，升级后保留累计值
	Dropped map[string]uint64 `json:"dropped"`
	// Hits 为诱饵端口与扫描检测经 Gately 完成握手确认的连接数
	Hits map[string]uint64 `json:"hits"`
	// Redirect 为诱饵端口与扫描检测的重定向规则是否已写入：为 false 且规则已生效时，内核不支持重定向，
	// 诱饵端口改由 Gately 直接监听，扫描检测不可用
	Redirect bool `json:"redirect"`
	// OpenPorts 为扫描检测视为开放的端口数
	OpenPorts int `json:"openPorts"`
	// TrapPorts 为实际生效的诱饵端口，TrapSkipped 为因正在监听而排除的诱饵端口
	TrapPorts   string    `json:"trapPorts"`
	TrapSkipped []int     `json:"trapSkipped"`
	CheckedAt   time.Time `json:"checkedAt,omitzero"`
}

// 防火墙后端
const (
	BackendNFT = "nftables"
	BackendIPT = "iptables"
)

// firewall 把封禁表同步到 nftables；内核没有 nf_tables 时改用 iptables（legacy）+ ipset，见 firewall_ipt.go。
type firewall struct {
	log *logbuf.Logger
	// run 执行 nft 命令，可在测试中替换
	run func(ctx context.Context, stdin string, args ...string) (string, error)

	mu     sync.Mutex
	cfg    Settings
	status FirewallStatus
	nft    string
	// verBin 是 status.Version 对应的 nft 命令（镜像自带的旧版崩溃后会换成新版）
	verBin string
	// ipt 不为 nil 时使用 iptables（legacy）+ ipset 写入规则
	ipt *iptBackend
	// iptClamp 为最近一次提示过的扫描阈值截断，相同时不重复提示
	iptClamp int
	// members 为已写入 ban4 / ban6 的键及其解封时间
	members map[string]time.Time
	// capped 为 iptables 后端中剩余时间超过 ipset 上限、按上限写入的键及其在内核中的到期时间
	capped map[string]time.Time
	// resync 表示 iptables 后端的增量写入失败，内核中的规则可能与封禁表不一致，下一次轮询完整重写
	resync bool
	// allowRetry 表示白名单域名的地址写入放行集合失败，下一次轮询重试
	allowRetry bool
	// denyText 为最近一次写入 deny4 / deny6 的内容，内容不变时不重写
	denyText string
	// open / trap 为最近一次写入的开放端口与诱饵端口
	open, trap string
	// strictReady 表示 IPv6 严格模式已经就绪：规则刚写入时监听端口可能还没有全部开始监听，
	// 立即启用会把访问这些端口的正常访客封掉，所以要等 strictAt 之后的轮询确认端口同步过再启用
	strictReady bool
	strictAt    time.Time
	// seen 为各端口最近一次读到正在监听的时间。端口短暂停止监听（frps 重连、托管进程或监听器重启）时
	// 在 portGrace 内仍视为开放，避免恰好落在停机窗口的轮询把它移出开放端口集合，让重连的正常访客被严格模式封禁
	seen map[int]time.Time
	// dynWarned 为最近一次提示过的「使用随机端口的模块」，内容不变时不重复提示
	dynWarned string
	// dirty 表示封禁表有变化，等待轮询协程对账写入
	dirty bool
	// importFn 接收握手确认后应封禁的来源（诱饵端口或扫描检测），写入封禁表
	importFn func(source string, addrs []netip.Addr, ports portHits)
	// onActive 在轮询协程中发现规则生效状态或重定向是否可用发生变化（重试成功或重写失败）时调用，调用时不持有 f.mu
	onActive func()
	// onPorts 在轮询协程刷新端口之后调用（模块登记的端口变化或定时轮询，规则是否生效都调用），调用时不持有 f.mu；
	// 用户态诱饵端口据此跟随端口变化重新计算
	onPorts func()
	// hs 为接收诱饵端口与可疑来源重定向连接的用户态监听（见 handshake.go），诱饵端口或扫描检测开启时创建
	hs *hsListener
	// redirOK 表示重定向规则已写入内核（nftables 需要 Linux 5.2 起支持 inet 族的 nat，iptables 需要 nat 表的 REDIRECT 目标）
	redirOK bool
	// redirWarned 为最近一次提示过的「内核不支持重定向」错误，相同时不重复提示
	redirWarned string
	// scans 为可疑来源一分钟内完成握手的未开放端口连接计数
	scans map[string]*scanCount
	// pending 与 pendingPorts 为待写入封禁表的握手命中，pendingTimer 到时后批量写入
	pending      map[string][]netip.Addr
	pendingPorts portHits
	pendingTimer *time.Timer
	// own 为模块自己监听的端口（防火墙不可用时的用户态诱饵端口），不算作开放端口，也不从诱饵端口中排除
	own map[int]bool
	// local 为本机网卡所在的 IPv6 网段，忽略内网地址时加入白名单
	local []netip.Prefix
	// trusted 为模块登记、当前仍然有效的可信来源（见 trustsrc），诱饵端口与扫描检测不统计；
	// trustText 为最近一次写入的内容，不变时不重写放行集合
	trusted   []netip.Prefix
	trustText string
	// trustLapsed 为过了期限后发现连接已断开、就此失效的登记（见 effectiveTrusted）
	trustLapsed map[trustKey]bool
	// lastErr 为最近一次记录到日志的写入错误，重试时相同的错误不重复记录
	lastErr string
	// baseDropped / baseHits 为之前的表（保存设置、外部清除或停止时被删除重建）累计的计数。
	// 内核计数器随表一起归零，界面显示的是基数与当前表计数之和
	baseDropped, baseHits map[string]uint64

	kick   chan struct{}
	cancel context.CancelFunc
	done   chan struct{}
}

func newFirewall(log *logbuf.Logger) *firewall {
	f := &firewall{log: log, members: map[string]time.Time{}, capped: map[string]time.Time{}, baseDropped: map[string]uint64{}, baseHits: map[string]uint64{}, kick: make(chan struct{}, 1)}
	f.run = f.execNFT
	return f
}

// findNFT 查找 nft 可执行文件，返回路径或不可用原因。
func findNFT() (string, string) {
	if runtime.GOOS != "linux" {
		return "", ReasonOS
	}
	if p, err := exec.LookPath("nft"); err == nil {
		return p, ""
	}
	for _, p := range nftCandidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, ""
		}
	}
	return "", ReasonMissing
}

func (f *firewall) execNFT(ctx context.Context, stdin string, args ...string) (string, error) {
	// 演示模式下不执行任何外部命令
	if err := demo.Check(); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, nftTimeout)
	defer cancel()
	out, errOut, err := nftbin.Run(ctx, stdin, f.nft, args...)
	if err != nil {
		msg := strings.TrimSpace(errOut)
		if msg == "" {
			msg = err.Error()
		}
		return out, errors.New(msg)
	}
	return out, nil
}

// refreshVersionLocked 读取 nft 版本：首次读取或实际使用的 nft 因崩溃换成镜像里的新版后重新读取。调用方持有 f.mu。
func (f *firewall) refreshVersionLocked(ctx context.Context) {
	if f.ipt != nil || f.nft == "" {
		return
	}
	bin := nftbin.Resolve(f.nft)
	if f.status.Version != "" && f.verBin == bin {
		return
	}
	if f.verBin != "" && f.verBin != bin {
		f.log.Infof("%s 读取宿主机较新版本 nft 写入的集合时崩溃，已改用 %s", f.nft, bin)
	}
	if out, err := f.run(ctx, "", "--version"); err == nil {
		f.status.Version = strings.TrimSpace(out)
		f.verBin = bin
	}
}

// classify 把 nft 的错误归类为不可用原因。
func classify(err error) string {
	msg := err.Error()
	if strings.Contains(msg, "Operation not permitted") || strings.Contains(msg, "Permission denied") {
		return ReasonPermission
	}
	return ReasonError
}

// kernelUnsupported 判断 nft 基础查询的错误是否表示内核没有 nf_tables：
// 内核未编入 nf_tables 时 netlink 请求返回 EINVAL（Invalid argument），
// 连 nfnetlink 也没有时返回 EPROTONOSUPPORT / EAFNOSUPPORT / EOPNOTSUPP。
func kernelUnsupported(msg string) bool {
	low := strings.ToLower(msg)
	for _, s := range []string{"invalid argument", "protocol not supported", "address family not supported", "operation not supported"} {
		if strings.Contains(low, s) {
			return true
		}
	}
	return false
}

// probeKernelLocked 在写入规则失败后执行最基础的 nft list tables，区分「内核不支持 nf_tables」与规则本身的问题。
// 规则脚本出错（如缺少某个集合类型的模块）时基础查询仍能成功，只有查询本身也失败才认为内核不支持。调用方持有 f.mu。
func (f *firewall) probeKernelLocked(ctx context.Context) string {
	_, err := f.run(ctx, "", "list", "tables")
	if err == nil {
		return ReasonError
	}
	if r := classify(err); r == ReasonPermission {
		return r
	}
	if kernelUnsupported(err.Error()) {
		return ReasonUnsupported
	}
	return ReasonError
}

// start 按设置写入规则并开始轮询；importFn 接收内核规则直接封禁的地址，onActive 见 firewall.onActive。
func (f *firewall) start(ctx context.Context, s Settings, local []netip.Prefix, importFn func(string, []netip.Addr, portHits), onActive func()) {
	f.mu.Lock()
	f.importFn, f.onActive, f.local = importFn, onActive, local
	f.mu.Unlock()
	f.apply(ctx, s)
	lctx, cancel := context.WithCancel(ctx)
	f.mu.Lock()
	f.cancel = cancel
	f.done = make(chan struct{})
	done := f.done
	f.mu.Unlock()
	go func() {
		defer close(done)
		f.loop(lctx)
	}()
}

// stop 停止轮询并删除 Gately 的表。
func (f *firewall) stop() {
	f.mu.Lock()
	cancel, done := f.cancel, f.done
	f.cancel, f.done = nil, nil
	f.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.status.Active {
		// 删除表前保留计数，模块重新启动后继续累加
		f.keepCountsLocked(context.Background())
		if err := f.removeLocked(context.Background()); err != nil {
			f.log.Warnf("删除防火墙规则失败: %v", err)
		} else {
			f.log.Infof("已移除防火墙规则")
		}
	}
	f.status.Active = false
	f.members, f.capped = map[string]time.Time{}, map[string]time.Time{}
	f.dirty = false
	// 重新启动后各服务要重新开始监听，严格模式需要再等一轮端口同步
	f.strictReady, f.strictAt = false, time.Time{}
	f.redirOK, f.scans = false, nil
	hs := f.hs
	f.hs = nil
	if f.pendingTimer != nil {
		f.pendingTimer.Stop()
		f.pending, f.pendingPorts, f.pendingTimer = nil, nil, nil
	}
	if hs != nil {
		hs.stop()
		// 接受连接的协程回调时要获取 f.mu，释放后再等待它们退出
		f.mu.Unlock()
		hs.wait()
		f.mu.Lock()
	}
}

// kernelTrap 判断诱饵端口与扫描检测是否由防火墙规则（重定向到 Gately 确认握手）处理：规则已生效且重定向可用。
func (f *firewall) kernelTrap() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.kernelTrapLocked()
}

func (f *firewall) kernelTrapLocked() bool {
	return f.status.Active && f.redirOK
}

// setOwnPorts 登记模块自己监听的端口（用户态诱饵端口），读取监听端口时排除它们。
func (f *firewall) setOwnPorts(ports []int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.own = map[int]bool{}
	for _, p := range ports {
		f.own[p] = true
	}
}

// stopHandshakeLocked 关闭接收重定向连接的监听（规则不再生效时调用），不等待协程退出。调用方持有 f.mu。
func (f *firewall) stopHandshakeLocked() {
	if f.hs != nil {
		f.hs.stop()
		f.hs = nil
	}
}

// warnRedirLocked 提示内核不支持重定向规则，同一错误只提示一次。调用方持有 f.mu。
func (f *firewall) warnRedirLocked(err error) {
	if f.redirWarned == err.Error() {
		return
	}
	f.redirWarned = err.Error()
	f.log.Warnf("当前内核不支持把诱饵端口与可疑来源的连接重定向给 Gately 确认握手（nftables 需要 Linux 5.2 及以上，iptables 需要 nat 表的 REDIRECT 目标），诱饵端口改由 Gately 直接监听，端口扫描检测不可用: %v", err)
}

// ensureHandshakeLocked 按设置启停接收重定向连接的监听，返回写入规则使用的端口（不需要或监听失败时为零值）。调用方持有 f.mu。
func (f *firewall) ensureHandshakeLocked(s Settings) redirPorts {
	if !s.Trap.Enable && !s.Scan.Enable {
		f.stopHandshakeLocked()
		return redirPorts{}
	}
	if f.hs == nil {
		hs, err := startHandshake(f.onHandshake)
		if err != nil {
			f.log.Errorf("诱饵端口与扫描检测无法监听确认握手的端口: %v", err)
			return redirPorts{}
		}
		f.hs = hs
	}
	return f.hs.ports
}

// snapshot 返回当前状态。
func (f *firewall) snapshot() FirewallStatus {
	f.mu.Lock()
	defer f.mu.Unlock()
	st := f.status
	st.Dropped = cloneCounts(st.Dropped)
	st.Hits = cloneCounts(st.Hits)
	st.TrapSkipped = append([]int{}, st.TrapSkipped...)
	return st
}

func cloneCounts(m map[string]uint64) map[string]uint64 {
	out := make(map[string]uint64, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// active 判断规则是否已生效。
func (f *firewall) active() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status.Active
}

// change 标记封禁表有变化，由轮询协程与封禁表对账后写入。
// 对账只看封禁表的当前内容，不依赖变化通知的顺序，并发的封禁与解封不会让规则与封禁表不一致。
func (f *firewall) change(banlist.Change) {
	f.mu.Lock()
	if !f.status.Active {
		f.mu.Unlock()
		return
	}
	f.dirty = true
	f.mu.Unlock()
	select {
	case f.kick <- struct{}{}:
	default:
	}
}

// apply 按设置重建整张表并写入当前全部封禁，设置变更或规则被外部清除时调用。
func (f *firewall) apply(ctx context.Context, s Settings) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.applyLocked(ctx, s)
}

func (f *firewall) applyLocked(ctx context.Context, s Settings) {
	f.cfg = s
	f.redirOK = false
	f.status.Redirect = false
	strict := s.Scan.Enable && s.Scan.IPv6Strict
	switch {
	case !strict:
		f.strictReady, f.strictAt = false, time.Time{}
	case !f.strictReady && f.strictAt.IsZero():
		f.strictAt = time.Now().Add(strictGrace)
	}
	wasActive := f.status.Active
	version := f.status.Version
	// 重建会删除旧表，先把旧表的计数并入基数，保存设置后计数不清零
	f.keepCountsLocked(ctx)
	f.status = FirewallStatus{Enabled: s.Firewall, Version: version, Dropped: cloneCounts(f.baseDropped), Hits: cloneCounts(f.baseHits), TrapSkipped: []int{}}
	f.dirty, f.resync = false, false
	f.members, f.capped = map[string]time.Time{}, map[string]time.Time{}
	if !s.Firewall {
		f.stopHandshakeLocked()
		if wasActive {
			if err := f.removeLocked(ctx); err != nil {
				f.log.Warnf("删除防火墙规则失败: %v", err)
			}
			f.log.Infof("已关闭防火墙同步，规则已移除")
		}
		f.status.Reason = ReasonDisabled
		return
	}
	if f.nft == "" && f.ipt == nil {
		path, reason := findNFT()
		switch {
		case path != "":
			f.nft = path
			f.status.Version = ""
		case reason == ReasonMissing:
			// 没有 nft 命令时改用 iptables（legacy）+ ipset
			if ipt := findIPTFn(); ipt != nil {
				f.ipt = ipt
				f.status.Version = ipt.version
			}
		}
		if f.nft == "" && f.ipt == nil {
			f.status.Reason = reason
			f.stopHandshakeLocked()
			return
		}
	}
	if f.ipt != nil {
		f.status.Backend = BackendIPT
		f.status.Version = f.ipt.version
	} else {
		f.status.Backend = BackendNFT
	}
	f.refreshVersionLocked(ctx)
	listening, lerr := f.listeningLocked()
	open, trap, skipped := portSets(s, listening)
	f.warnDynamicLocked(s)
	entries := banlist.Default.List()
	// 严格模式就绪之前按普通的阈值检测处理
	ss := s
	// 读不到监听端口时开放端口集合不完整，严格模式会把所有端口当成未开放，必须退回阈值检测
	ss.Scan.IPv6Strict = strict && f.strictReady && lerr == nil
	var members, capped map[string]time.Time
	var deny string
	var err error
	rp := f.ensureHandshakeLocked(s)
	redir := rp.ok()
	if f.ipt != nil {
		f.warnClampLocked(ss)
		plan := f.iptPlanLocked(entries, open, trap)
		plan.redir = rp
		members, capped, err = f.ipt.rebuild(ctx, ss, plan, entries, time.Now())
		deny = iptDenyText(entries)
		if err == nil && rp.ok() && f.ipt.redirErr != nil {
			redir = false
			f.warnRedirLocked(f.ipt.redirErr)
		}
	} else {
		allow := f.allowLocked()
		var script string
		script, members, deny = buildScriptWith(rp, ss, allow, entries, open, trap, time.Now())
		_, err = f.run(ctx, script, "-f", "-")
		if err != nil && rp.ok() {
			// 内核不支持 inet 族的 nat（Linux 5.2 之前）或缺少重定向模块时，不写重定向规则，其余规则照常写入。
			// 每次重写都先按重定向尝试：第一次失败可能只是偶发错误（锁冲突等），不能因此永久关闭
			script2, members2, deny2 := buildScriptWith(redirPorts{}, ss, allow, entries, open, trap, time.Now())
			if _, err2 := f.run(ctx, script2, "-f", "-"); err2 == nil {
				f.warnRedirLocked(err)
				members, deny, err, redir = members2, deny2, nil, false
			}
		}
	}
	// 写入时镜像自带的旧版 nft 可能崩溃并改用了新版，重新读取版本
	if f.ipt == nil && f.verBin != "" && f.verBin != nftbin.Resolve(f.nft) {
		f.refreshVersionLocked(ctx)
	}
	if err != nil {
		if f.ipt != nil {
			// iptables 按地址族分步写入，不是原子的：中途失败时已写入的部分（例如 IPv4 的链、跳转与网段封禁）
			// 会留在内核中，而规则未生效时停止或关闭同步都不会删除，这里尽力清理一次
			if rerr := f.ipt.remove(ctx); rerr != nil {
				f.log.Debugf("清理未写完的防火墙规则失败: %v", rerr)
			}
		}
		reason := classify(err)
		if reason == ReasonError && f.ipt == nil {
			reason = f.probeKernelLocked(ctx)
			if reason == ReasonUnsupported {
				// 内核没有 nf_tables 时改用 iptables（legacy）+ ipset 重新写入
				if ipt := findIPTFn(); ipt != nil {
					f.log.Infof("当前系统内核不支持 nftables，改用 iptables（legacy）与 ipset 写入防火墙规则")
					f.nft, f.ipt = "", ipt
					f.status.Version = ipt.version
					f.applyLocked(ctx, s)
					return
				}
			}
		}
		f.status.Reason = reason
		f.status.Error = err.Error()
		// 日志去重的键：内核不支持时只记一次，不随错误文本变化重复记录
		key := err.Error()
		if reason == ReasonUnsupported {
			key = ReasonUnsupported
		}
		if f.lastErr != key {
			f.lastErr = key
			if reason == ReasonUnsupported {
				f.log.Warnf("当前系统内核不支持 nftables（没有 nf_tables），也没有可用的 iptables（legacy）与 ipset，无法同步到系统防火墙，不再重试；封禁只对 Gately 自身的服务生效，诱饵端口改由 Gately 监听。Docker 部署请更新到最新镜像，直接安装请安装 ipset 与 iptables（legacy）后保存一次设置。错误: %v", err)
			} else {
				f.log.Errorf("写入防火墙规则失败: %v", err)
			}
		}
		return
	}
	f.lastErr = ""
	f.status.Active = true
	f.redirOK = redir
	f.status.Redirect = redir
	if redir {
		f.redirWarned = ""
	}
	f.status.OpenPorts = countPorts(open)
	f.status.TrapPorts = formatPorts(trap)
	f.status.TrapSkipped = skipped
	f.members = members
	if capped != nil {
		f.capped = capped
	}
	f.denyText = deny
	f.open, f.trap = formatPorts(open), formatPorts(trap)
	if !wasActive {
		if f.ipt != nil {
			f.log.Infof("防火墙规则已写入 iptables（mangle 表 GATELY_* 链与 ipset 集合，%d 条封禁）", len(entries))
		} else {
			f.log.Infof("防火墙规则已写入 nftables（表 inet %s，%d 条封禁）", tableName, len(entries))
		}
	}
}

// portGrace 为端口停止监听后仍视为开放的时间。frps 重连、监听器重启、被封禁的 frpc 掉线后重新登录都会让端口空档一段时间，
// 期间家里的客户端重试连接这些端口不应被当成端口扫描；端口只在最近监听过时才享受宽限，对扫描检测的削弱很有限
const portGrace = 10 * time.Minute

// listeningLocked 读取正在监听的端口，并加上 portGrace 内监听过的端口。调用方持有 f.mu。
func (f *firewall) listeningLocked() (map[int]bool, error) {
	listening, err := listeningPortsFn()
	if err != nil {
		return listening, err
	}
	// 用户态诱饵端口与确认握手的端口是 Gately 自己的监听，不是对外的服务
	for p := range f.own {
		delete(listening, p)
	}
	if f.hs != nil {
		delete(listening, f.hs.ports.trap)
		delete(listening, f.hs.ports.scan)
	}
	now := time.Now()
	if f.seen == nil {
		f.seen = map[int]time.Time{}
	}
	for p := range listening {
		f.seen[p] = now
	}
	out := make(map[int]bool, len(f.seen))
	for p, at := range f.seen {
		if now.Sub(at) > portGrace {
			delete(f.seen, p)
			continue
		}
		out[p] = true
	}
	return out, nil
}

// warnDynamicLocked 在 IPv6 严格模式开启、且有模块使用随机端口（如未设置被动端口范围的 FTP）时提示一次：
// 这些端口无法事先列入开放端口，IPv6 访客连接它们会被当成端口扫描封禁。调用方持有 f.mu。
func (f *firewall) warnDynamicLocked(s Settings) {
	cur := ""
	if s.Scan.Enable && s.Scan.IPv6Strict {
		_, dynamic := openports.All()
		cur = strings.Join(dynamic, ",")
	}
	if cur == f.dynWarned {
		return
	}
	f.dynWarned = cur
	if cur != "" {
		f.log.Warnf("IPv6 严格模式下，%s 使用随机分配的端口，IPv6 访客连接这些端口会被当成端口扫描封禁；请为它设置固定的端口范围（如 FTP 被动端口范围）", cur)
	}
}

// protectedPorts 返回诱饵端口绝不能包含的端口：正在监听（含宽限）的端口，以及各模块在 openports 登记的端口。
// 登记的端口此刻不一定在监听（EasyTier、frps 重启的空档，进程还没起来，Gately 刚重启宽限表为空），
// 落进诱饵集合会让重连的正常访客被当成扫描封禁，或让用户态诱饵占住端口导致模块重新监听失败。
func protectedPorts(listening map[int]bool, extra []openports.Range) func(int) bool {
	return func(p int) bool {
		if listening[p] {
			return true
		}
		for _, r := range extra {
			if r.Lo <= p && p <= r.Hi {
				return true
			}
		}
		return false
	}
}

// portSets 计算扫描检测视为开放的端口与实际生效的诱饵端口（去掉正在监听与模块登记的端口）。
// 开放端口还包括各模块登记的临时端口（如 FTP 被动端口范围），见 openports。
func portSets(s Settings, listening map[int]bool) (open, trap []portRange, skipped []int) {
	for p := range listening {
		open = append(open, portRange{p, p})
	}
	ex, _ := parsePorts(s.Scan.ExcludePorts)
	open = append(open, ex...)
	extra, _ := openports.All()
	for _, r := range extra {
		open = append(open, portRange{r.Lo, r.Hi})
	}
	open = mergePorts(open)
	traps, _ := parsePorts(s.Trap.Ports)
	// skipped 只列正在监听的端口（界面与自检提示“正在被监听，已排除”）；模块登记的端口可能是很大的范围，静默排除
	_, skipped = subtractPorts(traps, listening)
	trap, _ = subtractPortsFunc(traps, protectedPorts(listening, extra))
	if !openports.Ready() {
		// Gately 正在启动模块，端口登记还不完整：先不启用诱饵，启动完成后收到通知再计算
		trap = nil
	}
	if skipped == nil {
		skipped = []int{}
	}
	return open, trap, skipped
}

// v6Mask 为 IPv6 按 /64 聚合时的掩码
const v6Mask = "ffff:ffff:ffff:ffff::"

// buildScript 生成重建整张表的 nft 脚本。先声明再删除表，保证表不存在时脚本也能执行，且整个替换是原子的。
func buildScript(s Settings, local []netip.Prefix, entries []banlist.Entry, open, trap []portRange, rp redirPorts, now time.Time) (script string, members map[string]time.Time, deny string) {
	return buildScriptWith(rp, s, allowFor(s, local, nil), entries, open, trap, now)
}

// allowFor 返回诱饵端口与扫描检测放行集合的网段：白名单（含忽略的内网与本机 IPv6 网段）加上可信来源。
func allowFor(s Settings, local, trusted []netip.Prefix) []netip.Prefix {
	list := append(append([]netip.Prefix(nil), s.ignoreSet(local).prefixes...), trusted...)
	return mergePrefixes(allowPrefixes(list))
}

// nftSetSize 为 nftables 中按地址的集合的容量：封禁集合由封禁表写入（封禁表本身有总量上限，见 banlist.DefaultLimit），
// 计数与可疑来源集合由内核按收到的包写入，满了以后新的来源不再加入，不会无限增长
const nftSetSize = 65536

// suspectSeconds 为可疑来源（连接未开放端口超过阈值）的连接被交给 Gately 确认握手的时长
const suspectSeconds = 600

// buildScriptWith 同 buildScript，allow 为诱饵端口与扫描检测放行的网段（见 allowFor）。
// rp 为确认握手的监听端口，为零值时不写重定向规则（诱饵端口与扫描检测都不由内核处理）。
func buildScriptWith(rp redirPorts, s Settings, allow []netip.Prefix, entries []banlist.Entry, open, trap []portRange, now time.Time) (script string, members map[string]time.Time, deny string) {
	var b strings.Builder
	fmt.Fprintf(&b, "table inet %s {}\ndelete table inet %s\ntable inet %s {\n", tableName, tableName, tableName)
	fmt.Fprintf(&b, "\tset ban4 {\n\t\ttype ipv4_addr\n\t\tsize %d\n\t\tflags timeout\n\t}\n", nftSetSize)
	fmt.Fprintf(&b, "\tset ban6 {\n\t\ttype ipv6_addr\n\t\tsize %d\n\t\tflags timeout\n\t}\n", nftSetSize)
	b.WriteString("\tset deny4 {\n\t\ttype ipv4_addr\n\t\tflags interval\n\t}\n")
	b.WriteString("\tset deny6 {\n\t\ttype ipv6_addr\n\t\tflags interval\n\t}\n")
	allow4, allow6 := splitFamilies(allow)
	writeIntervalSet(&b, "allow4", "ipv4_addr", allow4)
	writeIntervalSet(&b, "allow6", "ipv6_addr", allow6)
	writePortSet(&b, "open", open)
	writePortSet(&b, "trap", trap)
	fmt.Fprintf(&b, "\tset meter4 {\n\t\ttype ipv4_addr\n\t\tsize %d\n\t\tflags dynamic,timeout\n\t\ttimeout 1m\n\t}\n", nftSetSize-1)
	fmt.Fprintf(&b, "\tset meter6 {\n\t\ttype ipv6_addr\n\t\tsize %d\n\t\tflags dynamic,timeout\n\t\ttimeout 1m\n\t}\n", nftSetSize-1)
	redir := rp.ok() && (s.Trap.Enable || s.Scan.Enable)
	if redir && s.Scan.Enable {
		// 可疑来源：一分钟内连接未开放端口超过阈值（IPv6 严格模式下第一次连接即是），之后的连接交给 Gately 确认握手
		fmt.Fprintf(&b, "\tset sus4 {\n\t\ttype ipv4_addr\n\t\tsize %d\n\t\tflags dynamic,timeout\n\t\ttimeout %ds\n\t}\n", nftSetSize, suspectSeconds)
		fmt.Fprintf(&b, "\tset sus6 {\n\t\ttype ipv6_addr\n\t\tsize %d\n\t\tflags dynamic,timeout\n\t\ttimeout %ds\n\t}\n", nftSetSize, suspectSeconds)
	}

	// 封禁规则放在连接跟踪（-200）之后、目的地址转换（-100）之前的 prerouting：发往本机、转发给容器或内网设备的流量都会被丢弃。
	// 回复方向的包属于本机（或内网设备）主动发起的连接，照常放行，即使对方地址被封禁，本机访问它（如 DNS、软件源）也不受影响
	b.WriteString("\tchain pre {\n\t\ttype filter hook prerouting priority -190; policy accept;\n")
	b.WriteString("\t\tiif \"lo\" accept\n")
	b.WriteString("\t\tct direction reply accept\n")
	b.WriteString("\t\tip saddr @ban4 counter drop comment \"ban\"\n")
	fmt.Fprintf(&b, "\t\tip6 saddr & %s @ban6 counter drop comment \"ban\"\n", v6Mask)
	b.WriteString("\t\tip saddr @deny4 counter drop comment \"deny\"\n")
	b.WriteString("\t\tip6 saddr @deny6 counter drop comment \"deny\"\n")
	b.WriteString("\t}\n")

	// 诱饵端口与扫描检测：内核不再凭 SYN 封禁（源地址可以伪造），只把发往本机的新连接重定向给 Gately 确认握手（见 handshake.go）。
	// nat 链在目的地址转换（-100）之后：Docker、OpenWrt 端口转发等已经做了地址转换的连接不再经过这里；白名单地址不参与
	if redir {
		b.WriteString("\tchain redir {\n\t\ttype nat hook prerouting priority -90; policy accept;\n")
		b.WriteString("\t\tiif \"lo\" accept\n")
		b.WriteString("\t\tmeta l4proto != tcp accept\n")
		b.WriteString("\t\ttcp flags & (fin|syn|rst|ack) != syn accept\n")
		b.WriteString("\t\tfib daddr type != local accept\n")
		b.WriteString("\t\tip saddr @allow4 accept\n\t\tip6 saddr @allow6 accept\n")
		// 诱饵端口集合为空时规则不匹配任何连接，之后端口不再被监听时由轮询补上
		if s.Trap.Enable {
			fmt.Fprintf(&b, "\t\ttcp dport @trap redirect to :%d\n", rp.trap)
		}
		if s.Scan.Enable {
			n := s.Scan.Threshold
			b.WriteString("\t\ttcp dport @open accept\n")
			fmt.Fprintf(&b, "\t\tip saddr @sus4 tcp dport != @open redirect to :%d\n", rp.scan)
			fmt.Fprintf(&b, "\t\tip6 saddr & %s @sus6 tcp dport != @open redirect to :%d\n", v6Mask, rp.scan)
			fmt.Fprintf(&b, "\t\tmeta nfproto ipv4 tcp dport != @open add @meter4 { ip saddr limit rate over %d/minute burst %d packets } add @sus4 { ip saddr } redirect to :%d\n", n, n, rp.scan)
			if s.Scan.IPv6Strict {
				// 严格模式：IPv6 来源第一次连接开放端口以外的端口即交给 Gately 确认（按 /64）
				fmt.Fprintf(&b, "\t\tmeta nfproto ipv6 tcp dport != @open add @sus6 { ip6 saddr & %s } redirect to :%d\n", v6Mask, rp.scan)
			} else {
				fmt.Fprintf(&b, "\t\tmeta nfproto ipv6 tcp dport != @open add @meter6 { ip6 saddr & %s limit rate over %d/minute burst %d packets } add @sus6 { ip6 saddr & %s } redirect to :%d\n", v6Mask, n, n, v6Mask, rp.scan)
			}
		}
		b.WriteString("\t}\n")
	}
	b.WriteString("}\n")

	members = map[string]time.Time{}
	var ban4, ban6 []string
	for _, e := range entries {
		elem, set, ok := timedElement(e, now)
		if !ok {
			continue
		}
		// 集合容量有限：超出的部分（只可能来自旧版本留下的超大封禁表）只在 Gately 自身的服务上生效。entries 按封禁时间从新到旧排列
		if set == "ban4" && len(ban4) >= nftSetSize || set == "ban6" && len(ban6) >= nftSetSize {
			continue
		}
		members[e.Key] = e.Until
		if set == "ban4" {
			ban4 = append(ban4, elem)
		} else {
			ban6 = append(ban6, elem)
		}
	}
	writeElements(&b, "ban4", ban4)
	writeElements(&b, "ban6", ban6)
	deny = denyScript(entries)
	b.WriteString(deny)
	return b.String(), members, deny
}

// allowPrefixes 把白名单转换为 input 链放行集合的元素：IPv6 按封禁粒度放宽到 /64，
// 否则同一 /64 中其他设备触发诱饵端口或扫描检测时，内核会把白名单地址所在的整个 /64 一起封禁。
func allowPrefixes(in []netip.Prefix) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(in))
	for _, p := range in {
		if p.Addr().Is6() && p.Bits() > 64 {
			p = netip.PrefixFrom(p.Addr(), 64).Masked()
		}
		out = append(out, p)
	}
	return out
}

// banSeconds 返回功能的封禁秒数，0 表示沿用默认时长。
func banSeconds(s Settings, sec int) int {
	if sec > 0 {
		return sec
	}
	return s.BanSeconds
}

// timedElement 返回单个来源、有期限的封禁对应的集合与元素；永久封禁与网段返回 ok=false，写入 deny 集合。
func timedElement(e banlist.Entry, now time.Time) (elem, set string, ok bool) {
	if e.Permanent() || !banlist.IsSingle(e.Key) {
		return "", "", false
	}
	sec := int(e.Until.Sub(now).Seconds()) + 1
	if sec < 1 {
		return "", "", false
	}
	p, _ := banlist.KeyPrefix(e.Key)
	if p.Addr().Is4() {
		return fmt.Sprintf("%s timeout %ds", p.Addr(), sec), "ban4", true
	}
	return fmt.Sprintf("%s timeout %ds", p.Addr(), sec), "ban6", true
}

// denyScript 生成重写 deny4 / deny6 的语句：包含永久封禁与网段封禁，去掉被其他网段包含的项，避免区间冲突。
func denyScript(entries []banlist.Entry) string {
	var prefixes []netip.Prefix
	for _, e := range entries {
		if !e.Permanent() && banlist.IsSingle(e.Key) {
			continue
		}
		if p, ok := banlist.KeyPrefix(e.Key); ok {
			prefixes = append(prefixes, p)
		}
	}
	v4, v6 := splitFamilies(mergePrefixes(prefixes))
	var b strings.Builder
	fmt.Fprintf(&b, "flush set inet %s deny4\nflush set inet %s deny6\n", tableName, tableName)
	writeElements(&b, "deny4", prefixStrings(v4))
	writeElements(&b, "deny6", prefixStrings(v6))
	return b.String()
}

// mergePrefixes 去掉被其他网段包含的网段，返回有序结果。
func mergePrefixes(in []netip.Prefix) []netip.Prefix {
	list := append([]netip.Prefix{}, in...)
	sort.Slice(list, func(i, j int) bool {
		if list[i].Bits() != list[j].Bits() {
			return list[i].Bits() < list[j].Bits()
		}
		return list[i].Addr().Less(list[j].Addr())
	})
	var out []netip.Prefix
	for _, p := range list {
		p = p.Masked()
		covered := false
		for _, q := range out {
			if q.Addr().BitLen() == p.Addr().BitLen() && q.Bits() <= p.Bits() && q.Contains(p.Addr()) {
				covered = true
				break
			}
		}
		if !covered {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Addr().Less(out[j].Addr()) })
	return out
}

func splitFamilies(list []netip.Prefix) (v4, v6 []netip.Prefix) {
	for _, p := range list {
		if p.Addr().Is4() {
			v4 = append(v4, p)
		} else {
			v6 = append(v6, p)
		}
	}
	return v4, v6
}

func prefixStrings(list []netip.Prefix) []string {
	out := make([]string, 0, len(list))
	for _, p := range list {
		if p.IsSingleIP() {
			out = append(out, p.Addr().String())
		} else {
			out = append(out, p.String())
		}
	}
	return out
}

func writeIntervalSet(b *strings.Builder, name, typ string, list []netip.Prefix) {
	fmt.Fprintf(b, "\tset %s {\n\t\ttype %s\n\t\tflags interval\n", name, typ)
	if len(list) > 0 {
		fmt.Fprintf(b, "\t\telements = { %s }\n", strings.Join(prefixStrings(list), ", "))
	}
	b.WriteString("\t}\n")
}

func writePortSet(b *strings.Builder, name string, list []portRange) {
	fmt.Fprintf(b, "\tset %s {\n\t\ttype inet_service\n\t\tflags interval\n", name)
	if len(list) > 0 {
		parts := make([]string, 0, len(list))
		for _, p := range list {
			parts = append(parts, p.String())
		}
		fmt.Fprintf(b, "\t\telements = { %s }\n", strings.Join(parts, ", "))
	}
	b.WriteString("\t}\n")
}

// writeElements 写出 add element 语句，元素较多时分批，避免单条语句过长。
func writeElements(b *strings.Builder, set string, elems []string) {
	for i := 0; i < len(elems); i += 500 {
		end := min(i+500, len(elems))
		fmt.Fprintf(b, "add element inet %s %s { %s }\n", tableName, set, strings.Join(elems[i:end], ", "))
	}
}

// loop 合并写入封禁变化，并定期读取计数与内核直接封禁的地址、刷新监听端口、确认规则仍然存在，规则写入失败时定期重试。
func (f *firewall) loop(ctx context.Context) {
	t := time.NewTicker(pollInterval)
	defer t.Stop()
	// 启动时管理界面等服务可能还没开始监听，稍后尽快刷新一次开放端口，避免扫描检测把它们当成未开放端口
	early := time.NewTimer(3 * time.Second)
	defer early.Stop()
	tick := 0
	// 模块登记的端口变化（监听器刚启动、frps 刚收到代理）后稍作合并，立即刷新开放端口集合，不等下一次轮询
	var openWake <-chan time.Time
	var openTimer *time.Timer
	defer func() {
		if openTimer != nil {
			openTimer.Stop()
		}
	}()
	// 封禁变化的写入限流：距上次写入超过 minFlushGap 时立即写入（零散的封禁毫秒级生效），
	// 否则推迟到间隔满后合并写入。每次写入都要对账整张封禁表并启动一次 nft，
	// 持续攻击时日志一到就写会每秒启动几十次 nft，CPU 主要花在这里
	var lastFlush time.Time
	var flushWake <-chan time.Time
	var flushTimer *time.Timer
	defer func() {
		if flushTimer != nil {
			flushTimer.Stop()
		}
	}()
	doFlush := func() {
		lastFlush = time.Now()
		f.flush(ctx)
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-openports.Notify():
			if openTimer == nil {
				openTimer = time.NewTimer(openRefreshDelay)
				openWake = openTimer.C
			} else if openWake == nil {
				openTimer.Reset(openRefreshDelay)
				openWake = openTimer.C
			}
		case <-openWake:
			openWake = nil
			f.refreshOpen(ctx)
			f.portsChanged()
		case <-trustsrc.Notify():
			// 可信来源变化（frpc 刚登录）时立即更新放行集合，不等下一次轮询
			f.refreshTrust(ctx)
		case <-early.C:
			f.poll(ctx)
		case <-f.kick:
			if wait := minFlushGap - time.Since(lastFlush); wait <= 0 {
				doFlush()
			} else if flushWake == nil {
				// 间隔未满：等到间隔满再写，期间的变化合并到这一次
				if flushTimer == nil {
					flushTimer = time.NewTimer(wait)
				} else {
					flushTimer.Reset(wait)
				}
				flushWake = flushTimer.C
			}
		case <-flushWake:
			flushWake = nil
			doFlush()
		case <-t.C:
			tick++
			if tick%retryEvery == 0 {
				f.retry(ctx)
			}
			doFlush()
			f.poll(ctx)
			f.portsChanged()
		}
	}
}

// minFlushGap 为两次写入封禁变化的最短间隔，见 loop
const minFlushGap = 250 * time.Millisecond

// setOnPorts 设置端口刷新后的回调，见 firewall.onPorts。
func (f *firewall) setOnPorts(fn func()) {
	f.mu.Lock()
	f.onPorts = fn
	f.mu.Unlock()
}

// portsChanged 调用 onPorts，调用方不能持有 f.mu。
func (f *firewall) portsChanged() {
	f.mu.Lock()
	fn := f.onPorts
	f.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// trapListening 返回诱饵端口要避开的监听端口（含 portGrace 内监听过的端口，不含用户态诱饵自己的监听），
// 防火墙规则未生效时也可调用；读取失败时返回已读到的部分。
func (f *firewall) trapListening() map[int]bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	listening, _ := f.listeningLocked()
	if listening == nil {
		listening = map[int]bool{}
	}
	return listening
}

// openRefreshDelay 为收到端口登记变化后合并后续变化的时间
const openRefreshDelay = 300 * time.Millisecond

// refreshOpen 在规则生效时立即按当前监听与模块登记的端口刷新开放端口与诱饵端口集合。
func (f *firewall) refreshOpen(ctx context.Context) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.Active {
		return
	}
	f.refreshPortsLocked(ctx)
}

// retry 在规则未生效、且原因可能自行消失（写入出错、稍后才安装 nft）时重新写入。
// 内核不支持（ReasonUnsupported）、权限不足与非 Linux 平台不会自行恢复，不重试；保存设置或重启时会重新检测。
func (f *firewall) retry(ctx context.Context) {
	f.mu.Lock()
	st := f.status
	if st.Active || !st.Enabled || (st.Reason != ReasonError && st.Reason != ReasonMissing) {
		f.mu.Unlock()
		return
	}
	f.applyLocked(ctx, f.cfg)
	active, onActive := f.status.Active, f.onActive
	f.mu.Unlock()
	if active {
		f.log.Infof("防火墙规则重试写入成功")
		if onActive != nil {
			onActive()
		}
	}
}

// flush 把封禁表与已写入 nftables 的内容对账：增删 ban 集合中有期限的单个来源，重写 deny 集合（网段与永久封禁）。
func (f *firewall) flush(ctx context.Context) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.status.Active || !f.dirty {
		return
	}
	f.dirty = false
	now := time.Now()
	entries := banlist.Default.List()
	if f.ipt != nil {
		f.flushIPTLocked(ctx, entries, now)
		return
	}
	want := map[string]banlist.Entry{}
	for _, e := range entries {
		if _, _, ok := timedElement(e, now); ok {
			want[e.Key] = e
		}
	}
	var stmts []string
	for key, until := range f.members {
		e, keep := want[key]
		if keep && e.Until.Equal(until) {
			continue
		}
		// 自然到期的元素已被内核删除，只有提前解封或需要更新超时时间时才删除
		if until.After(now) {
			stmts = append(stmts, deleteStmt(key))
		}
		delete(f.members, key)
	}
	// 集合容量有限：已满时新的单个来源只在 Gately 自身的服务上生效（封禁表本身有总量上限，正常不会走到这里）
	n4, n6 := 0, 0
	for key := range f.members {
		if p, _ := banlist.KeyPrefix(key); p.Addr().Is4() {
			n4++
		} else {
			n6++
		}
	}
	for key, e := range want {
		if _, ok := f.members[key]; ok {
			continue
		}
		elem, set, _ := timedElement(e, now)
		if set == "ban4" && n4 >= nftSetSize || set == "ban6" && n6 >= nftSetSize {
			continue
		}
		if set == "ban4" {
			n4++
		} else {
			n6++
		}
		stmts = append(stmts, fmt.Sprintf("add element inet %s %s { %s }", tableName, set, elem))
		f.members[key] = e.Until
	}
	if deny := denyScript(entries); deny != f.denyText {
		stmts = append(stmts, strings.TrimSpace(deny))
		f.denyText = deny
	}
	if len(stmts) == 0 {
		return
	}
	// 删除排在添加之前，更新超时时间时先删后加
	sort.SliceStable(stmts, func(i, j int) bool {
		return strings.HasPrefix(stmts[i], "delete ") && !strings.HasPrefix(stmts[j], "delete ")
	})
	if _, err := f.run(ctx, strings.Join(stmts, "\n")+"\n", "-f", "-"); err == nil {
		return
	}
	// 整批失败（通常是要删除的元素已被内核清除）时逐条执行，忽略“元素不存在”的错误
	for _, st := range stmts {
		if _, err := f.run(ctx, st+"\n", "-f", "-"); err != nil && !(strings.HasPrefix(st, "delete ") && strings.Contains(err.Error(), "No such file")) {
			f.log.Warnf("更新防火墙失败: %v", err)
		}
	}
}

// setLocal 更新本机所在的 IPv6 网段并重写 input 链的放行集合。
func (f *firewall) setLocal(ctx context.Context, local []netip.Prefix) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.local = local
	f.rewriteAllowLocked(ctx)
}

// setResolved 更新白名单中域名解析到的地址并重写放行集合。
func (f *firewall) setResolved(ctx context.Context, resolved []netip.Prefix) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cfg.resolved = resolved
	// 写入失败（如 nft 锁冲突）时由轮询重试（见 refreshTrustLocked），否则地址不再变化时永远不会写入
	f.allowRetry = !f.rewriteAllowLocked(ctx)
}

// rewriteAllowLocked 在规则生效时按当前白名单与可信来源重写 input 链的放行集合，写入失败时返回 false。调用方持有 f.mu。
func (f *firewall) rewriteAllowLocked(ctx context.Context) bool {
	if !f.status.Active {
		return true
	}
	if f.ipt != nil {
		open, trap := f.iptCurrentPortsLocked()
		if err := f.rewriteNatLocked(ctx, open, trap); err != nil {
			f.log.Warnf("更新白名单失败: %v", err)
			f.resync = true
			return false
		}
		return true
	}
	allow4, allow6 := splitFamilies(f.allowLocked())
	var b strings.Builder
	fmt.Fprintf(&b, "flush set inet %s allow4\nflush set inet %s allow6\n", tableName, tableName)
	writeElements(&b, "allow4", prefixStrings(allow4))
	writeElements(&b, "allow6", prefixStrings(allow6))
	if _, err := f.run(ctx, b.String(), "-f", "-"); err != nil {
		f.log.Warnf("更新白名单失败: %v", err)
		return false
	}
	return true
}

// deleteStmt 返回从 ban 集合删除单个来源的语句。
func deleteStmt(key string) string {
	p, _ := banlist.KeyPrefix(key)
	set := "ban4"
	if p.Addr().Is6() {
		set = "ban6"
	}
	return fmt.Sprintf("delete element inet %s %s { %s }", tableName, set, p.Addr())
}

// keepCountsLocked 把当前显示的计数（基数加当前表计数）记为新的基数，在表被删除或重建前调用。
// 规则生效时直接读取内核的最新计数；读取失败或表已被外部删除时退回最近一次轮询的结果。
func (f *firewall) keepCountsLocked(ctx context.Context) {
	dropped, hits := f.status.Dropped, f.status.Hits
	if f.status.Active && f.ipt != nil {
		if d, h, err := f.ipt.counters(ctx); err == nil {
			dropped, hits = addCounts(f.baseDropped, d), addCounts(f.baseHits, h)
		}
	} else if f.status.Active {
		if out, err := f.run(ctx, "", "-j", "list", "table", "inet", tableName); err == nil {
			var doc nftDoc
			if json.Unmarshal([]byte(out), &doc) == nil {
				d, h := doc.counters()
				dropped, hits = addCounts(f.baseDropped, d), addCounts(f.baseHits, h)
			}
		}
	}
	// 未生效时 status 中的计数就是基数本身，这里重复调用不会重复累加
	if dropped != nil {
		f.baseDropped = cloneCounts(dropped)
	}
	if hits != nil {
		f.baseHits = cloneCounts(hits)
	}
	// 状态同步为刚读到的最新计数：模块停止后再启动时，未生效分支以 status 为基数，
	// 不同步的话会退回停止前最后一次轮询的值，丢掉其间的命中
	f.status.Dropped, f.status.Hits = cloneCounts(f.baseDropped), cloneCounts(f.baseHits)
}

// addCounts 返回两组计数逐项相加的结果。
func addCounts(a, b map[string]uint64) map[string]uint64 {
	out := cloneCounts(a)
	for k, v := range b {
		out[k] += v
	}
	return out
}

// nftDoc 是 nft -j list table 的输出结构（只取用到的字段）。
type nftDoc struct {
	Nftables []struct {
		Set *struct {
			Name string            `json:"name"`
			Elem []json.RawMessage `json:"elem"`
		} `json:"set"`
		Rule *struct {
			Comment string            `json:"comment"`
			Expr    []json.RawMessage `json:"expr"`
		} `json:"rule"`
	} `json:"nftables"`
}

// counters 汇总带注释规则的计数：注释以 -hit 结尾的是触发次数，其余是丢弃的数据包数。
func (d nftDoc) counters() (dropped, hits map[string]uint64) {
	dropped, hits = map[string]uint64{}, map[string]uint64{}
	for _, item := range d.Nftables {
		if item.Rule == nil || item.Rule.Comment == "" {
			continue
		}
		if n, ok := ruleCounter(item.Rule.Expr); ok {
			if name, isHit := strings.CutSuffix(item.Rule.Comment, "-hit"); isHit {
				hits[name] += n
			} else {
				dropped[item.Rule.Comment] += n
			}
		}
	}
	return dropped, hits
}

// portHits 记录各来源（封禁表的键：IPv4 地址或 IPv6 /64）最近命中的目的端口，已去重并升序。
type portHits map[string][]int

func newPortHits() portHits { return portHits{} }

// add 记录一次命中。
func (h portHits) add(a netip.Addr, port int) {
	key := banlist.KeyFor(a)
	ps := h[key]
	i := sort.SearchInts(ps, port)
	if i < len(ps) && ps[i] == port {
		return
	}
	ps = append(ps, 0)
	copy(ps[i+1:], ps[i:])
	ps[i] = port
	h[key] = ps
}

// ruleCounter 返回规则表达式中计数器的包数。
func ruleCounter(expr []json.RawMessage) (uint64, bool) {
	for _, e := range expr {
		var c struct {
			Counter *struct {
				Packets uint64 `json:"packets"`
			} `json:"counter"`
		}
		if json.Unmarshal(e, &c) == nil && c.Counter != nil {
			return c.Counter.Packets, true
		}
	}
	return 0, false
}

// poll 读取计数与内核直接封禁的地址，并刷新监听端口。
func (f *firewall) poll(ctx context.Context) {
	f.mu.Lock()
	if !f.status.Active {
		f.mu.Unlock()
		return
	}
	if f.ipt != nil {
		f.pollIPTLocked(ctx)
		return
	}
	out, err := f.run(ctx, "", "-j", "list", "table", "inet", tableName)
	if err != nil {
		if strings.Contains(err.Error(), "No such file") {
			// 表被其他程序（例如防火墙重载时清空全部规则）删除，重新写入
			f.log.Warnf("防火墙规则已被外部清除，重新写入")
			before := f.kernelTrapLocked()
			f.status.Active = false
			f.applyLocked(ctx, f.cfg)
			changed, onActive := before != f.kernelTrapLocked(), f.onActive
			f.mu.Unlock()
			if changed && onActive != nil {
				onActive()
			}
			return
		}
		f.status.Error = err.Error()
		f.mu.Unlock()
		return
	}
	var doc nftDoc
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		f.status.Error = "无法解析 nft 的 JSON 输出: " + err.Error()
		f.mu.Unlock()
		return
	}
	f.status.Error = ""
	dropped, hitCounts := doc.counters()
	f.status.Dropped, f.status.Hits = addCounts(f.baseDropped, dropped), addCounts(f.baseHits, hitCounts)
	f.status.CheckedAt = time.Now()
	before := f.kernelTrapLocked()
	portsOK := f.refreshPortsLocked(ctx)
	f.refreshTrustLocked(ctx)
	if portsOK && f.cfg.Scan.Enable && f.cfg.Scan.IPv6Strict && !f.strictReady && !f.strictAt.IsZero() && !time.Now().Before(f.strictAt) {
		f.strictReady = true
		f.applyLocked(ctx, f.cfg)
		if f.status.Active {
			f.log.Infof("IPv6 严格模式已启用：IPv6 来源连接开放端口以外的端口即交给 Gately 确认握手，完成握手即被封禁")
		}
	}
	changed, onActive := before != f.kernelTrapLocked(), f.onActive
	f.mu.Unlock()
	if changed && onActive != nil {
		onActive()
	}
}

// refreshPortsLocked 按当前监听端口更新开放端口与诱饵端口集合。
func (f *firewall) refreshPortsLocked(ctx context.Context) bool {
	listening, err := f.listeningLocked()
	if err != nil {
		return false
	}
	open, trap, skipped := portSets(f.cfg, listening)
	f.warnDynamicLocked(f.cfg)
	o, t := formatPorts(open), formatPorts(trap)
	f.status.OpenPorts = countPorts(open)
	f.status.TrapPorts = t
	f.status.TrapSkipped = skipped
	if o == f.open && t == f.trap {
		return true
	}
	if f.ipt != nil {
		if err := f.rewriteNatLocked(ctx, open, trap); err != nil {
			f.log.Warnf("更新端口集合失败: %v", err)
			return false
		}
		f.open, f.trap = o, t
		return true
	}
	var b strings.Builder
	fmt.Fprintf(&b, "flush set inet %s open\nflush set inet %s trap\n", tableName, tableName)
	if len(open) > 0 {
		fmt.Fprintf(&b, "add element inet %s open { %s }\n", tableName, strings.ReplaceAll(o, ",", ", "))
	}
	if len(trap) > 0 {
		fmt.Fprintf(&b, "add element inet %s trap { %s }\n", tableName, strings.ReplaceAll(t, ",", ", "))
	}
	if _, err := f.run(ctx, b.String(), "-f", "-"); err != nil {
		f.log.Warnf("更新端口集合失败: %v", err)
		return false
	}
	f.open, f.trap = o, t
	return true
}

// rules 返回 Gately 表的当前内容（nft list table 的文本），供界面查看。
func (f *firewall) rules(ctx context.Context) (string, error) {
	f.mu.Lock()
	active := f.status.Active
	f.mu.Unlock()
	if !active {
		return "", errors.New("防火墙规则未生效")
	}
	f.mu.Lock()
	ipt := f.ipt
	f.mu.Unlock()
	if ipt != nil {
		return ipt.text(ctx)
	}
	return f.run(ctx, "", "list", "table", "inet", tableName)
}
