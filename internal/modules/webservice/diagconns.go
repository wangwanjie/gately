package webservice

import (
	"context"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"
)

// 站点体检自己拨出的连接按拨出连接的本地地址登记，这正是 Web 服务看到的 TCP 对端。
// Web 服务据此不把这些连接上的请求与 TLS 握手失败交给入侵防护：监听绑定本机的局域网地址时，
// 体检请求的来源是本机自己的局域网地址，入侵防护没有开启“忽略内网地址”时，
// 对未知域名或缺少证书的站点连续体检会被当作路径探测或异常握手，把本机地址封禁。
var diagConns sync.Map

// diagLinger 是连接关闭后登记继续保留的时间：服务端在响应写出之后才上报这次请求，
// 体检读完响应头就关闭连接，立即撤销会让上报时已查不到登记。
// 用原子值保存：测试会临时缩短它，而先前创建的连接可能正在别的 goroutine 里关闭并读取它。
var diagLinger atomic.Int64

func init() {
	diagLinger.Store(int64(3 * time.Second))
}

// isDiagPeer 判断 TCP 对端（ip:port）是否为站点体检拨出的连接。
func isDiagPeer(remote string) bool {
	ap, err := netip.ParseAddrPort(remote)
	if err != nil {
		return false
	}
	_, ok := diagConns.Load(netip.AddrPortFrom(ap.Addr().Unmap(), ap.Port()))
	return ok
}

// diagDial 拨号并登记连接，关闭后延迟撤销登记。
func diagDial(ctx context.Context, network, addr string) (net.Conn, error) {
	c, err := (&net.Dialer{}).DialContext(ctx, network, addr)
	if err != nil {
		return nil, err
	}
	ap, err := netip.ParseAddrPort(c.LocalAddr().String())
	if err != nil {
		return c, nil
	}
	dc := &diagConn{Conn: c, key: netip.AddrPortFrom(ap.Addr().Unmap(), ap.Port())}
	diagConns.Store(dc.key, dc)
	return dc, nil
}

// diagConn 在关闭时延迟撤销登记。
type diagConn struct {
	net.Conn
	key  netip.AddrPort
	once sync.Once
}

func (c *diagConn) Close() error {
	c.once.Do(func() {
		// 只撤销自己的登记：延迟期间同一本地端口被新的体检连接复用时保留新登记
		time.AfterFunc(time.Duration(diagLinger.Load()), func() { diagConns.CompareAndDelete(c.key, c) })
	})
	return c.Conn.Close()
}
