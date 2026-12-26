// Package maintwin 计算维护时段：一次性、每天、每周三种重复方式，供可用性监控的维护窗口与 Web 服务的维护计划共用。
//
// 周期时段的开始时刻按调用方给出的时区（一般为实例时区 time.Local）解释，时长按实际经过的时间计算。
package maintwin

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// 重复方式
const (
	Once   = "once"
	Daily  = "daily"
	Weekly = "weekly"
)

// MaxMinutes 为周期时段的最长时长（一周）。
const MaxMinutes = 7 * 24 * 60

// Schedule 是一个维护时段。
type Schedule struct {
	Kind string
	// Start：once 为 RFC 3339 时间；daily、weekly 为 "HH:MM"
	Start string
	// End 仅 once 使用（RFC 3339）
	End string
	// Duration 为周期时段的时长（分钟）
	Duration int
	// Days 为 weekly 生效的星期（0 为周日）
	Days []int
}

// Normalize 校验时段并清空当前重复方式用不到的字段。
func (s *Schedule) Normalize() error {
	s.Start = strings.TrimSpace(s.Start)
	s.End = strings.TrimSpace(s.End)
	switch s.Kind {
	case Once:
		from, to, ok := s.onceRange()
		if !ok {
			return errors.New("一次性窗口的开始与结束时间须为完整的日期时间")
		}
		if !to.After(from) {
			return errors.New("结束时间须晚于开始时间")
		}
		s.Duration, s.Days = 0, nil
	case Daily, Weekly:
		if _, _, ok := parseClock(s.Start); !ok {
			return errors.New("开始时间须为 HH:MM 格式")
		}
		if s.Duration < 1 || s.Duration > MaxMinutes {
			return fmt.Errorf("时长须在 1 到 %d 分钟之间", MaxMinutes)
		}
		s.End = ""
		if s.Kind == Daily {
			s.Days = nil
			return nil
		}
		if len(s.Days) == 0 {
			return errors.New("请选择每周生效的日期")
		}
		for _, d := range s.Days {
			if d < 0 || d > 6 {
				return errors.New("星期取值须为 0 到 6")
			}
		}
		s.Days = slices.Compact(slices.Sorted(slices.Values(s.Days)))
	default:
		return fmt.Errorf("不支持的窗口类型：%s", s.Kind)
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

// onceRange 解析一次性时段的起止时间。
func (s *Schedule) onceRange() (from, to time.Time, ok bool) {
	from, err1 := time.Parse(time.RFC3339, s.Start)
	to, err2 := time.Parse(time.RFC3339, s.End)
	return from, to, err1 == nil && err2 == nil
}

// startOn 返回周期时段在 day 当天的开始时间，当天不生效时返回 false。
func (s *Schedule) startOn(day time.Time, h, mi int, loc *time.Location) (time.Time, bool) {
	start := time.Date(day.Year(), day.Month(), day.Day(), h, mi, 0, 0, loc)
	if s.Kind == Weekly && !slices.Contains(s.Days, int(start.Weekday())) {
		return time.Time{}, false
	}
	return start, true
}

// Active 返回覆盖 t 的时段的起止时间，t 不在时段内时 ok 为 false。前后两次时段重叠时取较晚开始的一次。
func (s *Schedule) Active(t time.Time, loc *time.Location) (from, to time.Time, ok bool) {
	switch s.Kind {
	case Once:
		from, to, ok = s.onceRange()
		return from, to, ok && !t.Before(from) && t.Before(to)
	case Daily, Weekly:
		h, mi, valid := parseClock(s.Start)
		if !valid {
			break
		}
		dur := time.Duration(s.Duration) * time.Minute
		lt := t.In(loc)
		// 时段可能跨午夜甚至跨多天：从当天往前回看足够多天，检查哪一次开始的时段覆盖了 t
		back := s.Duration/(24*60) + 1
		for i := 0; i <= back; i++ {
			start, on := s.startOn(lt.AddDate(0, 0, -i), h, mi, loc)
			if on && !t.Before(start) && t.Before(start.Add(dur)) {
				return start, start.Add(dur), true
			}
		}
	}
	return time.Time{}, time.Time{}, false
}

// NextStart 返回 t 之后最近一次开始的时间，没有时返回零值；一次性时段正在进行时返回它的开始时间。
func (s *Schedule) NextStart(t time.Time, loc *time.Location) time.Time {
	switch s.Kind {
	case Once:
		if from, to, ok := s.onceRange(); ok && t.Before(to) {
			return from
		}
	case Daily, Weekly:
		h, mi, ok := parseClock(s.Start)
		if !ok {
			break
		}
		lt := t.In(loc)
		for i := 0; i <= 8; i++ {
			if start, on := s.startOn(lt.AddDate(0, 0, i), h, mi, loc); on && start.After(t) {
				return start
			}
		}
	}
	return time.Time{}
}
