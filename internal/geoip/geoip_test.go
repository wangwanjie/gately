package geoip

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
)

// buildDB 生成含两个网段的测试库：1.0.0.0/24 → AU，2a00:1450::/32 → JP（使用 registered_country 回退）。
func buildDB(t *testing.T) []byte {
	t.Helper()
	w, err := mmdbwriter.New(mmdbwriter.Options{DatabaseType: "Test-Country", RecordSize: 24})
	if err != nil {
		t.Fatal(err)
	}
	_, n1, _ := net.ParseCIDR("1.0.0.0/24")
	if err := w.Insert(n1, mmdbtype.Map{"country": mmdbtype.Map{"iso_code": mmdbtype.String("au")}}); err != nil {
		t.Fatal(err)
	}
	_, n2, _ := net.ParseCIDR("2a00:1450::/32")
	if err := w.Insert(n2, mmdbtype.Map{"registered_country": mmdbtype.Map{"iso_code": mmdbtype.String("JP")}}); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := w.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestLookupAndFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.mmdb")
	if _, err := Save(path, bytes.NewReader(buildDB(t)), KindCountry); err != nil {
		t.Fatal(err)
	}
	d := &DB{}
	if d.Country(netip.MustParseAddr("1.0.0.5")) != "" {
		t.Fatal("未加载时应返回空")
	}
	if err := d.Load(path); err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	cases := map[string]string{
		"1.0.0.5":        "AU",
		"::ffff:1.0.0.9": "AU",
		"2a00:1450::1":   "JP",
		"8.8.8.8":        "",
	}
	for ip, want := range cases {
		if got := d.Country(netip.MustParseAddr(ip)); got != want {
			t.Errorf("%s: got %q want %q", ip, got, want)
		}
	}
	if info := d.Info(); !info.Loaded || info.Type != "Test-Country" {
		t.Fatalf("Info 不符: %+v", info)
	}
}

func TestSaveRejectsInvalidAndKeepsOld(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.mmdb")
	good := buildDB(t)
	if _, err := Save(path, bytes.NewReader(good), KindCountry); err != nil {
		t.Fatal(err)
	}
	if _, err := Save(path, bytes.NewReader([]byte("garbage")), KindCountry); err == nil {
		t.Fatal("无效文件应被拒绝")
	}
	data, _ := os.ReadFile(path)
	if !bytes.Equal(data, good) {
		t.Fatal("校验失败不应覆盖旧文件")
	}
}

func TestIsLocal(t *testing.T) {
	for ip, want := range map[string]bool{"127.0.0.1": true, "192.168.1.1": true, "fd00::1": true, "8.8.8.8": false, "::ffff:10.0.0.1": true,
		// 运营商级 NAT 段（Tailscale、NetBird 等组网）算本地，段外相邻地址不算
		"100.64.0.1": true, "100.101.2.3": true, "::ffff:100.127.255.254": true, "100.63.255.255": false, "100.128.0.1": false} {
		if IsLocal(netip.MustParseAddr(ip)) != want {
			t.Errorf("IsLocal(%s) != %v", ip, want)
		}
	}
}

// buildCityDB 生成城市库：1.0.0.0/24 有中英文省市，2.0.0.0/24 为直辖市（省市同名），3.0.0.0/24 只有英文名称；
// 4.0.0.0/24 起模拟 DB-IP 城市库，中国省市只有英文（拼音）名称，城市名常带括号里的区县。
func buildCityDB(t *testing.T) []byte {
	t.Helper()
	w, err := mmdbwriter.New(mmdbwriter.Options{DatabaseType: "Test-City", RecordSize: 24})
	if err != nil {
		t.Fatal(err)
	}
	nm := func(kv ...string) mmdbtype.Map {
		m := mmdbtype.Map{}
		for i := 0; i+1 < len(kv); i += 2 {
			m[mmdbtype.String(kv[i])] = mmdbtype.String(kv[i+1])
		}
		return mmdbtype.Map{"names": m}
	}
	rec := func(cc string, sub, city mmdbtype.Map) mmdbtype.Map {
		return mmdbtype.Map{
			"country":      mmdbtype.Map{"iso_code": mmdbtype.String(cc)},
			"subdivisions": mmdbtype.Slice{sub},
			"city":         city,
		}
	}
	data := map[string]mmdbtype.Map{
		"1.0.0.0/24":  rec("CN", nm("en", "Guangdong", "zh-CN", "广东"), nm("en", "Guangzhou", "zh-CN", "广州")),
		"2.0.0.0/24":  rec("CN", nm("en", "Beijing", "zh-CN", "北京市"), nm("en", "Beijing", "zh-CN", "北京")),
		"3.0.0.0/24":  rec("GB", nm("en", "England"), nm("en", "London")),
		"4.0.0.0/24":  rec("CN", nm("en", "Fujian"), nm("en", "Fuzhou (Taijiang Qu)")),
		"5.0.0.0/24":  rec("CN", nm("en", "Jiangxi"), nm("en", "Fuzhou (Guangchang County)")),
		"6.0.0.0/24":  rec("CN", nm("en", "Beijing"), nm("en", "Unknownstreet (Chaoyang Qu)")),
		"7.0.0.0/24":  rec("CN", nm("en", "Shanghai"), nm("en", "Shanghai")),
		"9.0.0.0/24":  rec("CN", nm("en", "Sichuan"), nm("en", "Unknowntown")),
		"11.0.0.0/24": rec("HK", nm("en", "Kowloon City"), nm("en", "Tsim Sha Tsui")),
		"12.0.0.0/24": rec("GH", nm("en", "Central"), nm("en", "Islands")),
		"13.0.0.0/24": rec("TW", nm("en", "Taiwan"), nm("en", "Kaohsiung City")),
	}
	for cidr, v := range data {
		_, n, _ := net.ParseCIDR(cidr)
		if err := w.Insert(n, v); err != nil {
			t.Fatal(err)
		}
	}
	var buf bytes.Buffer
	if _, err := w.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestLookupCity(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.mmdb")
	if _, err := Save(path, bytes.NewReader(buildCityDB(t)), KindCountry); err != nil {
		t.Fatal(err)
	}
	d := &DB{}
	if got := d.Lookup(netip.MustParseAddr("1.0.0.1"), "zh-CN"); got != (Location{}) {
		t.Fatalf("未加载时应返回零值: %+v", got)
	}
	if err := d.Load(path); err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	cases := []struct {
		ip, lang string
		want     Location
	}{
		{"1.0.0.1", "zh-CN", Location{Country: "CN", Region: "广东", City: "广州"}},
		{"1.0.0.1", "zh-TW", Location{Country: "CN", Region: "广东", City: "广州"}},
		{"1.0.0.1", "en", Location{Country: "CN", Region: "Guangdong", City: "Guangzhou"}},
		{"1.0.0.1", "ko", Location{Country: "CN", Region: "Guangdong", City: "Guangzhou"}},
		{"::ffff:1.0.0.1", "ja", Location{Country: "CN", Region: "Guangdong", City: "Guangzhou"}},
		{"2.0.0.1", "zh-CN", Location{Country: "CN", Region: "北京市"}},
		{"2.0.0.1", "en", Location{Country: "CN", Region: "Beijing"}},
		{"3.0.0.1", "zh-CN", Location{Country: "GB", Region: "England", City: "London"}},
		// 库里没有中文名称时按内置对照表翻译，同名城市按省份区分
		{"4.0.0.1", "zh-CN", Location{Country: "CN", Region: "福建", City: "福州"}},
		{"5.0.0.1", "zh-CN", Location{Country: "CN", Region: "江西", City: "抚州"}},
		{"5.0.0.1", "zh-TW", Location{Country: "CN", Region: "江西", City: "抚州"}},
		{"5.0.0.1", "en", Location{Country: "CN", Region: "Jiangxi", City: "Fuzhou (Guangchang County)"}},
		// 街道查不到时用括号里的区县
		{"6.0.0.1", "zh-CN", Location{Country: "CN", Region: "北京", City: "朝阳"}},
		{"7.0.0.1", "zh-CN", Location{Country: "CN", Region: "上海"}},
		// 对照表没有的地名保留英文
		{"9.0.0.1", "zh-CN", Location{Country: "CN", Region: "四川", City: "Unknowntown"}},
		{"11.0.0.1", "zh-CN", Location{Country: "HK", Region: "九龙城", City: "尖沙咀"}},
		// 中国大陆与港澳台以外不查表
		{"12.0.0.1", "zh-CN", Location{Country: "GH", Region: "Central", City: "Islands"}},
		{"13.0.0.1", "zh-CN", Location{Country: "TW", Region: "台湾", City: "高雄"}},
		{"8.8.8.8", "zh-CN", Location{}},
	}
	for _, c := range cases {
		if got := d.Lookup(netip.MustParseAddr(c.ip), c.lang); got != c.want {
			t.Errorf("%s %s: got %+v want %+v", c.ip, c.lang, got, c.want)
		}
	}
	if !d.Info().City {
		t.Fatal("城市库 Info.City 应为 true")
	}
}

func TestLookupCountryDB(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.mmdb")
	if _, err := Save(path, bytes.NewReader(buildDB(t)), KindCountry); err != nil {
		t.Fatal(err)
	}
	d := &DB{}
	if err := d.Load(path); err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if got := d.Lookup(netip.MustParseAddr("2a00:1450::1"), "zh-CN"); got != (Location{Country: "JP"}) {
		t.Fatalf("国家库应只有国家: %+v", got)
	}
	if d.Info().City {
		t.Fatal("国家库 Info.City 应为 false")
	}
}

func TestSaveCompressed(t *testing.T) {
	raw := buildDB(t)
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	_, _ = zw.Write(raw)
	_ = zw.Close()

	var tgz bytes.Buffer
	zw = gzip.NewWriter(&tgz)
	tw := tar.NewWriter(zw)
	readme := []byte("readme")
	_ = tw.WriteHeader(&tar.Header{Name: "GeoLite2-City_20261118/README.txt", Mode: 0o644, Size: int64(len(readme)), Typeflag: tar.TypeReg})
	_, _ = tw.Write(readme)
	_ = tw.WriteHeader(&tar.Header{Name: "GeoLite2-City_20261118/GeoLite2-City.mmdb", Mode: 0o644, Size: int64(len(raw)), Typeflag: tar.TypeReg})
	_, _ = tw.Write(raw)
	_ = tw.Close()
	_ = zw.Close()

	var noMMDB bytes.Buffer
	zw = gzip.NewWriter(&noMMDB)
	tw = tar.NewWriter(zw)
	_ = tw.WriteHeader(&tar.Header{Name: "README.txt", Mode: 0o644, Size: int64(len(readme)), Typeflag: tar.TypeReg})
	_, _ = tw.Write(readme)
	_ = tw.Close()
	_ = zw.Close()

	for name, data := range map[string][]byte{"gz": gz.Bytes(), "tar.gz": tgz.Bytes()} {
		path := filepath.Join(t.TempDir(), "c.mmdb")
		n, err := Save(path, bytes.NewReader(data), KindCountry)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got, _ := os.ReadFile(path)
		if n != int64(len(raw)) || !bytes.Equal(got, raw) {
			t.Fatalf("%s: 解压结果不符", name)
		}
	}
	if _, err := Save(filepath.Join(t.TempDir(), "c.mmdb"), bytes.NewReader(noMMDB.Bytes()), KindCountry); err == nil {
		t.Fatal("不含 .mmdb 的压缩包应被拒绝")
	}
	if _, err := Save(filepath.Join(t.TempDir(), "c.mmdb"), bytes.NewReader([]byte{0x1f, 0x8b, 0, 0}), KindCountry); err == nil {
		t.Fatal("损坏的 gzip 应被拒绝")
	}
}

// TestZhNamesTable 检查中文对照表：每行都是「英文名<Tab>中文名」，同一个键不能对应不同的中文名。
func TestZhNamesTable(t *testing.T) {
	seen := map[string]string{}
	for i, line := range strings.Split(zhNamesData, "\n") {
		if line == "" || line[0] == '#' {
			continue
		}
		en, zh, ok := strings.Cut(line, "\t")
		if !ok || en == "" || zh == "" || strings.Contains(zh, "\t") || strings.TrimSpace(en) != en {
			t.Errorf("第 %d 行格式不对: %q", i+1, line)
			continue
		}
		qual, name, ok := strings.Cut(en, "|")
		if !ok {
			qual, name = "", en
		}
		k := zhKey(qual, name)
		if old, dup := seen[k]; dup && old != zh {
			t.Errorf("第 %d 行 %q 与前面的 %q 冲突", i+1, line, old)
		}
		seen[k] = zh
	}
	if len(zhNames()) < 400 {
		t.Fatalf("对照表条目过少: %d", len(zhNames()))
	}
}
