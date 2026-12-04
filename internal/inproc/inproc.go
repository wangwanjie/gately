// Package inproc 提供进程内的内存连接：协议分流把识别好的连接直接交给本机 Web 服务监听，
// 不经过本机回环套接字，也不必让 Web 服务多监听一个端口、再用 PROXY 协议传递访客地址。
//
// Web 服务监听运行时用 Listen 按监听 key 登记一个 net.Listener；分流规则用 Dial 取得连接的一端，
// 另一端从该 Listener 的 Accept 返回，对端地址是访客真实地址，Web 服务看到的与直接接入的连接一致。
// 连接由两条单向 net.Pipe 组成，保留半关闭（CloseWrite）与读写截止时间。
package inproc

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// ErrNoListener 表示目标监听未在运行（未启用、启动失败或已停止）。
var ErrNoListener = errors.New("目标 Web 监听未运行")

var (
	mu       sync.Mutex
	registry = map[string]*Listener{}
)

// Listener 接收 Dial 送来的连接，实现 net.Listener。
type Listener struct {
	key    string
	addr   net.Addr
	ch     chan net.Conn
	done   chan struct{}
	closed sync.Once
}

// Listen 以 key 登记监听。同一 key 已被占用时返回错误；addr 为 Accept 出的连接上报的本地地址（通常是该监听的主地址）。
func Listen(key string, addr net.Addr) (*Listener, error) {
	mu.Lock()
	defer mu.Unlock()
	if _, ok := registry[key]; ok {
		return nil, fmt.Errorf("进程内监听 %s 已存在", key)
	}
	l := &Listener{key: key, addr: addr, ch: make(chan net.Conn), done: make(chan struct{})}
	registry[key] = l
	return l, nil
}

// Accept 实现 net.Listener。
func (l *Listener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ch:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

// Close 实现 net.Listener，并撤销登记；等待中的 Dial 立即失败。
func (l *Listener) Close() error {
	l.closed.Do(func() {
		close(l.done)
		mu.Lock()
		if registry[l.key] == l {
			delete(registry, l.key)
		}
		mu.Unlock()
	})
	return nil
}

// Addr 实现 net.Listener。
func (l *Listener) Addr() net.Addr { return l.addr }

// Has 判断 key 对应的监听是否正在运行。
func Has(key string) bool {
	mu.Lock()
	defer mu.Unlock()
	_, ok := registry[key]
	return ok
}

// Dial 连接到 key 对应的监听，返回调用方持有的一端。client 为访客地址，作为监听一侧看到的对端地址；
// local 为监听一侧看到的本地地址，nil 时用监听自身的地址。监听一侧尚未 Accept 时阻塞，直到 ctx 取消或监听关闭。
func Dial(ctx context.Context, key string, client, local net.Addr) (net.Conn, error) {
	mu.Lock()
	l := registry[key]
	mu.Unlock()
	if l == nil {
		return nil, ErrNoListener
	}
	if local == nil {
		local = l.addr
	}
	caller, server := newPair(inprocAddr(key), client, local)
	select {
	case l.ch <- server:
		return caller, nil
	case <-l.done:
		_ = caller.Close()
		_ = server.Close()
		return nil, ErrNoListener
	case <-ctx.Done():
		_ = caller.Close()
		_ = server.Close()
		return nil, ctx.Err()
	}
}

// inprocAddr 是调用方一端看到的对端地址。
type inprocAddr string

func (a inprocAddr) Network() string { return "inproc" }
func (a inprocAddr) String() string  { return "inproc:" + string(a) }

// pairSeq 为每对连接分配唯一编号，见 conn.HopKey。
var pairSeq atomic.Uint64

// conn 由读方向与写方向两条 net.Pipe 组成。
type conn struct {
	r, w          net.Conn
	local, remote net.Addr
	once          sync.Once
	hopKey        string
}

// newPair 创建一对互联的连接：caller 看到的对端为 callerRemote，server 看到的本地与对端为 serverLocal、serverRemote。
func newPair(callerRemote, serverRemote, serverLocal net.Addr) (caller, server *conn) {
	// c2s：caller 写、server 读；s2c：server 写、caller 读
	c2sR, c2sW := net.Pipe()
	s2cR, s2cW := net.Pipe()
	// 两端共用同一个标识：调用方（协议分流）按它登记访问路径的一跳，Web 服务一侧按它追溯，
	// 内存连接没有本机回环套接字的端口可用来关联两端
	key := "inproc#" + strconv.FormatUint(pairSeq.Add(1), 10)
	caller = &conn{r: s2cR, w: c2sW, local: serverLocal, remote: callerRemote, hopKey: key}
	server = &conn{r: c2sR, w: s2cW, local: serverLocal, remote: serverRemote, hopKey: key}
	return caller, server
}

func (c *conn) Read(b []byte) (int, error)  { return c.r.Read(b) }
func (c *conn) Write(b []byte) (int, error) { return c.w.Write(b) }

// CloseWrite 半关闭写方向：对端读完已写入的数据后得到 EOF，本端仍可读。
func (c *conn) CloseWrite() error { return c.w.Close() }

func (c *conn) Close() error {
	c.once.Do(func() {
		_ = c.w.Close()
		_ = c.r.Close()
	})
	return nil
}

// HopKey 返回这对连接的唯一标识，供访问路径追溯（hops 包）关联两端：两端返回相同的值。
func (c *conn) HopKey() string { return c.hopKey }

func (c *conn) LocalAddr() net.Addr  { return c.local }
func (c *conn) RemoteAddr() net.Addr { return c.remote }

func (c *conn) SetDeadline(t time.Time) error {
	_ = c.r.SetReadDeadline(t)
	return c.w.SetWriteDeadline(t)
}
func (c *conn) SetReadDeadline(t time.Time) error  { return c.r.SetReadDeadline(t) }
func (c *conn) SetWriteDeadline(t time.Time) error { return c.w.SetWriteDeadline(t) }
