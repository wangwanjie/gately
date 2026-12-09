package easytier

import (
	"context"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/fwopen"
)

// TestMain 让测试不修改宿主机防火墙：即使以 root 身份在 Linux 上运行，自动放行也只得到“只支持 Linux”的失败结果。
func TestMain(m *testing.M) {
	fwopen.ForTesting()
	os.Exit(m.Run())
}

// TunName：填写了网卡名用填写的；Linux 上开启自动放行且未填写时按 key 生成固定名称；不创建网卡时为空。
func TestTunName(t *testing.T) {
	in := Instance{Key: "abc", Options: Options{DHCP: true, AutoFirewall: true}}
	got := in.TunName("linux")
	if !strings.HasPrefix(got, "et-") || len(got) != 11 || got != autoDevName("abc") || got == autoDevName("abd") {
		t.Fatalf("生成的网卡名 = %q", got)
	}
	if in.TunName("darwin") != "" || in.TunName("windows") != "" {
		t.Fatal("非 Linux 不应生成网卡名（macOS 只接受 utunN）")
	}
	in.DevName = "tun9"
	if in.TunName("linux") != "tun9" || in.TunName("darwin") != "tun9" {
		t.Fatal("应使用填写的网卡名")
	}
	in.DevName, in.AutoFirewall = "", false
	if in.TunName("linux") != "" {
		t.Fatal("未开启自动放行时由 EasyTier 决定")
	}
	in.AutoFirewall = true
	for _, o := range []Options{{NoTun: true, DHCP: true}, {DHCP: false}} {
		o.AutoFirewall = true
		if n := (&Instance{Key: "abc", Options: o}).TunName("linux"); n != "" {
			t.Fatalf("不创建网卡时网卡名应为空: %+v -> %q", o, n)
		}
	}
}

// firewallPorts：监听地址按传输层放行，回环监听不放行；有密钥时放行网卡，没有密钥时只放行端口；端口转发不放行。
func TestFirewallPorts(t *testing.T) {
	in := Instance{Key: "k", Options: Options{NetworkSecret: "s", DHCP: true, AutoFirewall: true,
		Listeners:    "tcp://0.0.0.0:11010\nudp://[::]:11010\nwg://192.168.1.2:11011\nws://127.0.0.1:11012",
		PortForwards: "tcp://0.0.0.0:2222/10.1.1.1:22"}}
	got := in.firewallPorts("et-1")
	want := []fwopen.Port{
		{Proto: "tcp", Port: 11010},
		{Proto: "udp", Port: 11010},
		{Proto: "udp", Port: 11011, Addr: "192.168.1.2"},
	}
	want = append(want, fwopen.ForIface("et-1")...)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
	in.NetworkSecret = ""
	if got := in.firewallPorts("et-1"); len(got) != 3 {
		t.Fatalf("没有密钥时不应放行网卡: %+v", got)
	}
}

// 开启自动放行的实例在 Linux 上以生成的网卡名启动；只切换开关且网卡名不变时不重启进程；实例显示网卡名与放行结果。
func TestAutoFirewallInstance(t *testing.T) {
	m, dir := newTestModule(t)
	installFakes(t, dir)
	m.goos = "linux"
	o := validOptions()
	o.Hostname = "self"
	o.AutoFirewall = true
	m.cfg.Instances = []Instance{{Key: "a", Name: "home", Enable: true, Options: o}}
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer m.Stop()
	waitFor(t, "core 启动", func() bool { return pidOf(m, "a") != 0 && readFile(dir, "self.args") != "" })
	name := autoDevName("a")
	if args := readFile(dir, "self.args"); !strings.Contains(args, "--dev-name="+name) {
		t.Fatalf("应以生成的网卡名启动: %s", args)
	}
	m.mu.Lock()
	v := m.instanceView(&m.cfg.Instances[0])
	m.mu.Unlock()
	if v.TunName != name || v.FirewallNoSecret {
		t.Fatalf("视图 = %+v", v)
	}
	waitFor(t, "放行结果", func() bool {
		m.mu.Lock()
		defer m.mu.Unlock()
		v := m.instanceView(&m.cfg.Instances[0])
		return v.FirewallFailed && strings.Contains(v.Firewall, "网卡 "+name)
	})

	// 填写网卡名后切换开关：网卡名不变，进程不重启
	m.mu.Lock()
	m.cfg.Instances[0].DevName = "tun7"
	m.applyLocked("a")
	m.mu.Unlock()
	waitFor(t, "以填写的网卡名重启", func() bool { return strings.Contains(readFile(dir, "self.args"), "--dev-name=tun7") })
	pid := pidOf(m, "a")
	m.mu.Lock()
	m.cfg.Instances[0].AutoFirewall = false
	m.applyLocked("a")
	v = m.instanceView(&m.cfg.Instances[0])
	m.mu.Unlock()
	if pidOf(m, "a") != pid {
		t.Fatal("只切换自动放行不应重启进程")
	}
	if v.Firewall != "" || v.TunName != "tun7" {
		t.Fatalf("关闭后不应显示放行结果: %+v", v)
	}

	// 没有密钥时提示虚拟网卡未放行
	m.mu.Lock()
	m.cfg.Instances[0].AutoFirewall = true
	m.cfg.Instances[0].NetworkSecret = ""
	m.applyLocked("a")
	v = m.instanceView(&m.cfg.Instances[0])
	m.mu.Unlock()
	if !v.FirewallNoSecret || v.Firewall == "" {
		t.Fatalf("应提示未放行网卡: %+v", v)
	}
}
