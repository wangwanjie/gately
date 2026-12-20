package systz

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParsePOSIX(t *testing.T) {
	cases := map[string]int{
		"CST-8":        8 * 3600,
		"UTC0":         0,
		"EST5":         -5 * 3600,
		"<+0545>-5:45": 5*3600 + 45*60,
		"IST-5:30":     5*3600 + 30*60,
	}
	for s, want := range cases {
		loc := parsePOSIX(s)
		if loc == nil {
			t.Errorf("parsePOSIX(%q) = nil", s)
			continue
		}
		if _, off := time.Now().In(loc).Zone(); off != want {
			t.Errorf("parsePOSIX(%q) 偏移 %d，期望 %d", s, off, want)
		}
	}
	// 带夏令时规则或格式错误的字符串不处理
	for _, s := range []string{"CET-1CEST,M3.5.0,M10.5.0/3", "", "8", "CS-8", "CST-8:xx"} {
		if parsePOSIX(s) != nil {
			t.Errorf("parsePOSIX(%q) 应返回 nil", s)
		}
	}
}

func TestDetect(t *testing.T) {
	dir := t.TempDir()
	uciSystemPath = filepath.Join(dir, "system")
	posixTZPath = filepath.Join(dir, "TZ")
	t.Cleanup(func() {
		uciSystemPath, posixTZPath = "/etc/config/system", "/etc/TZ"
	})
	os.WriteFile(posixTZPath, []byte("CST-8\n"), 0o644)

	// 有 zonename 时使用 IANA 名称（依赖内嵌或系统的时区数据）
	os.WriteFile(uciSystemPath, []byte("config system\n\toption hostname 'ImmortalWrt'\n\toption zonename 'Asia/Shanghai'\n\toption timezone 'CST-8'\n\nconfig timeserver 'ntp'\n"), 0o644)
	if loc := detect(); loc == nil || loc.String() != "Asia/Shanghai" {
		t.Fatalf("detect() = %v，期望 Asia/Shanghai", loc)
	}

	// 只有 /etc/TZ 时按固定偏移处理
	os.WriteFile(uciSystemPath, []byte("config system\n\toption hostname 'ImmortalWrt'\n"), 0o644)
	loc := detect()
	if loc == nil {
		t.Fatal("detect() = nil")
	}
	if _, off := time.Now().In(loc).Zone(); off != 8*3600 {
		t.Fatalf("偏移 %d，期望 28800", off)
	}
}

func TestNameFromLocaltimeLink(t *testing.T) {
	dir := t.TempDir()
	oldLocal, oldTZ := localtimePath, timezonePath
	t.Cleanup(func() { localtimePath, timezonePath = oldLocal, oldTZ })
	t.Setenv("TZ", "")
	_ = os.Unsetenv("TZ")
	sh, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	// 模拟从 /etc/localtime 加载的本地时区：名称为 Local，偏移为 +08:00
	local := time.FixedZone("Local", 8*3600)
	link := filepath.Join(dir, "localtime")
	if err := os.Symlink("/usr/share/zoneinfo/Asia/Shanghai", link); err != nil {
		t.Fatal(err)
	}
	localtimePath, timezonePath = link, filepath.Join(dir, "none")
	if got := Name(local); got != "Asia/Shanghai" {
		t.Fatalf("link: %q", got)
	}
	// 没有链接时读 /etc/timezone
	localtimePath = filepath.Join(dir, "missing")
	timezonePath = filepath.Join(dir, "timezone")
	_ = os.WriteFile(timezonePath, []byte("Asia/Shanghai\n"), 0o644)
	if got := Name(local); got != "Asia/Shanghai" {
		t.Fatalf("timezone file: %q", got)
	}
	// 文件里的时区与实际偏移不符时不采用
	_ = os.WriteFile(timezonePath, []byte("Europe/Berlin\n"), 0o644)
	if got := Name(local); got != "Local" {
		t.Fatalf("mismatch accepted: %q", got)
	}
	if got := Name(sh); got != "Asia/Shanghai" {
		t.Fatalf("named: %q", got)
	}
}
