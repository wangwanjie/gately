package app

import (
	"net/http"
	"strings"
	"time"
)

// 演示环境的可用性监控：演示数据里模块设置为关闭（不真正探测文档保留地址），
// 这里把设置、总体状态、监控状态与采样改写为“运行中、大多正常”的合成数据。

func init() {
	demoXforms["/api/uptime/settings"] = demoUptimeSettings
	demoXforms["/api/uptime/status"] = demoUptimeStatus
	demoXforms["/api/uptime/monitors"] = demoUptimeMonitors
}

// demoUptimeSamplesPath 判断是否为某个监控的采样接口（/api/uptime/monitors/{key}/samples），返回监控 key。
func demoUptimeSamplesPath(p string) (string, bool) {
	rest, ok := strings.CutPrefix(p, "/api/uptime/monitors/")
	if !ok {
		return "", false
	}
	key, ok := strings.CutSuffix(rest, "/samples")
	if !ok || key == "" || strings.Contains(key, "/") {
		return "", false
	}
	return key, true
}

func demoUptimeSettings(_ *App, _ *http.Request, v any) any {
	if m, ok := v.(demoMap); ok {
		m["enable"] = true
	}
	return v
}

func demoUptimeStatus(a *App, _ *http.Request, v any) any {
	m, ok := v.(demoMap)
	if !ok {
		return v
	}
	up, paused := 0, 0
	for _, mon := range asMaps(a.demoConfig("uptime")["monitors"]) {
		if isOn(mon, "enable") {
			up++
		} else {
			paused++
		}
	}
	m["enable"], m["running"], m["up"], m["down"], m["paused"] = true, true, up, 0, paused
	return v
}

// demoUptimeInterval 返回监控的检查间隔（秒），缺省 60。
func demoUptimeInterval(mon demoMap) int {
	if n, ok := mon["interval"].(float64); ok && n >= 10 {
		return int(n)
	}
	return 60
}

// demoUptimeSamples 生成监控最近 n 次采样（升序）：延迟随时间起伏，按 key 确定一次失败的位置。
func demoUptimeSamples(key, typ string, interval, n int, now time.Time) []demoMap {
	lo, hi := 20.0, 180.0
	if typ != "http" {
		lo, hi = 2, 40
	}
	failAt := -1
	if demoHash(key)%3 == 0 {
		failAt = int(demoHash(key+"/f") % uint32(n))
	}
	out := make([]demoMap, 0, n)
	for i := n - 1; i >= 0; i-- {
		t := now.Add(-time.Duration(i*interval) * time.Second).Truncate(time.Second)
		ms := int64(lo + (hi-lo)*float64(demoHash(key+t.String())%1000)/1000)
		s := demoMap{"t": t, "ok": true, "ms": ms}
		if typ == "http" {
			s["code"] = 200
		}
		if n-1-i == failAt {
			s["ok"], s["err"] = false, "连接超时"
			delete(s, "code")
		}
		out = append(out, s)
	}
	return out
}

func demoUptimeMonitors(a *App, _ *http.Request, v any) any {
	now := time.Now()
	for _, mon := range asMaps(v) {
		st, ok := mon["status"].(demoMap)
		if !ok {
			continue
		}
		key := str(mon, "key")
		if !isOn(mon, "enable") {
			st["state"] = "paused"
			continue
		}
		interval := demoUptimeInterval(mon)
		recent := demoUptimeSamples(key, str(mon, "type"), interval, 60, now)
		last := recent[len(recent)-1]
		checks := 86400 / interval
		fails := int(demoHash(key+"/d") % 4)
		st["state"], st["since"] = "up", now.Add(-time.Duration(30+demoHash(key)%90)*time.Hour)
		st["lastCheck"], st["latencyMs"] = last["t"], last["ms"]
		st["lastCode"], st["lastError"] = last["code"], ""
		st["checks24h"] = checks
		st["uptime24h"] = float64(checks-fails) * 100 / float64(checks)
		recentAny := make([]any, len(recent))
		for i := range recent {
			recentAny[i] = recent[i]
		}
		st["recent"] = recentAny
	}
	return v
}

// demoUptimeSamplesResp 生成详情抽屉的采样（最近 24 小时，按检查间隔，最多 1440 条）。
func demoUptimeSamplesResp(a *App, key string) any {
	interval, typ := 60, ""
	for _, mon := range asMaps(a.demoConfig("uptime")["monitors"]) {
		if str(mon, "key") == key {
			interval, typ = demoUptimeInterval(mon), str(mon, "type")
		}
	}
	n := min(86400/interval, 1440)
	return demoMap{"samples": demoUptimeSamples(key, typ, interval, n, time.Now()), "truncated": false}
}
