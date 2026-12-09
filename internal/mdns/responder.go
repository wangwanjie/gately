package mdns

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/net/dns/dnsmessage"
	"golang.org/x/net/ipv4"

	"github.com/wangwanjie/gately/internal/reuseport"
)

const (
	mdnsGroup = "224.0.0.251"
	mdnsPort  = 5353
	// refreshInterval 为重新扫描网卡与地址的间隔：DHCP 换地址、新插网卡后无需重启服务
	refreshInterval = 30 * time.Second
)

// Responder 汇总各登记方的服务并应答 mDNS 查询。有服务时才监听 5353 端口，全部撤销后关闭。
type Responder struct {
	mu        sync.Mutex
	hostLabel string
	owners    map[string][]Service
	zone      atomic.Pointer[zone]
	run       *runner
	// port 为监听端口，测试时改为随机端口
	port int
}

// Default 为进程内共用的响应器。
var Default = &Responder{owners: map[string][]Service{}, port: mdnsPort}

// Set 用 svcs 替换登记方 owner（通常为模块 ID）的服务；svcs 为空表示撤销该登记方的全部服务。
// 首次有服务时开始监听，失败时返回错误（例如没有可组播的网卡），之后再次调用会重试。
func Set(owner string, svcs []Service) error { return Default.Set(owner, svcs) }

// Set 见包级函数 Set。
func (r *Responder) Set(owner string, svcs []Service) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(svcs) == 0 {
		if _, ok := r.owners[owner]; !ok {
			return nil
		}
		delete(r.owners, owner)
	} else {
		r.owners[owner] = slices.Clone(svcs)
	}
	if r.hostLabel == "" {
		r.hostLabel = HostLabel()
	}
	nz := buildZone(r.hostLabel, r.owners)
	old := r.zone.Swap(nz)
	if len(nz.svcs) == 0 {
		if r.run != nil {
			// 发送有效期为 0 的记录（goodbye），客户端立即移除这些服务
			if old != nil {
				r.run.goodbye(old.svcs)
			}
			r.run.close()
			r.run = nil
		}
		return nil
	}
	if r.run == nil {
		run, err := r.startRunner()
		if err != nil {
			return err
		}
		r.run = run
	} else if old != nil {
		r.run.goodbye(removed(old, nz))
	}
	r.run.announce()
	return nil
}

// removed 返回旧快照中在新快照里已不存在（按完整实例名）的服务。
func removed(old, nz *zone) []*svc {
	var out []*svc
	for _, v := range old.svcs {
		if nz.byInst[v.instKey] == nil {
			out = append(out, v)
		}
	}
	return out
}

// ifaceAddrs 是一个可组播网卡及其 IPv4 网段。
type ifaceAddrs struct {
	iface    net.Interface
	prefixes []netip.Prefix
}

func (ia *ifaceAddrs) self() []netip.Addr {
	out := make([]netip.Addr, 0, len(ia.prefixes))
	for _, p := range ia.prefixes {
		out = append(out, p.Addr())
	}
	return out
}

// runner 持有 5353 端口的套接字：单个套接字在各网卡上加入组播组，按查询来源地址所在网段判断来自哪块网卡，
// 回答只带该网卡上的地址并从该网卡发出，局域网客户端不会拿到 Docker 网桥等不可达的地址。
type runner struct {
	r    *Responder
	conn net.PacketConn
	pc   *ipv4.PacketConn
	// wmu 保护「设置组播出口网卡 + 发送」这一组操作
	wmu   sync.Mutex
	ifs   atomic.Pointer[[]ifaceAddrs]
	group *net.UDPAddr
	// present 为上次扫描到的网卡序号，只由 refresh 读写（启动时与刷新协程中，不会并发）
	present map[int]bool
	stop    chan struct{}
	wg      sync.WaitGroup
	// limit 限制同一问题的回复频率，只由 readLoop 使用
	limit replyLimiter
}

// replyInterval 是同一问题两次回复的最短间隔：RFC 6762 6 节要求同一记录每秒最多组播一次，
// 也避免同网段主机连续发查询时 Gately 不断组播全部服务、或伪造来源让单播回复反射给别人。
const replyInterval = time.Second

// replyLimiterCap 是记录的上限，来源地址可以伪造，超过时先清掉已过期的，仍满则不再回复新的问题。
const replyLimiterCap = 4096

// replyLimiter 记录每个回复键（网卡或单播目标 + 问题）上次回复的时间。
type replyLimiter struct {
	last map[string]time.Time
}

// allow 判断 key 距上次回复是否已满 replyInterval，允许时记下本次时间。
func (l *replyLimiter) allow(key string, now time.Time) bool {
	if l.last == nil {
		l.last = map[string]time.Time{}
	}
	if t, ok := l.last[key]; ok && now.Sub(t) < replyInterval {
		return false
	}
	if len(l.last) >= replyLimiterCap {
		for k, t := range l.last {
			if now.Sub(t) >= replyInterval {
				delete(l.last, k)
			}
		}
		if len(l.last) >= replyLimiterCap {
			return false
		}
	}
	l.last[key] = now
	return true
}

// questionKey 把查询的问题列表拼成回复限速用的键。
func questionKey(qs []dnsmessage.Question) string {
	var b strings.Builder
	for _, q := range qs {
		b.WriteString(strings.ToLower(q.Name.String()))
		b.WriteByte('/')
		b.WriteString(strconv.Itoa(int(q.Type)))
		b.WriteByte(';')
	}
	return b.String()
}

func (r *Responder) startRunner() (*runner, error) {
	lc := reuseport.ListenConfig()
	// 与系统自带的 mDNS 服务（avahi、mDNSResponder）共用 5353 端口
	conn, err := lc.ListenPacket(context.Background(), "udp4", net.JoinHostPort("0.0.0.0", strconv.Itoa(r.port)))
	if err != nil {
		return nil, err
	}
	rn := &runner{
		r:       r,
		conn:    conn,
		pc:      ipv4.NewPacketConn(conn),
		group:   &net.UDPAddr{IP: net.ParseIP(mdnsGroup), Port: r.port},
		present: map[int]bool{},
		stop:    make(chan struct{}),
	}
	_ = rn.pc.SetMulticastTTL(255)
	// 本机上的客户端（如同一台机器上的 avahi-browse）也能收到回答
	_ = rn.pc.SetMulticastLoopback(true)
	if rn.refresh() == 0 {
		conn.Close()
		return nil, errors.New("没有可用于组播的网卡")
	}
	rn.wg.Add(2)
	go rn.readLoop()
	go rn.refreshLoop()
	return rn, nil
}

// refresh 重新扫描网卡：新出现的网卡加入组播组，返回可用网卡数。
func (rn *runner) refresh() int {
	ifaces, err := net.Interfaces()
	if err != nil {
		return len(rn.list())
	}
	var list []ifaceAddrs
	present := map[int]bool{}
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagMulticast == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		ps := ifacePrefixes(&ifc)
		if len(ps) == 0 {
			continue
		}
		if !rn.present[ifc.Index] {
			// 网卡新出现或重新启用时加入组播组；已加入时会报错，忽略
			_ = rn.pc.JoinGroup(&ifc, &net.UDPAddr{IP: net.ParseIP(mdnsGroup)})
		}
		present[ifc.Index] = true
		list = append(list, ifaceAddrs{iface: ifc, prefixes: ps})
	}
	rn.present = present
	rn.ifs.Store(&list)
	return len(list)
}

// ifacePrefixes 返回网卡上的非回环 IPv4 网段。
func ifacePrefixes(ifc *net.Interface) []netip.Prefix {
	addrs, err := ifc.Addrs()
	if err != nil {
		return nil
	}
	var out []netip.Prefix
	for _, a := range addrs {
		ipn, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		ip4 := ipn.IP.To4()
		if ip4 == nil || ip4.IsLoopback() {
			continue
		}
		ones, bits := ipn.Mask.Size()
		if bits == 128 {
			ones -= 96
		}
		if ones < 0 || ones > 32 {
			continue
		}
		out = append(out, netip.PrefixFrom(netip.AddrFrom4([4]byte(ip4)), ones))
	}
	return out
}

func (rn *runner) list() []ifaceAddrs {
	if p := rn.ifs.Load(); p != nil {
		return *p
	}
	return nil
}

// ifaceFor 按来源地址所在网段找到收到查询的网卡。不在任何本地网段的来源一律忽略：
// mDNS 只在本链路有效，这样也避免 5353 端口暴露在公网时被伪造来源的查询利用来放大流量。
func (rn *runner) ifaceFor(src netip.Addr) *ifaceAddrs {
	list := rn.list()
	for i := range list {
		for _, p := range list[i].prefixes {
			if p.Contains(src) {
				return &list[i]
			}
		}
	}
	return nil
}

func (rn *runner) refreshLoop() {
	defer rn.wg.Done()
	t := time.NewTicker(refreshInterval)
	defer t.Stop()
	for {
		select {
		case <-rn.stop:
			return
		case <-t.C:
			rn.refresh()
		}
	}
}

func (rn *runner) readLoop() {
	defer rn.wg.Done()
	buf := make([]byte, 9000)
	for {
		n, from, err := rn.conn.ReadFrom(buf)
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			continue
		}
		ua, ok := from.(*net.UDPAddr)
		if !ok {
			continue
		}
		src, ok := netip.AddrFromSlice(ua.IP)
		if !ok {
			continue
		}
		ia := rn.ifaceFor(src.Unmap())
		if ia == nil {
			continue
		}
		var msg dnsmessage.Message
		if err := msg.Unpack(buf[:n]); err != nil || msg.Header.Response || len(msg.Questions) == 0 {
			continue
		}
		groups := rn.r.zone.Load().answer(msg.Questions, ia.self())
		if len(groups) == 0 {
			continue
		}
		// 源端口不是 5353 的为普通单播查询（如 dig @224.0.0.251 -p 5353），按 RFC 6762 6.7 节单播回复给对方
		legacy := ua.Port != rn.r.port
		key := "m" + strconv.Itoa(ia.iface.Index) + "|" + questionKey(msg.Questions)
		if legacy {
			key = "u" + from.String() + "|" + questionKey(msg.Questions)
		}
		if !rn.limit.allow(key, time.Now()) {
			continue
		}
		for _, b := range pack(groups, legacy, msg.Header.ID, msg.Questions) {
			if legacy {
				rn.write(b, nil, from)
			} else {
				rn.write(b, &ia.iface, rn.group)
			}
		}
	}
}

// write 发送报文：ifc 非空时从该网卡发往组播地址。
func (rn *runner) write(b []byte, ifc *net.Interface, to net.Addr) {
	rn.wmu.Lock()
	defer rn.wmu.Unlock()
	if ifc != nil {
		if err := rn.pc.SetMulticastInterface(ifc); err != nil {
			return
		}
	}
	_, _ = rn.conn.WriteTo(b, to)
}

// broadcast 在每块网卡上主动发送 build 生成的记录。
func (rn *runner) broadcast(build func(z *zone, self []netip.Addr) []group) {
	z := rn.r.zone.Load()
	for _, ia := range rn.list() {
		for _, b := range pack(build(z, ia.self()), false, 0, nil) {
			rn.write(b, &ia.iface, rn.group)
		}
	}
}

// announce 在后台主动通告全部服务两次（间隔 1 秒），客户端无需等待下一次查询就能看到新服务或改动。
func (rn *runner) announce() {
	rn.wg.Add(1)
	go func() {
		defer rn.wg.Done()
		for i := 0; i < 2; i++ {
			if i > 0 {
				select {
				case <-rn.stop:
					return
				case <-time.After(time.Second):
				}
			}
			rn.broadcast(func(z *zone, self []netip.Addr) []group {
				gs := make([]group, 0, len(z.svcs))
				for _, v := range z.svcs {
					gs = append(gs, z.serviceGroup(v, self, recordTTL))
				}
				return gs
			})
		}
	}()
}

// goodbye 立即发送这些服务有效期为 0 的 PTR 记录，客户端随即从列表中移除。
func (rn *runner) goodbye(svcs []*svc) {
	if len(svcs) == 0 {
		return
	}
	rn.broadcast(func(*zone, []netip.Addr) []group {
		gs := make([]group, 0, len(svcs))
		for _, v := range svcs {
			gs = append(gs, group{answers: []dnsmessage.Resource{ptrRR(v.typ, v.inst, 0)}})
		}
		return gs
	})
}

func (rn *runner) close() {
	close(rn.stop)
	_ = rn.conn.Close()
	rn.wg.Wait()
}
