package ddns

import (
	"testing"

	"github.com/wangwanjie/gately/internal/module"
)

// summaryModule 构造只含配置与运行状态的模块，用来测试概览摘要
func summaryModule(tasks []Task, states map[string]TaskState) *Module {
	m := &Module{runners: map[string]*runner{}}
	m.cfg.Tasks = tasks
	for _, t := range tasks {
		st, ok := states[t.Key]
		if !ok {
			continue
		}
		r := &runner{task: t}
		r.state = st
		if r.state.Records == nil {
			r.state.Records = map[string]RecordState{}
		}
		m.runners[t.Key] = r
	}
	return m
}

func findSummary(items []module.SummaryItem, label string) (module.SummaryItem, bool) {
	for _, it := range items {
		if it.Label == label {
			return it, true
		}
	}
	return module.SummaryItem{}, false
}

func TestSummaryIPLookupFailed(t *testing.T) {
	tasks := []Task{
		{Key: "a", Enable: true, Records: []Record{{Key: "r1", Enable: true}}},
		{Key: "b", Enable: true, Records: []Record{{Key: "r2", Enable: true}}},
		// 停用的任务即使留有旧的取 IP 错误也不计入
		{Key: "c", Enable: false, Records: []Record{{Key: "r3", Enable: true}}},
	}
	m := summaryModule(tasks, map[string]TaskState{
		"a": {IPError: "所有查询地址均失败"},
		"b": {IPv4: "203.0.113.9"},
		"c": {IPError: "旧错误"},
	})
	items := m.Summary()
	it, ok := findSummary(items, "获取 IP 失败")
	if !ok {
		t.Fatalf("有任务取 IP 失败时摘要应包含「获取 IP 失败」：%+v", items)
	}
	if it.Value != "1" || it.Level != "error" {
		t.Fatalf("获取 IP 失败应为 1 且为 error，实际 %+v", it)
	}
	// 「同步失败」口径不变：记录没有同步错误时仍为 0、级别 ok
	sync, _ := findSummary(items, "同步失败")
	if sync.Value != "0" || sync.Level != "ok" {
		t.Fatalf("同步失败口径被改变：%+v", sync)
	}
}

func TestSummaryNoIPFailureHidesItem(t *testing.T) {
	tasks := []Task{{Key: "a", Enable: true, Records: []Record{{Key: "r1", Enable: true}}}}
	m := summaryModule(tasks, map[string]TaskState{"a": {IPv4: "203.0.113.9", Records: map[string]RecordState{"r1": {LastError: "鉴权失败"}}}})
	items := m.Summary()
	if _, ok := findSummary(items, "获取 IP 失败"); ok {
		t.Fatalf("没有取 IP 失败时不应多出该项：%+v", items)
	}
	sync, _ := findSummary(items, "同步失败")
	if sync.Value != "1" || sync.Level != "error" {
		t.Fatalf("记录同步失败应计入：%+v", sync)
	}
}

func TestSummaryNoRunners(t *testing.T) {
	// 任务还没启动（没有运行器）时不计数也不报错
	m := summaryModule([]Task{{Key: "a", Enable: true}}, nil)
	items := m.Summary()
	if _, ok := findSummary(items, "获取 IP 失败"); ok {
		t.Fatalf("没有运行器时不应出现获取 IP 失败：%+v", items)
	}
}
