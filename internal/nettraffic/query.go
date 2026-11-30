package nettraffic

import (
	"sort"
	"time"
)

// Point 是一个统计点：按天查询时 Label 为 2006-01-02，按小时查询时为本地时间的小时（00~23）。
type Point struct {
	Label string `json:"label"`
	Rx    uint64 `json:"rx"`
	Tx    uint64 `json:"tx"`
}

// NICTotal 是一块网卡在查询范围内的合计。
type NICTotal struct {
	Name string `json:"name"`
	Rx   uint64 `json:"rx"`
	Tx   uint64 `json:"tx"`
}

// Result 是查询结果。Rx、Tx 为范围内的合计（已按 NIC 过滤），NICs 为范围内出现过的全部网卡，不受过滤影响。
type Result struct {
	// Mode 为 daily 或 hourly
	Mode string `json:"mode"`
	// Date 在按小时查询时为查询的日期
	Date   string     `json:"date,omitempty"`
	NIC    string     `json:"nic,omitempty"`
	Points []Point    `json:"points"`
	Rx     uint64     `json:"rx"`
	Tx     uint64     `json:"tx"`
	NICs   []NICTotal `json:"nics"`
	// Since 为最早一条记录所在小时的 Unix 秒，没有记录时为 0；界面据此提示“从哪天开始有数据”
	Since int64 `json:"since,omitempty"`
}

const dayLayout = "2006-01-02"

// Daily 返回截至 now 所在日期（含）的最近 days 天，每天一个点，没有记录的天为 0。loc 决定“一天”的边界。
// nic 非空时只统计该网卡。
func (r *Recorder) Daily(now time.Time, days int, nic string, loc *time.Location) Result {
	if days < 1 {
		days = 1
	}
	if days > MaxDays {
		days = MaxDays
	}
	today := now.In(loc)
	res := Result{Mode: "daily", NIC: nic, Points: make([]Point, days), NICs: []NICTotal{}}
	index := make(map[string]int, days)
	for i := 0; i < days; i++ {
		d := time.Date(today.Year(), today.Month(), today.Day()-(days-1-i), 12, 0, 0, 0, loc)
		label := d.Format(dayLayout)
		res.Points[i].Label = label
		index[label] = i
	}
	r.collect(&res, nic, func(h int64) (int, bool) {
		i, ok := index[time.Unix(h, 0).In(loc).Format(dayLayout)]
		return i, ok
	})
	return res
}

// Hourly 返回 day 所在日期的 24 个小时，每小时一个点。
func (r *Recorder) Hourly(day time.Time, nic string, loc *time.Location) Result {
	d := day.In(loc)
	label := d.Format(dayLayout)
	res := Result{Mode: "hourly", Date: label, NIC: nic, Points: make([]Point, 24), NICs: []NICTotal{}}
	for i := range res.Points {
		res.Points[i].Label = pad2(i)
	}
	r.collect(&res, nic, func(h int64) (int, bool) {
		t := time.Unix(h, 0).In(loc)
		if t.Format(dayLayout) != label {
			return 0, false
		}
		return t.Hour(), true
	})
	return res
}

func pad2(n int) string {
	return string([]byte{byte('0' + n/10), byte('0' + n%10)})
}

// collect 遍历小时桶，把落在范围内的归入 slot 返回的点，并汇总网卡合计。
func (r *Recorder) collect(res *Result, nic string, slot func(h int64) (int, bool)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	totals := map[string]*NICTotal{}
	first := int64(0)
	for h, b := range r.hours {
		if first == 0 || h < first {
			first = h
		}
		i, ok := slot(h)
		if !ok {
			continue
		}
		for name, v := range b {
			t := totals[name]
			if t == nil {
				t = &NICTotal{Name: name}
				totals[name] = t
			}
			t.Rx += v[0]
			t.Tx += v[1]
			if nic != "" && name != nic {
				continue
			}
			res.Points[i].Rx += v[0]
			res.Points[i].Tx += v[1]
			res.Rx += v[0]
			res.Tx += v[1]
		}
	}
	res.Since = first
	for _, t := range totals {
		res.NICs = append(res.NICs, *t)
	}
	sort.Slice(res.NICs, func(i, j int) bool {
		a, b := res.NICs[i], res.NICs[j]
		if a.Rx+a.Tx != b.Rx+b.Tx {
			return a.Rx+a.Tx > b.Rx+b.Tx
		}
		return a.Name < b.Name
	})
}
