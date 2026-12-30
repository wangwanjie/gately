package webservice

import (
	"bytes"
	"net"
	"net/netip"
	"path/filepath"
	"testing"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"

	"github.com/wangwanjie/gately/internal/geoip"
)

func loadTestASNDB(t *testing.T) {
	t.Helper()
	w, err := mmdbwriter.New(mmdbwriter.Options{DatabaseType: "GeoLite2-ASN", RecordSize: 24})
	if err != nil {
		t.Fatal(err)
	}
	entries := []struct {
		cidr string
		num  uint32
		org  string
	}{
		{"8.8.8.0/24", 15169, "GOOGLE"},
		{"1.1.1.0/24", 13335, "CLOUDFLARENET"},
	}
	for _, e := range entries {
		_, n, err := net.ParseCIDR(e.cidr)
		if err != nil {
			t.Fatal(err)
		}
		if err := w.Insert(n, mmdbtype.Map{
			"autonomous_system_number":       mmdbtype.Uint32(e.num),
			"autonomous_system_organization": mmdbtype.String(e.org),
		}); err != nil {
			t.Fatal(err)
		}
	}
	var buf bytes.Buffer
	if _, err := w.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "asn.mmdb")
	if _, err := geoip.Save(p, &buf); err != nil {
		t.Fatal(err)
	}
	if err := geoip.DefaultASN.Load(p); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(geoip.DefaultASN.Close)
}

func TestASNFilterValidationAndPermits(t *testing.T) {
	base := func() Site {
		return Site{Domains: []string{"a.test"}, Targets: []string{"http://127.0.0.1:1"}}
	}
	s := base()
	s.ASNMode = CountryDeny
	s.ASNs = []uint32{15169, 13335, 15169}
	if err := s.validate(false); err != nil {
		t.Fatalf("应校验通过: %v", err)
	}
	if len(s.ASNs) != 2 || s.ASNs[0] != 15169 || s.ASNs[1] != 13335 {
		t.Fatalf("ASN 去重结果不符: %v", s.ASNs)
	}

	bad := map[string]func(*Site){
		"未知模式":  func(x *Site) { x.ASNMode = "block" },
		"启用缺列表": func(x *Site) { x.ASNMode = CountryAllow },
		"包含0编号": func(x *Site) { x.ASNMode = CountryDeny; x.ASNs = []uint32{0} },
	}
	for name, mut := range bad {
		x := base()
		mut(&x)
		if err := x.validate(false); err == nil {
			t.Errorf("%s: 应校验失败", name)
		}
	}

	// 数据库未加载时应安全放行
	geoip.DefaultASN.Close()
	if !asnPermits(CountryAllow, map[uint32]bool{15169: true}, netip.MustParseAddr("1.1.1.1")) {
		t.Fatal("ASN 数据库未加载时应放行")
	}

	loadTestASNDB(t)
	allow := &siteHandler{site: Site{ASNMode: CountryAllow, ASNs: []uint32{15169}}, asns: map[uint32]bool{15169: true}}
	deny := &siteHandler{site: Site{ASNMode: CountryDeny, ASNs: []uint32{15169}}, asns: map[uint32]bool{15169: true}}

	if !allow.asnAllowed(netip.MustParseAddr("8.8.8.8")) {
		t.Fatal("白名单命中 AS15169 应放行")
	}
	if allow.asnAllowed(netip.MustParseAddr("1.1.1.1")) {
		t.Fatal("白名单未命中 AS13335 应拒绝")
	}
	if deny.asnAllowed(netip.MustParseAddr("8.8.8.8")) {
		t.Fatal("黑名单命中 AS15169 应拒绝")
	}
	if !deny.asnAllowed(netip.MustParseAddr("1.1.1.1")) {
		t.Fatal("黑名单未命中 AS13335 应放行")
	}
	if !deny.asnAllowed(netip.MustParseAddr("192.168.1.1")) || !allow.asnAllowed(netip.MustParseAddr("127.0.0.1")) {
		t.Fatal("内网与回环地址应始终放行")
	}
	if !deny.asnAllowed(netip.MustParseAddr("203.0.113.10")) {
		t.Fatal("黑名单模式下未收录地址应放行")
	}

	// 验证全量索引检索与精确编号解析
	items, total := geoip.DefaultASN.Search("google", 10)
	if total != 2 || len(items) != 1 || items[0].Number != 15169 {
		t.Fatalf("按组织名检索 ASN 失败: total=%d items=%+v", total, items)
	}
	byPrefix, _ := geoip.DefaultASN.Search("AS133", 10)
	if len(byPrefix) != 1 || byPrefix[0].Number != 13335 {
		t.Fatalf("按 AS 编号前缀检索失败: %+v", byPrefix)
	}
	resolved := geoip.DefaultASN.Resolve([]uint32{13335, 99999})
	if len(resolved) != 1 || resolved[0].Org != "CLOUDFLARENET" {
		t.Fatalf("按编号解析 ASN 组织名失败: %+v", resolved)
	}
}
