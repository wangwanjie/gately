package uptime

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/wangwanjie/gately/internal/icmpprobe"
	"github.com/wangwanjie/gately/internal/logbuf"
)

// maxBodyRead 为检查关键词时最多读取的响应正文字节数。
const maxBodyRead = 64 << 10

// Result 是一次检查的结果。
type Result struct {
	OK bool `json:"ok"`
	// Ms 为耗时（毫秒）
	Ms   int64  `json:"ms"`
	Code int    `json:"code,omitempty"`
	Err  string `json:"err,omitempty"`
}

// Checker 执行一次检查，测试中替换为假实现。
type Checker func(ctx context.Context, m Monitor) Result

// defaultCheck 按监控类型执行检查。ctx 已带超时。
func defaultCheck(ctx context.Context, m Monitor) Result {
	start := time.Now()
	var res Result
	switch m.Type {
	case TypeHTTP:
		res = checkHTTP(ctx, m)
	case TypeTCP:
		res = checkTCP(ctx, m)
	case TypeICMP:
		res = checkICMP(ctx, m)
	default:
		res = Result{Err: "unsupported type"}
	}
	res.Ms = time.Since(start).Milliseconds()
	if !res.OK && res.Err == "" {
		res.Err = "failed"
	}
	if !res.OK && timedOut(ctx) {
		res.Err = fmt.Sprintf("超时（%d 秒）", m.Timeout)
	}
	res.Err = clip(res.Err, 300)
	return res
}

// timedOut 判断检查是否因到达截止时间而失败。拨号会按 ctx 的截止时间自行返回 i/o timeout，
// 可能略早于 ctx 自己的定时器触发，此时 ctx.Err() 仍为 nil，所以同时比较截止时间。
func timedOut(ctx context.Context) bool {
	if ctx.Err() != nil {
		return true
	}
	deadline, ok := ctx.Deadline()
	return ok && !time.Now().Before(deadline)
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && (s[cut]&0xC0) == 0x80 {
		cut--
	}
	return s[:cut] + "…"
}

// checkHTTP 发送一次请求：状态码在期望范围内、且（设置了关键词时）正文包含关键词即为正常。
// 每次检查使用独立的连接（不复用），反映真实的建连情况，也避免空闲连接累积。
// 建连、TLS 握手与等待响应头都由 ctx 的截止时间约束，不再各自设同样时长的超时：
// 两个定时器同时到点时谁先触发不确定，会让原因时而是“超时”、时而是英文的底层错误。
func checkHTTP(ctx context.Context, m Monitor) Result {
	tr := &http.Transport{
		Proxy:             nil,
		DialContext:       (&net.Dialer{}).DialContext,
		DisableKeepAlives: true,
		// 监控目标多是自签证书的内网服务，由用户明确选择是否跳过校验
		TLSClientConfig: &tls.Config{InsecureSkipVerify: m.IgnoreTLS}, //nolint:gosec
	}
	defer tr.CloseIdleConnections()
	client := &http.Client{
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("重定向次数过多")
			}
			return nil
		},
	}
	req, err := http.NewRequestWithContext(ctx, m.Method, m.Target, nil)
	if err != nil {
		return Result{Err: err.Error()}
	}
	req.Header.Set("User-Agent", "Gately-Uptime/1")
	resp, err := client.Do(req)
	if err != nil {
		return Result{Err: shortErr(err)}
	}
	defer resp.Body.Close()
	res := Result{Code: resp.StatusCode}
	ranges, _ := logbuf.ParseStatus(m.ExpectStatus)
	okStatus := false
	for _, r := range ranges {
		if resp.StatusCode >= r.Min && resp.StatusCode <= r.Max {
			okStatus = true
			break
		}
	}
	if !okStatus {
		res.Err = fmt.Sprintf("状态码 %d 不在期望范围 %s 内", resp.StatusCode, m.ExpectStatus)
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxBodyRead))
		return res
	}
	if m.Keyword != "" {
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyRead))
		if err != nil {
			res.Err = shortErr(err)
			return res
		}
		if !bytes.Contains(body, []byte(m.Keyword)) {
			res.Err = "响应正文不包含关键词"
			return res
		}
	}
	res.OK = true
	return res
}

// shortErr 去掉 url.Error 中重复的请求地址，只保留原因。
func shortErr(err error) string {
	msg := err.Error()
	if i := strings.LastIndex(msg, ": "); i >= 0 && strings.Contains(msg[:i], "://") {
		return msg[i+2:]
	}
	return msg
}

// checkTCP 建立一次 TCP 连接，成功即为正常。
func checkTCP(ctx context.Context, m Monitor) Result {
	var d net.Dialer
	c, err := d.DialContext(ctx, "tcp", m.Target)
	if err != nil {
		return Result{Err: shortErr(err)}
	}
	_ = c.Close()
	return Result{OK: true}
}

// checkICMP 先解析主机名再发送一次 ICMP Echo。没有发送 ICMP 的权限时返回原因（视为检查失败并在原因中说明）。
func checkICMP(ctx context.Context, m Monitor) Result {
	addr, err := netip.ParseAddr(m.Target)
	if err != nil {
		ips, rerr := net.DefaultResolver.LookupNetIP(ctx, "ip", m.Target)
		if rerr != nil || len(ips) == 0 {
			if rerr == nil {
				rerr = errors.New("no address")
			}
			return Result{Err: shortErr(rerr)}
		}
		addr = ips[0]
	}
	deadline, ok := ctx.Deadline()
	timeout := m.timeout()
	if ok {
		timeout = time.Until(deadline)
	}
	up, err := icmpprobe.Reachable(ctx, addr.Unmap(), timeout)
	if err != nil {
		return Result{Err: fmt.Sprintf("无法发送 ICMP：%v", err)}
	}
	if !up {
		return Result{Err: "无应答"}
	}
	return Result{OK: true}
}
