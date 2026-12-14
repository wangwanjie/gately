package stun

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/wangwanjie/gately/internal/banlist"
	"github.com/wangwanjie/gately/internal/iplist"
	"github.com/wangwanjie/gately/internal/l4proxy"
	"github.com/wangwanjie/gately/internal/netpipe"
	"github.com/wangwanjie/gately/internal/reuseport"
	stunproto "github.com/wangwanjie/gately/internal/stun"
)

// defaultMaxUDPSessions 为规则未设置最大连接数时 UDP 会话数的上限，与 TCP 的默认最大连接数一致
const defaultMaxUDPSessions = 256

// udpBufPool 为会话读回包用的缓冲池：会话在等待回包期间不占用缓冲，只在目标有数据可读时借出，转发完立即归还。
// 公网通道端口遇到变换来源端口或伪造来源的数据包时会建立大量只有一个包的会话，常驻缓冲会让每个会话多占 64 KB 直到空闲超时
var udpBufPool = sync.Pool{New: func() any {
	b := make([]byte, 64*1024)
	return &b
}}

// udpDispatcher 读取通道端口上的所有数据包：STUN 响应交给等待者，其余转发给目标。
type udpDispatcher struct {
	r  *runner
	pc net.PacketConn

	mu      sync.Mutex
	waiters map[stunproto.TxID]chan []byte
	token   []byte
	tokenCh chan struct{}

	sessMu   sync.Mutex
	sessions map[string]*udpSession
	// full 为会话数达到上限时警告的节流
	full l4proxy.WarnThrottle
	wg   sync.WaitGroup
}

type udpSession struct {
	conn       net.Conn
	lastActive atomic.Int64
}

// sessionUDP 建立一次 UDP 穿透会话。UDP 的 NAT 映射通过周期性 STUN 请求维持。
func (r *runner) sessionUDP(ctx context.Context) error {
	bindIP, err := r.rule.Bind.resolveBindIP()
	if err != nil {
		return err
	}
	sctx, cancel := context.WithCancel(ctx)
	defer cancel()
	timeout := time.Duration(r.rule.StunTimeout) * time.Millisecond
	listenIP := bindIP
	if listenIP == "" {
		listenIP = "0.0.0.0"
	}
	pc, err := reuseport.ListenPacket(sctx, "udp4", net.JoinHostPort(listenIP, strconv.Itoa(r.port)))
	if err != nil {
		return fmt.Errorf("监听通道端口失败: %w", err)
	}
	r.port = pc.LocalAddr().(*net.UDPAddr).Port
	r.mu.Lock()
	r.state.LocalAddr = net.JoinHostPort(listenIP, strconv.Itoa(r.port))
	r.mu.Unlock()

	d := &udpDispatcher{r: r, pc: pc, waiters: map[stunproto.TxID]chan []byte{}, sessions: map[string]*udpSession{}}
	d.wg.Add(1)
	go d.readLoop(sctx)
	defer func() {
		cancel()
		pc.Close()
		d.closeSessions()
		d.wg.Wait()
	}()

	r.openFirewall()
	unmap := r.mapPort(sctx, "udp", r.port)
	defer unmap()
	pub, err := d.query(sctx, timeout)
	if err != nil {
		return err
	}
	pm := &publicMapping{r: r, proto: "udp"}
	defer pm.close()
	pm.update(sctx, pub)

	if !r.rule.DisableCheck {
		// UDP 回环（hairpin）在很多 NAT 上不受支持，检测失败只告警
		if err := d.selfCheck(pub, timeout); err != nil {
			r.log.Warnf("UDP 通道自检未通过（部分网络不支持回环，可忽略）: %v", err)
		}
	}
	r.publish(ctx, pub)

	hb := time.NewTicker(time.Duration(r.rule.HeartbeatInterval) * time.Millisecond)
	defer hb.Stop()
	failures := 0
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-hb.C:
			np, err := d.query(sctx, timeout)
			if err != nil {
				failures++
				r.log.Warnf("UDP 心跳失败(%d/%d): %v", failures, maxCheckFailures, err)
				if failures >= maxCheckFailures {
					return errors.New("连续 UDP 心跳失败")
				}
				continue
			}
			failures = 0
			if np != pub {
				r.log.Warnf("公网地址改变: %s -> %s", pub, np)
				pub = np
				pm.update(sctx, pub)
				r.publish(ctx, pub)
			}
		}
	}
}

// query 依次向 STUN 服务器发送 Binding 请求，响应由 readLoop 分发。
func (d *udpDispatcher) query(ctx context.Context, timeout time.Duration) (netip.AddrPort, error) {
	var errs []error
	for _, server := range d.r.orderedServers() {
		ua, err := net.ResolveUDPAddr("udp4", server)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", server, err))
			continue
		}
		req, id := stunproto.NewBindingRequest()
		ch := make(chan []byte, 1)
		d.mu.Lock()
		d.waiters[id] = ch
		d.mu.Unlock()
		_, err = d.pc.WriteTo(req, ua)
		var resp []byte
		if err == nil {
			select {
			case resp = <-ch:
			case <-time.After(timeout):
				err = errors.New("超时")
			case <-ctx.Done():
				err = ctx.Err()
			}
		}
		d.mu.Lock()
		delete(d.waiters, id)
		d.mu.Unlock()
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", server, err))
			if ctx.Err() != nil {
				break
			}
			continue
		}
		ap, err := stunproto.ParseBindingResponse(resp, id)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", server, err))
			continue
		}
		d.r.rememberServer(server)
		return netip.AddrPortFrom(ap.Addr().Unmap(), ap.Port()), nil
	}
	return netip.AddrPort{}, fmt.Errorf("所有 STUN 服务器查询失败: %w", errors.Join(errs...))
}

// selfCheck 从另一个套接字向自身公网地址发送随机令牌，确认能收到。
func (d *udpDispatcher) selfCheck(pub netip.AddrPort, timeout time.Duration) error {
	token := make([]byte, 16)
	_, _ = rand.Read(token)
	ch := make(chan struct{}, 1)
	d.mu.Lock()
	d.token, d.tokenCh = token, ch
	d.mu.Unlock()
	defer func() {
		d.mu.Lock()
		d.token, d.tokenCh = nil, nil
		d.mu.Unlock()
	}()
	c, err := net.Dial("udp4", pub.String())
	if err != nil {
		return err
	}
	defer c.Close()
	for i := 0; i < 3; i++ {
		_, _ = c.Write(token)
		select {
		case <-ch:
			return nil
		case <-time.After(timeout / 3):
		}
	}
	return errors.New("未收到回环数据包")
}

func (d *udpDispatcher) readLoop(ctx context.Context) {
	defer d.wg.Done()
	buf := make([]byte, 64*1024)
	for {
		n, from, err := d.pc.ReadFrom(buf)
		if err != nil {
			return
		}
		pkt := buf[:n]
		if id, ok := stunproto.MessageTxID(pkt); ok {
			d.mu.Lock()
			ch := d.waiters[id]
			d.mu.Unlock()
			if ch != nil {
				select {
				case ch <- append([]byte{}, pkt...):
				default:
				}
				continue
			}
		}
		d.mu.Lock()
		if d.token != nil && bytes.Equal(pkt, d.token) {
			select {
			case d.tokenCh <- struct{}{}:
			default:
			}
			d.mu.Unlock()
			continue
		}
		d.mu.Unlock()
		// 不转发被封禁地址的数据包
		if d.r.rule.DisableForward || banlist.Default.BannedAddr(from) {
			continue
		}
		// 再按来源 IP 名单判断；名单每个数据包都判断，名单变化后已有会话的上行也立即被拦下。
		// 敲门只在新建会话时检查（见 forward），授权到期后已有会话照常转发，与防火墙拦截保持已建立连接一致
		reason := d.r.filter.Load().Reason(from)
		if reason == iplist.DenyList {
			d.r.stats.denied.Add(1)
			continue
		}
		d.forward(ctx, from, pkt, reason == iplist.DenyKnock)
	}
}

// forward 把数据包转发到来源对应的会话，没有会话时新建；noKnock 为 true 表示来源没有有效的敲门授权，不新建会话。
func (d *udpDispatcher) forward(ctx context.Context, from net.Addr, pkt []byte, noKnock bool) {
	key := from.String()
	// 会话数上限取规则的最大连接数，未设置时用默认值，避免变换来源端口的数据包无限新建会话
	maxSessions := d.r.rule.MaxConnections
	if maxSessions <= 0 {
		maxSessions = defaultMaxUDPSessions
	}
	d.sessMu.Lock()
	s := d.sessions[key]
	if s == nil && noKnock {
		d.sessMu.Unlock()
		d.r.stats.denied.Add(1)
		return
	}
	if s == nil {
		if len(d.sessions) >= maxSessions {
			d.sessMu.Unlock()
			d.warnFull(maxSessions, key)
			return
		}
		// 拨号（可能需要解析域名）放到锁外；只有读循环会新建会话，解锁期间不会出现重复会话
		d.sessMu.Unlock()
		var conn net.Conn
		var err error
		for _, host := range d.r.rule.TargetAddresses {
			conn, err = net.Dial("udp", net.JoinHostPort(host, strconv.Itoa(d.r.rule.TargetPort)))
			if err == nil {
				break
			}
		}
		if conn == nil {
			d.r.log.Warnf("%s 建立 UDP 会话失败: %v", key, err)
			return
		}
		d.sessMu.Lock()
		if ctx.Err() != nil {
			d.sessMu.Unlock()
			conn.Close()
			return
		}
		if len(d.sessions) >= maxSessions {
			d.sessMu.Unlock()
			conn.Close()
			d.warnFull(maxSessions, key)
			return
		}
		s = &udpSession{conn: conn}
		s.lastActive.Store(time.Now().UnixNano())
		d.sessions[key] = s
		d.r.stats.active.Add(1)
		d.r.stats.total.Add(1)
		d.wg.Add(1)
		go d.pump(ctx, from, key, s)
	}
	d.sessMu.Unlock()
	s.lastActive.Store(time.Now().UnixNano())
	if n, err := s.conn.Write(pkt); err == nil {
		d.r.stats.in.Add(int64(n))
	}
}

// warnFull 记录会话数达到上限而丢弃数据包的警告，每 10 秒最多一条。
func (d *udpDispatcher) warnFull(maxSessions int, key string) {
	warn, more := d.full.Allow(time.Now())
	if !warn {
		return
	}
	if more > 0 {
		d.r.log.Warnf("%s UDP 会话数达到上限 %d，丢弃 %s 的数据包（此前 10 秒内另有 %d 个数据包因此被丢弃）", d.pc.LocalAddr(), maxSessions, key, more)
	} else {
		d.r.log.Warnf("%s UDP 会话数达到上限 %d，丢弃 %s 的数据包", d.pc.LocalAddr(), maxSessions, key)
	}
}

// pump 把目标的回包发回客户端，空闲超时后关闭会话。
// 先不带缓冲地等到目标连接可读（见 netpipe.WaitReadable），再从池中借缓冲读取并转发：等待回包的会话只占一个协程，不占读缓冲。
func (d *udpDispatcher) pump(ctx context.Context, client net.Addr, key string, s *udpSession) {
	defer d.wg.Done()
	defer d.r.stats.active.Add(-1)
	defer func() {
		d.sessMu.Lock()
		if d.sessions[key] == s {
			delete(d.sessions, key)
		}
		d.sessMu.Unlock()
		s.conn.Close()
	}()
	idle := time.Duration(d.r.rule.UDPSessionTimeout) * time.Second
	if idle <= 0 {
		idle = 60 * time.Second
	}
	var raw syscall.RawConn
	if sc, ok := s.conn.(syscall.Conn); ok {
		raw, _ = sc.SyscallConn()
	}
	for {
		_ = s.conn.SetReadDeadline(time.Now().Add(idle))
		var err error
		if raw != nil {
			err = netpipe.WaitReadable(raw)
		}
		n := 0
		var bp *[]byte
		if err == nil {
			bp = udpBufPool.Get().(*[]byte)
			n, err = s.conn.Read(*bp)
		}
		if err != nil {
			if bp != nil {
				udpBufPool.Put(bp)
			}
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() && ctx.Err() == nil &&
				time.Since(time.Unix(0, s.lastActive.Load())) < idle {
				continue
			}
			return
		}
		s.lastActive.Store(time.Now().UnixNano())
		_, err = d.pc.WriteTo((*bp)[:n], client)
		udpBufPool.Put(bp)
		if err != nil {
			return
		}
		d.r.stats.out.Add(int64(n))
	}
}

func (d *udpDispatcher) closeSessions() {
	d.sessMu.Lock()
	for _, s := range d.sessions {
		s.conn.Close()
	}
	d.sessMu.Unlock()
}
