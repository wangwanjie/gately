package uptime

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wangwanjie/gately/internal/crud"
	"github.com/wangwanjie/gately/internal/logbuf"
)

// 监控类型
const (
	TypeHTTP = "http"
	TypeTCP  = "tcp"
	TypeICMP = "icmp"
)

// 参数范围与默认值。
const (
	minInterval     = 10
	maxInterval     = 86400
	defaultInterval = 60
	minTimeout      = 1
	maxTimeout      = 60
	defaultTimeout  = 10
	minRetries      = 1
	maxRetries      = 10
	defaultRetries  = 2
	// maxMonitors / maxWindows 为数量上限，防止采样协程与记录无限增长
	maxMonitors = 200
	maxWindows  = 100

	defaultConcurrency   = 4
	maxConcurrency       = 32
	defaultRetentionDays = 7
	maxRetentionDays     = 90
	defaultStorageMB     = 64
	maxStorageMB         = 1024

	defaultExpectStatus = "200-399"
	maxKeywordLen       = 200
	maxNameLen          = 64
)

// Settings 是模块的全局设置。Enable 默认关闭：开启后才按计划采样。
type Settings struct {
	Enable bool `json:"enable"`
	// Concurrency 为同时进行的检查数上限
	Concurrency int `json:"concurrency"`
	// RetentionDays、MaxStorageMB 为采样记录的保留天数与总大小上限（状态变化记录另有较小的上限）
	RetentionDays int `json:"retentionDays"`
	MaxStorageMB  int `json:"maxStorageMB"`
}

func (s *Settings) fillDefaults() {
	if s.Concurrency <= 0 {
		s.Concurrency = defaultConcurrency
	}
	if s.RetentionDays <= 0 {
		s.RetentionDays = defaultRetentionDays
	}
	if s.MaxStorageMB <= 0 {
		s.MaxStorageMB = defaultStorageMB
	}
}

func (s *Settings) validate() error {
	s.fillDefaults()
	if s.Concurrency > maxConcurrency {
		return fmt.Errorf("并发检查数不能超过 %d", maxConcurrency)
	}
	if s.RetentionDays > maxRetentionDays {
		return fmt.Errorf("保留天数不能超过 %d", maxRetentionDays)
	}
	if s.MaxStorageMB > maxStorageMB {
		return fmt.Errorf("存储上限不能超过 %d MB", maxStorageMB)
	}
	return nil
}

// Monitor 是一个监控目标。
type Monitor struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Enable bool   `json:"enable"`
	Type   string `json:"type"`
	// Target 为检查目标：http 为完整 URL，tcp 为 host:port，icmp 为主机名或 IP
	Target string `json:"target"`
	// Interval、Timeout 单位为秒；超时须小于间隔
	Interval int `json:"interval"`
	Timeout  int `json:"timeout"`
	// Retries 为连续失败几次才判定为故障，避免偶发抖动触发告警
	Retries int `json:"retries"`
	// 以下仅 http 使用
	Method       string `json:"method,omitempty"`
	ExpectStatus string `json:"expectStatus,omitempty"`
	Keyword      string `json:"keyword,omitempty"`
	IgnoreTLS    bool   `json:"ignoreTLS,omitempty"`
	// Notify 为状态变化时是否发布告警事件（经通知中心推送）
	Notify bool   `json:"notify"`
	Group  string `json:"group,omitempty"`
	Remark string `json:"remark,omitempty"`
}

// fillDefaults 补全留空参数。
func (m *Monitor) fillDefaults() {
	if m.Interval == 0 {
		m.Interval = defaultInterval
	}
	if m.Timeout == 0 {
		m.Timeout = defaultTimeout
	}
	if m.Retries == 0 {
		m.Retries = defaultRetries
	}
	if m.Type == TypeHTTP {
		if m.Method == "" {
			m.Method = "GET"
		}
		if m.ExpectStatus == "" {
			m.ExpectStatus = defaultExpectStatus
		}
	}
}

// Validate 校验并规范化监控目标（保存与演示数据校验共用）。
func (m *Monitor) Validate() error {
	m.Name = strings.TrimSpace(m.Name)
	m.Target = strings.TrimSpace(m.Target)
	m.Type = strings.ToLower(strings.TrimSpace(m.Type))
	m.fillDefaults()
	if m.Name == "" {
		return errors.New("名称不能为空")
	}
	if utf8.RuneCountInString(m.Name) > maxNameLen {
		return fmt.Errorf("名称不能超过 %d 个字符", maxNameLen)
	}
	if err := crud.NormalizeGroup(&m.Group); err != nil {
		return err
	}
	if m.Interval < minInterval || m.Interval > maxInterval {
		return fmt.Errorf("检查间隔须在 %d 到 %d 秒之间", minInterval, maxInterval)
	}
	if m.Timeout < minTimeout || m.Timeout > maxTimeout {
		return fmt.Errorf("超时须在 %d 到 %d 秒之间", minTimeout, maxTimeout)
	}
	if m.Timeout >= m.Interval {
		return errors.New("超时须小于检查间隔")
	}
	if m.Retries < minRetries || m.Retries > maxRetries {
		return fmt.Errorf("判定故障的连续失败次数须在 %d 到 %d 之间", minRetries, maxRetries)
	}
	switch m.Type {
	case TypeHTTP:
		u, err := url.Parse(m.Target)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return errors.New("HTTP 监控的目标须是 http:// 或 https:// 开头的完整地址")
		}
		m.Method = strings.ToUpper(strings.TrimSpace(m.Method))
		if m.Method != "GET" && m.Method != "HEAD" {
			return errors.New("请求方法只能是 GET 或 HEAD")
		}
		m.ExpectStatus = strings.TrimSpace(m.ExpectStatus)
		if _, ok := logbuf.ParseStatus(m.ExpectStatus); !ok {
			return fmt.Errorf("期望状态码格式不正确：%s", m.ExpectStatus)
		}
		if len(m.Keyword) > maxKeywordLen {
			return fmt.Errorf("关键词不能超过 %d 个字符", maxKeywordLen)
		}
		if m.Keyword != "" && m.Method == "HEAD" {
			return errors.New("HEAD 请求没有响应正文，不能检查关键词")
		}
	case TypeTCP:
		host, port, err := net.SplitHostPort(m.Target)
		if err != nil || host == "" || port == "" {
			return errors.New("TCP 监控的目标须是 主机:端口")
		}
		m.clearHTTP()
	case TypeICMP:
		if m.Target == "" || strings.ContainsAny(m.Target, "/: ") && net.ParseIP(m.Target) == nil {
			return errors.New("ICMP 监控的目标须是主机名或 IP 地址")
		}
		m.clearHTTP()
	default:
		return fmt.Errorf("不支持的监控类型：%s", m.Type)
	}
	return nil
}

// clearHTTP 清除非 HTTP 监控不使用的字段，保存的配置保持干净。
func (m *Monitor) clearHTTP() {
	m.Method, m.ExpectStatus, m.Keyword, m.IgnoreTLS = "", "", "", false
}

// interval 返回检查间隔。
func (m *Monitor) interval() time.Duration {
	return time.Duration(m.Interval) * time.Second
}

// timeout 返回单次检查的超时。
func (m *Monitor) timeout() time.Duration {
	return time.Duration(m.Timeout) * time.Second
}

// fileConfig 是 uptime.json 的结构。
type fileConfig struct {
	Settings Settings  `json:"settings"`
	Monitors []Monitor `json:"monitors"`
	Windows  []Window  `json:"windows"`
}
