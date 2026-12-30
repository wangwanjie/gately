package webservice

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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
	if _, err := geoip.Save(p, &buf, geoip.KindASN); err != nil {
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
	allow := &siteHandler{site: Site{ASNMode: CountryAllow, ASNs: []uint32{15169}}, asns: map[uint32]bool{15169: true}}
	deny := &siteHandler{site: Site{ASNMode: CountryDeny, ASNs: []uint32{15169}}, asns: map[uint32]bool{15169: true}}

	if !allow.asnAllowed(netip.MustParseAddr("1.1.1.1")) {
		t.Fatal("ASN 数据库未加载时应放行")
	}
	loadTestASNDB(t)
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
	if allow.asnAllowed(netip.MustParseAddr("203.0.113.10")) {
		t.Fatal("白名单模式下未收录地址应拒绝")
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

// TestASNBlockedAccounting 验证 ASN 过滤拒绝的请求单独计数并写入 deny 字段，不混进国家过滤；日志写明编号与组织名。
func TestASNBlockedAccounting(t *testing.T) {
	loadTestASNDB(t)
	h := filesTestSite(func(s *Site) { s.ASNMode, s.ASNs = CountryDeny, []uint32{15169} })
	get := func(ip string) int {
		r := httptest.NewRequest(http.MethodGet, "http://a.test/", nil)
		r.RemoteAddr = ip + ":1000"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if code := get("8.8.8.8"); code != http.StatusForbidden {
		t.Fatalf("名单内 ASN 应 403，得到 %d", code)
	}
	if code := get("1.1.1.1"); code == http.StatusForbidden {
		t.Fatal("名单外 ASN 应放行")
	}
	if bl := h.stats.blocked(); bl["asn"] != 1 || bl["country"] != 0 {
		t.Fatalf("应计入 asn: %v", bl)
	}
}

// TestRouteMatchASN 验证试匹配列出 ASN 过滤，并按填写的访客地址给出判断。
func TestRouteMatchASN(t *testing.T) {
	loadTestASNDB(t)
	f := newRouteFixture(t)
	f.m.mu.Lock()
	for i := range f.m.cfg.Listeners[0].Sites {
		if s := &f.m.cfg.Listeners[0].Sites[i]; s.Key == "exact" {
			s.ASNMode, s.ASNs = CountryAllow, []uint32{15169, 45102}
			if g := siteGuards(*s); !strings.Contains(strings.Join(g, ","), "asn") {
				t.Errorf("拓扑应标出 ASN 过滤: %v", g)
			}
		}
	}
	l := f.m.cfg.Listeners[0]
	f.m.mu.Unlock()
	if err := f.m.runners["plain"].reload(l, nil); err != nil {
		t.Fatal(err)
	}
	for ip, want := range map[string]string{"": "", "8.8.8.8": "allow", "1.1.1.1": "deny", "192.168.1.2": "allow"} {
		res, err := f.m.routeMatch(routeMatchQuery{URL: "http://app.example.test:" + strconv.Itoa(f.plain) + "/", ClientIP: ip})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, st := range res.Candidates[0].Steps {
			if st.Code == "asn" {
				found = true
				if !st.Runtime || st.Verdict != want || st.Params["asns"] != "AS15169,AS45102" || st.Params["mode"] != "allow" {
					t.Errorf("访客 %q 的步骤不符: %+v", ip, st)
				}
			}
		}
		if !found {
			t.Fatalf("缺少 ASN 过滤步骤: %+v", res.Candidates[0].Steps)
		}
	}
}

// TestUploadWrongKind 验证国家库与 ASN 库传错位置时拒绝导入，且不影响已导入的数据库。
func TestUploadWrongKind(t *testing.T) {
	testCountryDB(t)
	loadTestASNDB(t)
	f := newRouteFixture(t)
	upload := func(h http.HandlerFunc, data []byte) (int, string) {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		fw, _ := mw.CreateFormFile("file", "x.mmdb")
		_, _ = fw.Write(data)
		_ = mw.Close()
		r := httptest.NewRequest(http.MethodPost, "/", &body)
		r.Header.Set("Content-Type", mw.FormDataContentType())
		w := httptest.NewRecorder()
		h(w, r)
		return w.Code, w.Body.String()
	}
	build := func(rec mmdbtype.Map) []byte {
		w, err := mmdbwriter.New(mmdbwriter.Options{DatabaseType: "X", RecordSize: 24})
		if err != nil {
			t.Fatal(err)
		}
		_, n, _ := net.ParseCIDR("9.9.9.0/24")
		if err := w.Insert(n, rec); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if _, err := w.WriteTo(&buf); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	country := build(mmdbtype.Map{"country": mmdbtype.Map{"iso_code": mmdbtype.String("US")}})
	asn := build(mmdbtype.Map{"autonomous_system_number": mmdbtype.Uint32(19281)})
	if code, body := upload(f.m.handleASNGeoIPUpload, country); code != http.StatusBadRequest || !strings.Contains(body, "GeoIP 数据库") {
		t.Errorf("国家库传到 ASN 位置应拒绝: %d %s", code, body)
	}
	if code, body := upload(f.m.handleGeoIPUpload, asn); code != http.StatusBadRequest || !strings.Contains(body, "ASN 数据库") {
		t.Errorf("ASN 库传到国家位置应拒绝: %d %s", code, body)
	}
	if _, err := os.Stat(f.m.asnGeoipPath()); err == nil {
		t.Error("拒绝的数据库不应落盘")
	}
	if geoip.DefaultASN.Lookup(netip.MustParseAddr("8.8.8.8")).Number != 15169 {
		t.Error("拒绝导入后原数据库应继续生效")
	}
	if code, body := upload(f.m.handleASNGeoIPUpload, asn); code != http.StatusOK {
		t.Fatalf("ASN 库应导入成功: %d %s", code, body)
	}
	// 更换数据库后检索结果随之更新；编号没有组织名时也能查到
	w := httptest.NewRecorder()
	f.m.handleASNGeoIPSearch(w, httptest.NewRequest(http.MethodGet, "/?ids=AS19281,x,15169", nil))
	var res asnSearchResult
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || !res.Loaded || res.Total != 1 || len(res.Items) != 1 || res.Items[0].Number != 19281 {
		t.Fatalf("更换数据库后的检索结果不符: %s", w.Body)
	}
	w = httptest.NewRecorder()
	f.m.handleASNGeoIPDelete(w, httptest.NewRequest(http.MethodDelete, "/", nil))
	w = httptest.NewRecorder()
	f.m.handleASNGeoIPSearch(w, httptest.NewRequest(http.MethodGet, "/?q=19281", nil))
	if !strings.Contains(w.Body.String(), `"loaded":false`) || !strings.Contains(w.Body.String(), `"items":[]`) {
		t.Fatalf("移除后应返回未加载: %s", w.Body)
	}
}
