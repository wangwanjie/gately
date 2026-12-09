package tailscale

import (
	"os"
	"reflect"
	"testing"

	"github.com/wangwanjie/gately/internal/fwopen"
)

// TestMain 让测试不修改宿主机防火墙：即使以 root 身份在 Linux 上运行，自动放行也只得到“只支持 Linux”的失败结果。
func TestMain(m *testing.M) {
	fwopen.ForTesting()
	os.Exit(m.Run())
}

// 只有托管的内核模式实例放行网卡：默认 tailscale0，额外参数用 --tun 改名时取改后的名字；固定端口时放行 UDP 端口。
func TestFirewallPorts(t *testing.T) {
	in := Instance{Options: Options{ManageDaemon: true, AutoFirewall: true}}
	if got, want := in.firewallPorts(), fwopen.ForIface("tailscale0"); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
	in.Port = 41641
	in.DaemonExtraArgs = "--verbose=1 --tun=ts9"
	want := append(fwopen.ForIface("ts9"), fwopen.Port{Proto: "udp", Port: 41641})
	if got := in.firewallPorts(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
	in.DaemonExtraArgs = "-tun ts8"
	if in.tunName() != "ts8" {
		t.Fatalf("tun = %q", in.tunName())
	}
	in.DaemonExtraArgs = "--tun=userspace-networking"
	if in.firewallPorts() != nil {
		t.Fatal("额外参数改成用户态网络时不应放行")
	}
	in.DaemonExtraArgs = ""
	for _, o := range []Options{{ManageDaemon: true, Userspace: true}, {ManageDaemon: false}} {
		x := Instance{Options: o}
		if x.firewallPorts() != nil {
			t.Fatalf("用户态网络与外部守护进程不应放行: %+v", o)
		}
	}
	if !DefaultOptions().AutoFirewall {
		t.Fatal("新实例应默认开启自动放行")
	}
}
