package mdns

import (
	"net"
	"net/netip"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

func q(name string, t dnsmessage.Type) dnsmessage.Question {
	return dnsmessage.Question{Name: dnsmessage.MustNewName(name), Type: t, Class: dnsmessage.ClassINET}
}

// flatten 把回答拆成「类型 名称」列表，便于断言。
func flatten(gs []group) (answers, extras []string) {
	for _, g := range gs {
		for _, rr := range g.answers {
			answers = append(answers, rr.Header.Type.String()+" "+rr.Header.Name.String())
		}
		for _, rr := range g.extras {
			extras = append(extras, rr.Header.Type.String()+" "+rr.Header.Name.String())
		}
	}
	return
}

func testZone() *zone {
	return buildZone("nas", map[string][]Service{
		"webdav": {{Instance: "家里 NAS", Type: "_webdav._tcp", Port: 18800, TXT: []string{"path=/"}}},
		"ftp":    {{Instance: "家里 NAS", Type: "_ftp._tcp", Port: 21}},
		"panel": {
			{Instance: "Jellyfin", Type: "_http._tcp", Port: 8096, Target: "192.168.1.20", TXT: []string{"path=/web"}},
			{Instance: "Jellyfin", Type: "_http._tcp", Port: 8097, Target: "nas2.example.com"},
			{Instance: "v6", Type: "_https._tcp", Port: 443, Target: "[fd00::5]"},
			{Instance: "坏地址", Type: "_http._tcp", Port: 80, Target: "127.0.0.1"},
			{Instance: "坏类型", Type: "http", Port: 80},
		},
	})
}

func TestAnswerPTR(t *testing.T) {
	z := testZone()
	self := []netip.Addr{netip.MustParseAddr("192.168.1.2")}
	a, e := flatten(z.answer([]dnsmessage.Question{q("_WebDAV._tcp.local.", dnsmessage.TypePTR)}, self))
	if strings.Join(a, ",") != "TypePTR _webdav._tcp.local." {
		t.Fatalf("answers = %v", a)
	}
	want := "TypeSRV 家里 NAS._webdav._tcp.local.,TypeTXT 家里 NAS._webdav._tcp.local.,TypeA nas.local."
	if strings.Join(e, ",") != want {
		t.Fatalf("extras = %v", e)
	}
	// 同类型重名的服务自动加后缀；代理主机附带其地址，其他主机名不附带地址
	a, e = flatten(z.answer([]dnsmessage.Question{q("_http._tcp.local.", dnsmessage.TypePTR)}, self))
	if len(a) != 2 {
		t.Fatalf("answers = %v（无效地址与类型应被忽略）", a)
	}
	joined := strings.Join(e, ",")
	if !strings.Contains(joined, "TypeSRV Jellyfin (2)._http._tcp.local.") || !strings.Contains(joined, "TypeA gately-192-168-1-20.local.") {
		t.Fatalf("extras = %v", e)
	}
	if strings.Contains(joined, "nas2.example.com") {
		t.Fatalf("不应为其他主机名附带地址: %v", e)
	}
}

func TestAnswerOthers(t *testing.T) {
	z := testZone()
	self := []netip.Addr{netip.MustParseAddr("10.0.0.2")}
	a, _ := flatten(z.answer([]dnsmessage.Question{q(servicesMeta, dnsmessage.TypePTR)}, self))
	if len(a) != 4 {
		t.Fatalf("服务类型枚举 = %v", a)
	}
	a, e := flatten(z.answer([]dnsmessage.Question{q("家里 nas._ftp._tcp.local.", dnsmessage.TypeSRV)}, self))
	if strings.Join(a, ",") != "TypeSRV 家里 NAS._ftp._tcp.local.,TypeTXT 家里 NAS._ftp._tcp.local." || strings.Join(e, ",") != "TypeA nas.local." {
		t.Fatalf("SRV 查询: %v %v", a, e)
	}
	a, _ = flatten(z.answer([]dnsmessage.Question{q("NAS.local.", dnsmessage.TypeA)}, self))
	if strings.Join(a, ",") != "TypeA nas.local." {
		t.Fatalf("A 查询: %v", a)
	}
	a, _ = flatten(z.answer([]dnsmessage.Question{q("gately-fd00--5.local.", dnsmessage.TypeAAAA)}, self))
	if strings.Join(a, ",") != "TypeAAAA gately-fd00--5.local." {
		t.Fatalf("AAAA 查询: %v", a)
	}
	if gs := z.answer([]dnsmessage.Question{q("_smb._tcp.local.", dnsmessage.TypePTR)}, self); len(gs) != 0 {
		t.Fatalf("未登记的类型不应回答: %v", gs)
	}
}

func TestPackSplitsAndLegacy(t *testing.T) {
	var list []Service
	for i := 0; i < 60; i++ {
		list = append(list, Service{Instance: strings.Repeat("x", 40), Type: "_http._tcp", Port: 80 + i, TXT: []string{"path=/" + strings.Repeat("p", 50)}})
	}
	z := buildZone("nas", map[string][]Service{"panel": list})
	if len(z.svcs) != 60 {
		t.Fatalf("services = %d", len(z.svcs))
	}
	qs := []dnsmessage.Question{q("_http._tcp.local.", dnsmessage.TypePTR)}
	pkts := pack(z.answer(qs, []netip.Addr{netip.MustParseAddr("192.168.1.2")}), true, 77, qs)
	if len(pkts) < 2 {
		t.Fatalf("应拆成多个报文，得到 %d 个", len(pkts))
	}
	total := 0
	for _, b := range pkts {
		if len(b) > maxPacket {
			t.Fatalf("报文 %d 字节超出上限", len(b))
		}
		var m dnsmessage.Message
		if err := m.Unpack(b); err != nil {
			t.Fatal(err)
		}
		if m.Header.ID != 77 || len(m.Questions) != 1 {
			t.Fatalf("单播回复应带原 ID 与问题: %+v", m.Header)
		}
		for _, rr := range append(m.Answers, m.Additionals...) {
			if rr.Header.TTL > legacyTTL || rr.Header.Class&cacheFlush != 0 {
				t.Fatalf("单播回复的记录: %+v", rr.Header)
			}
		}
		total += len(m.Answers)
	}
	if total != 60 {
		t.Fatalf("回答总数 = %d", total)
	}
}

func TestNames(t *testing.T) {
	if err := ValidateName("家里的 NAS"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"a.b", "a\nb", strings.Repeat("汉", 22)} {
		if ValidateName(bad) == nil {
			t.Errorf("ValidateName(%q) 应失败", bad)
		}
	}
	if got := cleanInstance(" a.b\x01 "); got != "a-b" {
		t.Errorf("cleanInstance = %q", got)
	}
	if got := truncateBytes(strings.Repeat("汉", 30), MaxNameBytes); len(got) != 63 {
		t.Errorf("截断后 %d 字节", len(got))
	}
	if n := DefaultName(); !strings.HasSuffix(n, " (Gately)") || len(n) > MaxNameBytes {
		t.Errorf("DefaultName = %q", n)
	}
}

// localIPv4 返回一个非回环的本机 IPv4 地址，没有时跳过测试。
func localIPv4(t *testing.T) netip.Addr {
	ifaces, _ := net.Interfaces()
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagMulticast == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		if ps := ifacePrefixes(&ifc); len(ps) > 0 {
			return ps[0].Addr()
		}
	}
	t.Skip("没有可组播的 IPv4 网卡")
	return netip.Addr{}
}

// TestResponderLegacyQuery 在随机端口上启动响应器，从本机网卡地址发出单播查询并检查回答，
// 再撤销服务确认响应器关闭端口。
// 同一回复键 1 秒内只允许一次；记录满时清掉过期的，仍满则拒绝新的键。
func TestReplyLimiter(t *testing.T) {
	var l replyLimiter
	now := time.Now()
	if !l.allow("a", now) || l.allow("a", now.Add(500*time.Millisecond)) || !l.allow("b", now) {
		t.Fatal("同一键 1 秒内应只允许一次，不同键互不影响")
	}
	if !l.allow("a", now.Add(time.Second)) {
		t.Fatal("满 1 秒后应再次允许")
	}
	for i := 0; len(l.last) < replyLimiterCap; i++ {
		l.last[strconv.Itoa(i)] = now
	}
	if l.allow("new", now) {
		t.Fatal("记录满且都未过期时应拒绝新的键")
	}
	if !l.allow("new", now.Add(2*time.Second)) || len(l.last) != 1 {
		t.Fatalf("过期记录应被清掉: %d", len(l.last))
	}
}

func TestResponderLegacyQuery(t *testing.T) {
	ip := localIPv4(t)
	probe, err := net.ListenPacket("udp4", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.LocalAddr().(*net.UDPAddr).Port
	probe.Close()
	r := &Responder{owners: map[string][]Service{}, port: port, hostLabel: "gately-test"}
	if err := r.Set("webdav", []Service{{Instance: "测试", Type: "_webdav._tcp", Port: 18800, TXT: []string{"path=/"}}}); err != nil {
		t.Skipf("无法启动响应器: %v", err)
	}
	defer r.Set("webdav", nil)

	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: ip.AsSlice()})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	qm := dnsmessage.Message{Header: dnsmessage.Header{ID: 42}, Questions: []dnsmessage.Question{q("_webdav._tcp.local.", dnsmessage.TypePTR)}}
	b, _ := qm.Pack()
	if _, err := c.WriteToUDP(b, &net.UDPAddr{IP: ip.AsSlice(), Port: port}); err != nil {
		t.Fatal(err)
	}
	_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
	buf := make([]byte, 2048)
	n, _, err := c.ReadFromUDP(buf)
	if err != nil {
		t.Fatalf("没有收到回答: %v", err)
	}
	var m dnsmessage.Message
	if err := m.Unpack(buf[:n]); err != nil {
		t.Fatal(err)
	}
	if m.Header.ID != 42 || len(m.Answers) != 1 {
		t.Fatalf("回答: %+v", m)
	}
	ptr := m.Answers[0].Body.(*dnsmessage.PTRResource)
	if ptr.PTR.String() != "测试._webdav._tcp.local." {
		t.Fatalf("PTR = %s", ptr.PTR)
	}
	var gotA bool
	for _, rr := range m.Additionals {
		if a, ok := rr.Body.(*dnsmessage.AResource); ok && netip.AddrFrom4(a.A) == ip {
			gotA = true
		}
	}
	if !gotA {
		t.Fatalf("附加记录中应有本机地址 %s: %+v", ip, m.Additionals)
	}

	// 1 秒内重复的同一查询不再回复
	if _, err := c.WriteToUDP(b, &net.UDPAddr{IP: ip.AsSlice(), Port: port}); err != nil {
		t.Fatal(err)
	}
	_ = c.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	if _, _, err := c.ReadFromUDP(buf); err == nil {
		t.Fatal("1 秒内重复的查询不应回复")
	}

	if err := r.Set("webdav", nil); err != nil {
		t.Fatal(err)
	}
	if r.run != nil {
		t.Fatal("服务全部撤销后应关闭响应器")
	}
}

func TestFileService(t *testing.T) {
	if s := FileService("", "_ftp._tcp", "", 21); len(s) != 1 || s[0].Target != "" || s[0].Instance != DefaultName() {
		t.Fatalf("默认: %+v", s)
	}
	if s := FileService("NAS", "_ftp._tcp", "::", 21); len(s) != 1 || s[0].Target != "" {
		t.Fatalf("通配地址: %+v", s)
	}
	if s := FileService("NAS", "_ftp._tcp", "192.168.1.5", 21); len(s) != 1 || s[0].Target != "192.168.1.5" {
		t.Fatalf("指定地址: %+v", s)
	}
	if s := FileService("NAS", "_ftp._tcp", "127.0.0.1", 21); s != nil {
		t.Fatalf("回环地址不应广播: %+v", s)
	}
}
