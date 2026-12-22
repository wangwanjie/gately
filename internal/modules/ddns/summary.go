package ddns

import (
	"fmt"

	"github.com/wangwanjie/gately/internal/module"
)

// Summary 实现 module.Summarizer。
func (m *Module) Summary() []module.SummaryItem {
	m.mu.Lock()
	defer m.mu.Unlock()
	// ipFailed 为获取公网 IP 失败的任务数：这类任务不会去同步记录，只看「同步失败」会一直是 0，概览上就看不出问题
	records, failed, ipFailed := 0, 0, 0
	var ip4, ip6 string
	for _, t := range m.cfg.Tasks {
		r, ok := m.runners[t.Key]
		if !ok {
			continue
		}
		st := r.snapshot()
		if ip4 == "" {
			ip4 = st.IPv4
		}
		if ip6 == "" {
			ip6 = st.IPv6
		}
		if t.Enable && st.IPError != "" {
			ipFailed++
		}
		for _, rec := range t.Records {
			if rec.Enable {
				records++
				if st.Records[rec.Key].LastError != "" {
					failed++
				}
			}
		}
	}
	level := "ok"
	if failed > 0 {
		level = "error"
	}
	items := []module.SummaryItem{{Label: "运行中的记录", Value: fmt.Sprint(records)}, {Label: "同步失败", Value: fmt.Sprint(failed), Level: level}}
	// 有任务取不到 IP 时才显示这一项，正常情况下概览不多一行
	if ipFailed > 0 {
		items = append(items, module.SummaryItem{Label: "获取 IP 失败", Value: fmt.Sprint(ipFailed), Level: "error"})
	}
	if ip4 != "" {
		items = append(items, module.SummaryItem{Label: "IPv4", Value: ip4})
	}
	if ip6 != "" {
		items = append(items, module.SummaryItem{Label: "IPv6", Value: ip6})
	}
	return items
}
