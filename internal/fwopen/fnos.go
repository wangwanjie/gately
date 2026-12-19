package fwopen

// 飞牛 fnOS 系统防火墙：由 security_service 把 /usr/trim/etc/fw.conf 中的规则加载到挂在网卡上的 XDP 程序，
// 数据包在进入内核协议栈之前就被处理，nftables / iptables 中看不到也拦不住，只能改它自己的配置：
//   - 每个端口写一对规则（入站 flowdir 1 与出站 flowdir 0，与系统设置界面添加的规则相同），备注为 Gately 的规则注释，
//     对账时按备注识别；规则排在已有规则之后，用户自己添加的拒绝规则先生效；
//   - 改完配置后重启 security_service 让规则生效。它的 systemd 单元限制 2 秒内只能启动一次，
//     多个模块启动时接连放行，重启合并成一次并与上次重启间隔至少 5 秒；
//   - 规则总数有上限（见 fnosMaxRules），超过时整个防火墙会加载失败，写入前检查；
//   - 只有启用了防火墙且未命中规则的入站流量会被丢弃（rxfallback 为 false）时才需要放行。
// 虚拟网卡（组网程序）不经过 XDP，不需要写入；Docker bridge 网络中运行时看不到这个文件，不处理。

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/wangwanjie/gately/internal/demo"
)

// fnosKind 为飞牛系统防火墙对应的 target.Kind。
const fnosKind = "fnos"

// fnosConfPath 为飞牛防火墙配置文件，fnosServiceBin 为加载它的服务程序；测试时替换
var (
	fnosConfPath   = "/usr/trim/etc/fw.conf"
	fnosServiceBin = "/usr/trim/bin/security_service"
)

// fnosState 是读取到的飞牛防火墙配置：profiles 原样保留其他字段，修改只涉及 idx 指向的配置的 rules。
type fnosState struct {
	profiles []map[string]json.RawMessage
	idx      int
	rules    []map[string]json.RawMessage
	dirty    bool
	// raw 为读取时的文件内容，写回前比对，期间被系统设置页面改过时放弃本次写入，留到下一轮对账重读
	raw []byte
	// enabled 为防火墙是否启用，未启用时改规则不必重启 security_service
	enabled bool
}

// fnosAvailable 判断当前系统是否为启用了自带防火墙服务的飞牛 fnOS。
func fnosAvailable() bool {
	if _, err := os.Stat(fnosServiceBin); err != nil {
		return false
	}
	_, err := os.Stat(fnosConfPath)
	return err == nil
}

// loadFnos 读取飞牛防火墙配置，返回对应的 target 与其中的 Gately 规则。
func loadFnos() (*fnosState, target, []existing, error) {
	t := target{Kind: fnosKind, Family: "inet", Table: "fnos", Chain: "fw", Hook: "input", Policy: "accept"}
	raw, err := os.ReadFile(fnosConfPath)
	if err != nil {
		return nil, t, nil, fmt.Errorf("读取飞牛防火墙配置失败: %w", err)
	}
	st := &fnosState{raw: raw}
	if err := json.Unmarshal(raw, &st.profiles); err != nil || len(st.profiles) == 0 {
		return nil, t, nil, fmt.Errorf("解析飞牛防火墙配置 %s 失败", fnosConfPath)
	}
	// 使用 default 配置，没有时用第一个
	for i, p := range st.profiles {
		var name string
		if json.Unmarshal(p["profile"], &name) == nil && name == "default" {
			st.idx = i
			break
		}
	}
	p := st.profiles[st.idx]
	if r, ok := p["rules"]; ok && len(bytes.TrimSpace(r)) > 0 && string(bytes.TrimSpace(r)) != "null" {
		if err := json.Unmarshal(r, &st.rules); err != nil {
			return nil, t, nil, fmt.Errorf("解析飞牛防火墙规则失败: %w", err)
		}
	}
	var enable, rxFallback bool
	_ = json.Unmarshal(p["enable"], &enable)
	_ = json.Unmarshal(p["rxfallback"], &rxFallback)
	st.enabled = enable
	if enable && !rxFallback {
		t.Policy = "drop"
	}
	var have []existing
	seen := map[string]bool{}
	for _, r := range st.rules {
		memo := fnosMemo(r)
		if !strings.HasPrefix(memo, commentPrefix) || seen[memo] {
			continue
		}
		seen[memo] = true
		have = append(have, existing{Comment: memo, Ref: memo})
	}
	return st, t, have, nil
}

func fnosMemo(r map[string]json.RawMessage) string {
	var memo string
	_ = json.Unmarshal(r["memo"], &memo)
	return memo
}

func fnosPriority(r map[string]json.RawMessage) int {
	var n int
	_ = json.Unmarshal(r["priority"], &n)
	return n
}

// fnosProto 为规则的 pro 字段：0 为全部协议，1 为 TCP，2 为 UDP。
func fnosProto(proto string) int {
	if proto == "udp" {
		return 2
	}
	return 1
}

// fnosRule 生成放行一个端口（或一段连续端口）的一条规则，flowdir 1 为入站、0 为出站。
// 监听地址与地址族不写入：飞牛规则中的地址是对端地址，限定不了本机的监听地址。
func fnosRule(c string, p Port, flowdir, priority int) map[string]json.RawMessage {
	ports := map[string]any{"type": 0, "ranges": map[string]any{
		"ports": []int{p.Port}, "range": map[string]int{"from": 0, "to": 0}, "process": []any{},
	}}
	if p.last() > p.Port {
		ports = map[string]any{"type": 1, "ranges": map[string]any{
			"ports": []int{}, "range": map[string]int{"from": p.Port, "to": p.last()}, "process": []any{},
		}}
	}
	fields := map[string]any{
		"ifname":  "ALL",
		"flowdir": flowdir,
		"ports":   ports,
		"pro":     fnosProto(p.Proto),
		"ips": map[string]any{
			"type": 0, "ip": "[::0.0.0.0]", "cidr": map[string]any{"net": "", "len": 0}, "country": "",
		},
		"allow":    true,
		"priority": priority,
		"memo":     c,
		"enable":   true,
	}
	out := make(map[string]json.RawMessage, len(fields))
	for k, v := range fields {
		b, _ := json.Marshal(v)
		out[k] = b
	}
	return out
}

// fnosMaxRules 为写入后规则总数的上限：fnOS 1.2 实测 99 条以内正常，100 条时规则写不进内核，
// 超过 100 条整个防火墙加载失败，留出余量。
const fnosMaxRules = 96

// add 在已有规则之后追加入站与出站两条规则，总数会超过上限时不写入。
func (st *fnosState) add(c string, p Port) error {
	if len(st.rules)+2 > fnosMaxRules {
		return fmt.Errorf("飞牛防火墙规则数已达上限（%d 条），无法再放行，请在系统设置中删除不用的规则或手动合并端口", fnosMaxRules)
	}
	next := 0
	for _, r := range st.rules {
		if n := fnosPriority(r) + 1; n > next {
			next = n
		}
	}
	st.rules = append(st.rules, fnosRule(c, p, 1, next), fnosRule(c, p, 0, next+1))
	st.dirty = true
	return nil
}

// del 删除备注为 c 的全部规则。
func (st *fnosState) del(c string) {
	kept := st.rules[:0]
	for _, r := range st.rules {
		if fnosMemo(r) == c {
			st.dirty = true
			continue
		}
		kept = append(kept, r)
	}
	st.rules = kept
}

// save 按原顺序重新编号优先级后写回配置文件（先写临时文件再改名，security_service 不会读到半个文件）。
func (st *fnosState) save() error {
	sort.SliceStable(st.rules, func(i, j int) bool { return fnosPriority(st.rules[i]) < fnosPriority(st.rules[j]) })
	for i, r := range st.rules {
		r["priority"] = json.RawMessage(fmt.Sprint(i))
	}
	rules := st.rules
	if rules == nil {
		rules = []map[string]json.RawMessage{}
	}
	b, err := json.Marshal(rules)
	if err != nil {
		return err
	}
	st.profiles[st.idx]["rules"] = b
	out, err := json.Marshal(st.profiles)
	if err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if fi, err := os.Stat(fnosConfPath); err == nil {
		mode = fi.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(fnosConfPath), ".fw.conf.gately-*")
	if err != nil {
		return fmt.Errorf("写入飞牛防火墙配置失败: %w", err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(out); err != nil {
		tmp.Close()
		return fmt.Errorf("写入飞牛防火墙配置失败: %w", err)
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	// 落盘后再改名，断电时不会留下空文件
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	// 读取之后文件被系统设置页面改过：放弃本次写入，避免覆盖用户刚保存的规则，下一轮对账会重新读取
	if cur, err := os.ReadFile(fnosConfPath); err != nil || !bytes.Equal(cur, st.raw) {
		return errFnosChanged
	}
	if err := os.Rename(tmp.Name(), fnosConfPath); err != nil {
		return fmt.Errorf("写入飞牛防火墙配置失败: %w", classify(err.Error()))
	}
	st.dirty = false
	st.raw = out
	return nil
}

// errFnosChanged 表示飞牛防火墙配置在本轮对账读取后被其他程序修改。
var errFnosChanged = errors.New("飞牛防火墙配置在读取后被修改，将在下一轮重新放行")

// fnosReloader 合并接连的重启请求，并保证两次重启间隔不小于 gap：coalesce 为合并接连修改的等待时间，
// restart 让 security_service 重新加载配置（测试时替换）。
type fnosReloader struct {
	gap, coalesce time.Duration
	restart       func(context.Context) error

	mu      sync.Mutex
	last    time.Time
	pending bool
}

var fnosReload = &fnosReloader{gap: 5 * time.Second, coalesce: time.Second, restart: restartSecurityService}

func (r *fnosReloader) request() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pending {
		return
	}
	r.pending = true
	delay := r.coalesce
	if wait := r.gap - time.Since(r.last); wait > delay {
		delay = wait
	}
	time.AfterFunc(delay, func() {
		// 重启前清除标记：重启期间写入的修改会再安排一次重启（间隔 gap），不会丢失
		r.mu.Lock()
		r.pending = false
		r.last = time.Now()
		r.mu.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := r.restart(ctx); err != nil {
			log.Printf("飞牛防火墙规则已写入，但重启 security_service 失败（可在系统设置的防火墙页面保存一次使其生效）: %v", err)
		}
	})
}

func restartSecurityService(ctx context.Context) error {
	if err := demo.Check(); err != nil {
		return err
	}
	bin, err := exec.LookPath("systemctl")
	if err != nil {
		return errors.New("没有找到 systemctl")
	}
	// 之前的重启过快被 systemd 拒绝时，先清除失败状态
	_ = exec.CommandContext(ctx, bin, "reset-failed", "security_service").Run()
	out, err := exec.CommandContext(ctx, bin, "restart", "security_service").CombinedOutput()
	if err != nil {
		msg := string(bytes.TrimSpace(out))
		if msg == "" {
			msg = err.Error()
		}
		return classify(msg)
	}
	return nil
}
