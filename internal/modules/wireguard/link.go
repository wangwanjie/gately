package wireguard

import (
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/wangwanjie/gately/internal/logbuf"
)

// link 是一个已创建的 WireGuard 网卡。
type link interface {
	// Name 为实际的网卡名（macOS 上为系统分配的 utunN）
	Name() string
	// Kind 为 kernel 或 userspace
	Kind() string
	// Close 删除网卡
	Close() error
}

// linkSpec 是创建网卡所需的参数。
type linkSpec struct {
	Name   string
	MTU    int
	Driver string
	Log    *logbuf.Logger
}

// errLinkExists 表示同名网卡已存在且不是 Gately 创建的。
var errLinkExists = errors.New("exists")

// ifaceExists 判断系统中是否已有该网卡。
func ifaceExists(name string) bool {
	_, err := net.InterfaceByName(name)
	return err == nil
}

// ownedLinks 记录 Gately 创建的内核网卡名：内核网卡在进程退出后仍然存在，下次启动时据此清理，
// 并且只删除记录中的网卡，不误删系统里已有的同名网卡。用户态网卡随进程退出消失，不需要记录。
type ownedLinks struct {
	mu    sync.Mutex
	path  string
	names map[string]bool
}

func newOwnedLinks(dir string) *ownedLinks {
	o := &ownedLinks{names: map[string]bool{}}
	if dir != "" {
		o.path = filepath.Join(dir, "wireguard", "links.json")
		if data, err := os.ReadFile(o.path); err == nil {
			var list []string
			if json.Unmarshal(data, &list) == nil {
				for _, n := range list {
					o.names[n] = true
				}
			}
		}
	}
	return o
}

func (o *ownedLinks) has(name string) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.names[name]
}

func (o *ownedLinks) list() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	out := make([]string, 0, len(o.names))
	for n := range o.names {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func (o *ownedLinks) set(name string, owned bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.names[name] == owned {
		return
	}
	if owned {
		o.names[name] = true
	} else {
		delete(o.names, name)
	}
	o.saveLocked()
}

func (o *ownedLinks) saveLocked() {
	if o.path == "" {
		return
	}
	list := make([]string, 0, len(o.names))
	for n := range o.names {
		list = append(list, n)
	}
	sort.Strings(list)
	data, _ := json.Marshal(list)
	if err := os.MkdirAll(filepath.Dir(o.path), 0o700); err != nil {
		return
	}
	_ = os.WriteFile(o.path, data, 0o600)
}

// netConfig 是写入网卡的地址与路由。
type netConfig struct {
	Addrs  []netip.Prefix
	Routes []netip.Prefix
	MTU    int
}
