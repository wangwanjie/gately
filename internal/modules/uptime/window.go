package uptime

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// 维护窗口类型
const (
	WindowOnce   = "once"
	WindowDaily  = "daily"
	WindowWeekly = "weekly"
)

// maxWindowMinutes 为周期窗口的最长时长（一周）。
const maxWindowMinutes = 7 * 24 * 60

// Window 是一个维护窗口：窗口内照常采样与记录，但不发送告警。
// 周期窗口的开始时间按实例时区（time.Local，启动时由 systz 设置）解释。
type Window struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Enable bool   `json:"enable"`
	// Monitors 为适用的监控 key，空表示全部监控
	Monitors []string `json:"monitors"`
	Kind     string   `json:"kind"`
	// Start：once 为 RFC 3339 时间；daily、weekly 为 "HH:MM"
	Start string `json:"start"`
	// End 仅 once 使用（RFC 3339）
	End string `json:"end,omitempty"`
	// Duration 为周期窗口的时长（分钟）
	Duration int `json:"duration,omitempty"`
	// Days 为 weekly 生效的星期（0 为周日）
	Days   []int  `json:"days,omitempty"`
	Remark string `json:"remark,omitempty"`
}

// Validate 校验并规范化维护窗口（保存与演示数据校验共用）。
func (w *Window) Validate() error {
	w.Name = strings.TrimSpace(w.Name)
	w.Start = strings.TrimSpace(w.Start)
	w.End = strings.TrimSpace(w.End)
	if w.Name == "" {
		return errors.New("名称不能为空")
	}
	if utf8.RuneCountInString(w.Name) > maxNameLen {
		return fmt.Errorf("名称不能超过 %d 个字符", maxNameLen)
	}
	if len(w.Monitors) > maxMonitors {
		return errors.New("适用的监控过多")
	}
	w.Monitors = slices.Compact(slices.Sorted(slices.Values(w.Monitors)))
	if w.Monitors == nil {
		w.Monitors = []string{}
	}
	switch w.Kind {
	case WindowOnce:
		s, err1 := time.Parse(time.RFC3339, w.Start)
		e, err2 := time.Parse(time.RFC3339, w.End)
		if err1 != nil || err2 != nil {
			return errors.New("一次性窗口的开始与结束时间须为完整的日期时间")
		}
		if !e.After(s) {
			return errors.New("结束时间须晚于开始时间")
		}
		w.Duration, w.Days = 0, nil
	case WindowDaily, WindowWeekly:
		if _, _, ok := parseClock(w.Start); !ok {
			return errors.New("开始时间须为 HH:MM 格式")
		}
		if w.Duration < 1 || w.Duration > maxWindowMinutes {
			return fmt.Errorf("时长须在 1 到 %d 分钟之间", maxWindowMinutes)
		}
		w.End = ""
		if w.Kind == WindowDaily {
			w.Days = nil
			break
		}
		if len(w.Days) == 0 {
			return errors.New("请选择每周生效的日期")
		}
		for _, d := range w.Days {
			if d < 0 || d > 6 {
				return errors.New("星期取值须为 0 到 6")
			}
		}
		w.Days = slices.Compact(slices.Sorted(slices.Values(w.Days)))
	default:
		return fmt.Errorf("不支持的窗口类型：%s", w.Kind)
	}
	return nil
}

// parseClock 解析 "HH:MM"。
func parseClock(s string) (int, int, bool) {
	t, err := time.Parse("15:04", s)
	if err != nil {
		return 0, 0, false
	}
	return t.Hour(), t.Minute(), true
}

// appliesTo 判断窗口是否适用于监控 key。
func (w *Window) appliesTo(key string) bool {
	return len(w.Monitors) == 0 || slices.Contains(w.Monitors, key)
}

// activeAt 判断 t 时刻窗口是否生效。loc 为实例时区。
func (w *Window) activeAt(t time.Time, loc *time.Location) bool {
	if !w.Enable {
		return false
	}
	switch w.Kind {
	case WindowOnce:
		s, err1 := time.Parse(time.RFC3339, w.Start)
		e, err2 := time.Parse(time.RFC3339, w.End)
		return err1 == nil && err2 == nil && !t.Before(s) && t.Before(e)
	case WindowDaily, WindowWeekly:
		h, mi, ok := parseClock(w.Start)
		if !ok {
			return false
		}
		dur := time.Duration(w.Duration) * time.Minute
		lt := t.In(loc)
		// 窗口可能跨午夜甚至跨多天：从当天往前回看足够多天，检查哪一次开始的窗口覆盖了 t
		back := w.Duration/(24*60) + 1
		for i := 0; i <= back; i++ {
			day := lt.AddDate(0, 0, -i)
			start := time.Date(day.Year(), day.Month(), day.Day(), h, mi, 0, 0, loc)
			if w.Kind == WindowWeekly && !slices.Contains(w.Days, int(start.Weekday())) {
				continue
			}
			if !t.Before(start) && t.Before(start.Add(dur)) {
				return true
			}
		}
	}
	return false
}

// nextStart 返回 t 之后（含正在进行的窗口则为其开始时间）最近一次窗口开始的时间，没有时返回零值。
func (w *Window) nextStart(t time.Time, loc *time.Location) time.Time {
	if !w.Enable {
		return time.Time{}
	}
	switch w.Kind {
	case WindowOnce:
		s, err1 := time.Parse(time.RFC3339, w.Start)
		e, err2 := time.Parse(time.RFC3339, w.End)
		if err1 != nil || err2 != nil || !t.Before(e) {
			return time.Time{}
		}
		return s
	case WindowDaily, WindowWeekly:
		h, mi, ok := parseClock(w.Start)
		if !ok {
			return time.Time{}
		}
		lt := t.In(loc)
		for i := 0; i <= 8; i++ {
			day := lt.AddDate(0, 0, i)
			start := time.Date(day.Year(), day.Month(), day.Day(), h, mi, 0, 0, loc)
			if w.Kind == WindowWeekly && !slices.Contains(w.Days, int(start.Weekday())) {
				continue
			}
			if start.After(t) {
				return start
			}
		}
	}
	return time.Time{}
}

// inMaintenance 判断监控 key 在 t 时刻是否处于任一生效的维护窗口中。
func inMaintenance(windows []Window, key string, t time.Time, loc *time.Location) bool {
	for i := range windows {
		if windows[i].appliesTo(key) && windows[i].activeAt(t, loc) {
			return true
		}
	}
	return false
}
