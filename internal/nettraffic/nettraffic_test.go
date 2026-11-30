package nettraffic

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

var utc = time.UTC

func at(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, utc)
	if err != nil {
		panic(err)
	}
	return t
}

func cur(rx, tx uint64) map[string]Counter {
	return map[string]Counter{"eth0": {Rx: rx, Tx: tx}}
}

func TestSampleDelta(t *testing.T) {
	r := New("", 0, nil)
	r.Sample(at("2026-11-29 10:00"), cur(1000, 500))
	// 首次出现只建立基准
	if res := r.Daily(at("2026-11-29 10:00"), 1, "", utc); res.Rx != 0 || res.Tx != 0 {
		t.Fatalf("首次采样不应有增量: %+v", res)
	}
	r.Sample(at("2026-11-29 10:30"), cur(1600, 700))
	r.Sample(at("2026-11-29 11:05"), cur(2000, 900))
	res := r.Hourly(at("2026-11-29 00:00"), "", utc)
	if res.Points[10].Rx != 600 || res.Points[10].Tx != 200 {
		t.Fatalf("10 点应为 600/200: %+v", res.Points[10])
	}
	if res.Points[11].Rx != 400 || res.Points[11].Tx != 200 {
		t.Fatalf("11 点应为 400/200: %+v", res.Points[11])
	}
	if res.Rx != 1000 || res.Tx != 400 {
		t.Fatalf("合计应为 1000/400: %d/%d", res.Rx, res.Tx)
	}
}

func TestSampleCounterReset(t *testing.T) {
	r := New("", 0, nil)
	r.Sample(at("2026-11-29 10:00"), cur(5000, 5000))
	// 重启后计数从 0 开始：新值整体计为增量
	r.Sample(at("2026-11-29 10:10"), cur(300, 100))
	res := r.Daily(at("2026-11-29 10:10"), 1, "", utc)
	if res.Rx != 300 || res.Tx != 100 {
		t.Fatalf("计数回退应按新值计: %+v", res)
	}
}

func TestSampleInterfaceReappears(t *testing.T) {
	r := New("", 0, nil)
	r.Sample(at("2026-11-29 10:00"), cur(100, 100))
	r.Sample(at("2026-11-29 10:01"), map[string]Counter{"wlan0": {Rx: 1, Tx: 1}})
	// eth0 消失后再出现：只建立新基准，不把消失期间的计数算进来
	r.Sample(at("2026-11-29 10:02"), cur(99999, 99999))
	if res := r.Daily(at("2026-11-29 10:02"), 1, "", utc); res.Rx != 0 {
		t.Fatalf("重新出现的网卡不应产生增量: %+v", res)
	}
}

func TestDailyRangeAndNICFilter(t *testing.T) {
	r := New("", 0, nil)
	r.Sample(at("2026-11-27 10:00"), map[string]Counter{"eth0": {Rx: 0, Tx: 0}, "wg0": {Rx: 0, Tx: 0}})
	r.Sample(at("2026-11-27 11:00"), map[string]Counter{"eth0": {Rx: 100, Tx: 10}, "wg0": {Rx: 40, Tx: 4}})
	r.Sample(at("2026-11-29 09:00"), map[string]Counter{"eth0": {Rx: 300, Tx: 30}, "wg0": {Rx: 40, Tx: 4}})
	all := r.Daily(at("2026-11-29 12:00"), 3, "", utc)
	if len(all.Points) != 3 || all.Points[0].Label != "2026-11-27" || all.Points[2].Label != "2026-11-29" {
		t.Fatalf("范围不对: %+v", all.Points)
	}
	if all.Points[0].Rx != 140 || all.Points[1].Rx != 0 || all.Points[2].Rx != 200 {
		t.Fatalf("按天合计不对: %+v", all.Points)
	}
	if len(all.NICs) != 2 || all.NICs[0].Name != "eth0" {
		t.Fatalf("网卡合计应按流量降序: %+v", all.NICs)
	}
	one := r.Daily(at("2026-11-29 12:00"), 3, "wg0", utc)
	if one.Rx != 40 || len(one.NICs) != 2 {
		t.Fatalf("过滤只影响点与合计，不影响网卡列表: %+v", one)
	}
	// 范围外的数据不计入
	short := r.Daily(at("2026-11-29 12:00"), 1, "", utc)
	if short.Rx != 200 {
		t.Fatalf("只查 1 天应为 200: %+v", short)
	}
}

func TestLocalZoneBoundary(t *testing.T) {
	r := New("", 0, nil)
	cst := time.FixedZone("CST", 8*3600)
	r.Sample(at("2026-11-29 15:00"), cur(0, 0))
	// UTC 16:30 是东八区次日 00:30
	r.Sample(at("2026-11-29 16:30"), cur(500, 0))
	res := r.Daily(at("2026-11-29 17:00"), 2, "", cst)
	if res.Points[0].Label != "2026-11-29" || res.Points[1].Label != "2026-11-30" || res.Points[1].Rx != 500 {
		t.Fatalf("应按本地时区归到次日: %+v", res.Points)
	}
	h := r.Hourly(at("2026-11-29 17:00"), "", cst)
	if h.Date != "2026-11-30" || h.Points[0].Rx != 500 {
		t.Fatalf("按小时应落在本地 00 点: %+v", h)
	}
}

func TestPersistAndMerge(t *testing.T) {
	old := flushInterval
	flushInterval = 0
	defer func() { flushInterval = old }()
	path := filepath.Join(t.TempDir(), "nettraffic.jsonl")
	now := time.Now()
	r := New(path, 0, nil)
	r.Sample(now, cur(0, 0))
	r.Sample(now.Add(time.Second), cur(100, 10))
	r.Sample(now.Add(2*time.Second), cur(250, 20))
	r.Flush()
	// 重启：同一小时的多行合并
	r2 := New(path, 0, nil)
	res := r2.Daily(now, 1, "", time.Local)
	if res.Rx != 250 || res.Tx != 20 {
		t.Fatalf("重新加载后应保留数据: %+v", res)
	}
	b, _ := os.ReadFile(path)
	if n := strings.Count(string(b), "\n"); n != 1 {
		t.Fatalf("启动整理后同一小时应合并为一行，实际 %d 行", n)
	}
}

func TestPruneOldAndBadLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nettraffic.jsonl")
	now := time.Now()
	oldH := hourOf(now.Add(-100 * 24 * time.Hour))
	newH := hourOf(now.Add(-24 * time.Hour))
	content := strings.Join([]string{
		`{"t":` + strconv.FormatInt(oldH, 10) + `,"n":{"eth0":[1,1]}}`,
		`not json`,
		`{"t":` + strconv.FormatInt(newH, 10) + `,"n":{"eth0":[7,3]}}`,
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	r := New(path, 90, nil)
	res := r.Daily(now, 120, "", time.Local)
	if res.Rx != 7 || res.Tx != 3 {
		t.Fatalf("应丢弃超过保留天数的记录与坏行: %+v", res)
	}
	b, _ := os.ReadFile(path)
	if strings.Contains(string(b), "not json") || strings.Contains(string(b), `"eth0":[1,1]`) {
		t.Fatalf("整理后文件应只剩有效记录: %s", b)
	}
}

func TestClear(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nettraffic.jsonl")
	r := New(path, 0, nil)
	r.Sample(time.Now(), cur(0, 0))
	r.Sample(time.Now(), cur(10, 10))
	r.Flush()
	if err := r.Clear(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("清空后文件应被删除: %v", err)
	}
	if res := r.Daily(time.Now(), 1, "", time.Local); res.Rx != 0 || len(res.NICs) != 0 {
		t.Fatalf("清空后应无数据: %+v", res)
	}
}

// 超长的损坏行只跳过这一行，后面的记录照常读取，整理重写后不丢数据
func TestLoadSkipsOverlongLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nettraffic.jsonl")
	now := time.Now()
	h1 := strconv.FormatInt(hourOf(now.Add(-48*time.Hour)), 10)
	h2 := strconv.FormatInt(hourOf(now.Add(-24*time.Hour)), 10)
	content := `{"t":` + h1 + `,"n":{"eth0":[5,1]}}` + "\n" + strings.Repeat("x", maxLineBytes+10) + "\n" + `{"t":` + h2 + `,"n":{"eth0":[7,3]}}` + "\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	r := New(path, 90, nil)
	if res := r.Daily(now, 7, "", time.Local); res.Rx != 12 || res.Tx != 4 {
		t.Fatalf("超长行之后的记录不应丢失: %+v", res)
	}
	b, _ := os.ReadFile(path)
	if strings.Contains(string(b), "xxx") || !strings.Contains(string(b), `[7,3]`) {
		t.Fatalf("整理后应只剩有效记录: %d 字节", len(b))
	}
}

// 已有文件读不了（这里用同名目录模拟）时不整理重写，后续只追加
func TestLoadErrorNoRewrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nettraffic.jsonl")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	var warned []string
	r := New(path, 90, func(f string, a ...any) { warned = append(warned, f) })
	if !r.noRewrite {
		t.Fatal("读取失败后应禁止整理重写")
	}
	r.Sample(time.Now(), cur(0, 0))
	r.Sample(time.Now(), cur(10, 10))
	r.Flush()
	if fi, err := os.Stat(path); err != nil || !fi.IsDir() {
		t.Fatalf("原路径不应被替换: %v", err)
	}
	if len(warned) == 0 {
		t.Fatal("应记录警告")
	}
}
