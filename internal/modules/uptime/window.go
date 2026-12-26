package uptime

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wangwanjie/gately/internal/maintwin"
)

// 维护窗口类型
const (
	WindowOnce   = maintwin.Once
	WindowDaily  = maintwin.Daily
	WindowWeekly = maintwin.Weekly
)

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
	sc := w.schedule()
	if err := sc.Normalize(); err != nil {
		return err
	}
	w.Start, w.End, w.Duration, w.Days = sc.Start, sc.End, sc.Duration, sc.Days
	return nil
}

// schedule 返回窗口的时段。
func (w *Window) schedule() maintwin.Schedule {
	return maintwin.Schedule{Kind: w.Kind, Start: w.Start, End: w.End, Duration: w.Duration, Days: w.Days}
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
	sc := w.schedule()
	_, _, ok := sc.Active(t, loc)
	return ok
}

// nextStart 返回 t 之后（含正在进行的窗口则为其开始时间）最近一次窗口开始的时间，没有时返回零值。
func (w *Window) nextStart(t time.Time, loc *time.Location) time.Time {
	if !w.Enable {
		return time.Time{}
	}
	sc := w.schedule()
	return sc.NextStart(t, loc)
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
