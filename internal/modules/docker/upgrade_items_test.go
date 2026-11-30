package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// 批量升级任务按请求的容器 ID 逐个记录进度：成功、失败各自标记，失败带原因
func TestBatchUpgradeItems(t *testing.T) {
	f, host := startFake(t)
	var good string
	for id := range f.containers {
		good = id
	}
	_, api := ctrAPI(t, host)
	// 重复 ID 与空 ID 会被去掉
	rec := api("POST", "/containers/upgrade-batch", "application/json", jsonBody(map[string]any{"ids": []string{good, "", good, "missing"}}))
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var out map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	task := ctrWaitTask(t, out["task"])
	if len(task.Items) != 2 {
		t.Fatalf("应有 2 项: %+v", task.Items)
	}
	if task.Items[0].ID != good || task.Items[0].State != itemDone {
		t.Errorf("第一项应成功: %+v", task.Items[0])
	}
	if task.Items[1].ID != "missing" || task.Items[1].State != itemFailed || task.Items[1].Error == "" {
		t.Errorf("第二项应失败并带原因: %+v", task.Items[1])
	}
	if task.Status != "error" {
		t.Errorf("有失败时任务应以 error 结束: %s", task.Status)
	}
	// 任务列表不带逐项进度，详情接口才带
	list := api("GET", "/tasks", "", nil)
	if strings.Contains(list.Body.String(), `"items"`) {
		t.Error("任务列表不应包含 items")
	}
	detail := api("GET", "/tasks/"+out["task"], "", nil)
	if !strings.Contains(detail.Body.String(), `"items"`) {
		t.Error("任务详情应包含 items")
	}
}

// 批量升级的数量上限与空列表
func TestBatchUpgradeLimits(t *testing.T) {
	_, host := startFake(t)
	_, api := ctrAPI(t, host)
	ids := make([]string, maxBatchUpgrade+1)
	for i := range ids {
		ids[i] = fmt.Sprintf("c%d", i)
	}
	if api("POST", "/containers/upgrade-batch", "application/json", jsonBody(map[string]any{"ids": ids})).Code != 400 {
		t.Error("超过上限应返回 400")
	}
	if api("POST", "/containers/upgrade-batch", "application/json", jsonBody(map[string]any{"ids": []string{"", ""}})).Code != 400 {
		t.Error("只有空 ID 应返回 400")
	}
}

// 自身容器排在最后升级，对应项同样记录状态
func TestBatchUpgradeItemsSelf(t *testing.T) {
	f, host := startFake(t)
	addSelfContainer(t, f, host, true)
	var other string
	for id := range f.containers {
		if id != selfTestID {
			other = id
		}
	}
	_, api := ctrAPI(t, host)
	rec := api("POST", "/containers/upgrade-batch", "application/json", jsonBody(map[string]any{"ids": []string{selfTestID, other}}))
	var out map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	task := ctrWaitTask(t, out["task"])
	if len(task.Items) != 2 || task.Items[0].ID != selfTestID || task.Items[0].State != itemDone || task.Items[1].State != itemDone {
		t.Fatalf("自身与其它容器都应完成: %+v", task.Items)
	}
}

// setItem 对不存在的任务或越界下标安全无操作
func TestSetItemSafe(t *testing.T) {
	setItem(context.Background(), 0, itemDone, "")
	setItems(context.Background(), []string{"a"})
}

// 任务被中断时，还没处理的对象标为跳过并带原因；未中断时不改动
func TestMarkPendingSkipped(t *testing.T) {
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), taskIDKey{}, "t-mark"))
	tasks.mu.Lock()
	tasks.tasks["t-mark"] = &Task{ID: "t-mark"}
	tasks.mu.Unlock()
	defer func() {
		tasks.mu.Lock()
		delete(tasks.tasks, "t-mark")
		tasks.mu.Unlock()
	}()
	setItems(ctx, []string{"a", "b", "c"})
	setItem(ctx, 0, itemDone, "")
	markPendingSkipped(ctx, "中断")
	tasks.mu.Lock()
	if tasks.tasks["t-mark"].Items[1].State != itemPending {
		t.Error("未中断时不应改动")
	}
	tasks.mu.Unlock()
	cancel()
	markPendingSkipped(ctx, "中断")
	tasks.mu.Lock()
	defer tasks.mu.Unlock()
	it := tasks.tasks["t-mark"].Items
	if it[0].State != itemDone || it[1].State != itemSkipped || it[2].Error != "中断" {
		t.Errorf("中断后等待中的项应标为跳过: %+v", it)
	}
}

// 同一容器的短 ID 与完整 ID 一起提交时按完整 ID 去重，只升级一次
func TestBatchUpgradeDedupesShortID(t *testing.T) {
	f, host := startFake(t)
	var good string
	for id := range f.containers {
		good = id
	}
	if len(good) <= 12 {
		t.Skip("假容器 ID 太短")
	}
	_, api := ctrAPI(t, host)
	rec := api("POST", "/containers/upgrade-batch", "application/json", jsonBody(map[string]any{"ids": []string{good[:12], good}}))
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var out map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	task := ctrWaitTask(t, out["task"])
	if len(task.Items) != 1 || task.Items[0].ID != good || task.Items[0].State != itemDone {
		t.Fatalf("短 ID 与完整 ID 应合并为一项并升级成功: %+v", task.Items)
	}
}
