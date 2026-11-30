package app

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/nettraffic"
	"github.com/wangwanjie/gately/internal/sysstat"
)

// netTrafficInterval 为网卡累计流量的采样间隔。一次采样只读网卡计数，开销很小；
// 间隔决定“重启或崩溃时最多丢失多久的流量”，落盘间隔另见 nettraffic 包。
const netTrafficInterval = time.Minute

// newNetTraffic 创建网卡流量记录器，数据文件为配置目录下的 nettraffic.jsonl。
func (a *App) newNetTraffic() *nettraffic.Recorder {
	path := filepath.Join(a.opts.ConfigDir, "nettraffic.jsonl")
	return nettraffic.New(path, a.settings.NetTrafficDays, func(format string, args ...any) {
		a.sysLogs.Add(logbuf.LevelWarn, "", fmt.Sprintf(format, args...))
	})
}

// runNetTraffic 周期性采样各网卡的累计字节，直到 ctx 取消。
func (a *App) runNetTraffic(ctx context.Context) {
	t := time.NewTicker(netTrafficInterval)
	defer t.Stop()
	for {
		a.sampleNetTraffic(time.Now())
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// sampleNetTraffic 采样一次。关闭记录期间只清掉基准：重新开启后的第一次采样重新建立基准，不补记关闭期间的流量。
func (a *App) sampleNetTraffic(now time.Time) {
	if a.settingsSnapshot().DisableNetTraffic {
		a.netTraffic.ResetBaseline()
		return
	}
	raw := sysstat.Counters()
	cur := make(map[string]nettraffic.Counter, len(raw))
	for name, v := range raw {
		cur[name] = nettraffic.Counter{Rx: v[0], Tx: v[1]}
	}
	a.netTraffic.Sample(now, cur)
}

// netTrafficResponse 是 GET /api/system/nettraffic 的响应。
type netTrafficResponse struct {
	// Enabled 为统计是否开启；关闭时仍可查看已有记录
	Enabled bool `json:"enabled"`
	// Supported 为本平台是否能读取网卡计数
	Supported bool `json:"supported"`
	nettraffic.Info
	nettraffic.Result
}

// handleNetTraffic 查询网卡流量统计：带 date（YYYY-MM-DD）时返回当天每小时，否则返回最近 days 天每天。
// nic 只统计指定网卡。日期边界按服务器当前时区。
func (a *App) handleNetTraffic(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	nic := strings.TrimSpace(q.Get("nic"))
	var res nettraffic.Result
	if v := strings.TrimSpace(q.Get("date")); v != "" {
		day, err := time.ParseInLocation("2006-01-02", v, time.Local)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "日期格式应为 YYYY-MM-DD")
			return
		}
		res = a.netTraffic.Hourly(day, nic, time.Local)
	} else {
		days := 30
		if v := strings.TrimSpace(q.Get("days")); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 || n > nettraffic.MaxDays {
				httpx.Error(w, http.StatusBadRequest, "days 应在 1~%d 之间", nettraffic.MaxDays)
				return
			}
			days = n
		}
		res = a.netTraffic.Daily(time.Now(), days, nic, time.Local)
	}
	httpx.OK(w, netTrafficResponse{
		Enabled:   !a.settingsSnapshot().DisableNetTraffic,
		Supported: len(sysstat.Counters()) > 0,
		Info:      a.netTraffic.Info(),
		Result:    res,
	})
}

// handleNetTrafficClear 清空全部网卡流量记录。
func (a *App) handleNetTrafficClear(w http.ResponseWriter, r *http.Request) {
	if err := a.netTraffic.Clear(); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "清空失败: %v", err)
		return
	}
	httpx.OK(w, map[string]bool{"ok": true})
}

// demoNetTraffic 返回随日期变化的模拟数据，演示实例不暴露真实流量。
func demoNetTraffic(_ *App, r *http.Request) any {
	q := r.URL.Query()
	nic := q.Get("nic")
	now := time.Now()
	res := nettraffic.Result{Points: []nettraffic.Point{}, NICs: []nettraffic.NICTotal{}}
	// 以日期为种子生成稳定的波动，同一天多次查询结果一致
	wave := func(seed int, base float64) uint64 {
		return uint64(base * (0.55 + 0.45*math.Abs(math.Sin(float64(seed)*1.7))))
	}
	if v := q.Get("date"); v != "" {
		day, err := time.ParseInLocation("2006-01-02", v, time.Local)
		if err != nil {
			day = now
		}
		res.Mode, res.Date = "hourly", day.Format("2006-01-02")
		for h := 0; h < 24; h++ {
			load := 0.35 + 0.65*math.Max(0, math.Sin(float64(h-6)/24*2*math.Pi*1.1))
			rx := wave(day.YearDay()*24+h, 3.2e9*load)
			res.Points = append(res.Points, nettraffic.Point{Label: pad2(h), Rx: rx, Tx: rx / 5})
		}
	} else {
		days := 30
		if n, err := strconv.Atoi(q.Get("days")); err == nil && n >= 1 && n <= nettraffic.MaxDays {
			days = n
		}
		res.Mode = "daily"
		for i := days - 1; i >= 0; i-- {
			d := now.AddDate(0, 0, -i)
			rx := wave(d.YearDay(), 48e9)
			res.Points = append(res.Points, nettraffic.Point{Label: d.Format("2006-01-02"), Rx: rx, Tx: rx / 4})
		}
	}
	res.NIC = nic
	for _, p := range res.Points {
		res.Rx += p.Rx
		res.Tx += p.Tx
	}
	res.NICs = []nettraffic.NICTotal{{Name: "eth0", Rx: res.Rx, Tx: res.Tx}}
	res.Since = now.AddDate(0, 0, -60).Unix()
	return netTrafficResponse{Enabled: true, Supported: true, Info: nettraffic.Info{Days: nettraffic.DefaultDays}, Result: res}
}

func pad2(n int) string {
	return strconv.Itoa(100 + n)[1:]
}
