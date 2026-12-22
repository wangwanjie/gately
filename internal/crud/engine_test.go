package crud

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// engineItem 覆盖单条增删改查、启停与排序路径用到的字段。
type engineItem struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	On     bool   `json:"on"`
	Secret string `json:"secret"`
}

type engineView struct {
	engineItem
	Running bool `json:"running"`
}

type engineFixture struct {
	mu      sync.Mutex
	items   []engineItem
	saveErr error
	saves   int
	changed []string
	removed []string
	// authOld 记录每次 Authorize 收到的 old 是否为 nil
	authOld []bool
	coll    *Collection[engineItem]
	mux     *http.ServeMux
}

func newEngineFixture() *engineFixture {
	f := &engineFixture{items: []engineItem{{Key: "a", Name: "甲", Secret: "s1"}, {Key: "b", Name: "乙", On: true}}}
	f.coll = &Collection[engineItem]{
		Mu:      &f.mu,
		Items:   &f.items,
		Save:    func() error { f.saves++; return f.saveErr },
		Key:     func(it *engineItem) *string { return &it.Key },
		Enabled: func(it *engineItem) *bool { return &it.On },
		Validate: func(it *engineItem) error {
			if it.Name == "" {
				return errors.New("名称不能为空")
			}
			return nil
		},
		Check: func(it *engineItem) error {
			if it.Name == "重复" {
				return errors.New("名称重复")
			}
			return nil
		},
		Merge: func(old, it *engineItem) { KeepSecret(old.Secret, &it.Secret) },
		View: func(it *engineItem) any {
			v := engineView{engineItem: *it, Running: it.On}
			v.Secret = Mask(it.Secret)
			return v
		},
		Changed: func(k string) { f.changed = append(f.changed, k) },
		Removed: func(k string) { f.removed = append(f.removed, k) },
		BeforeRemove: func(it *engineItem) error {
			if it.Name == "占用" {
				return fmt.Errorf("%s 仍被引用", it.Key)
			}
			return nil
		},
		Authorize: func(r *http.Request, old, it *engineItem) error {
			f.authOld = append(f.authOld, old == nil)
			if it.Name == "禁止" {
				return errors.New("不允许")
			}
			return nil
		},
	}
	f.mux = http.NewServeMux()
	f.coll.Register(muxRouter{f.mux}, "/items")
	return f
}

func (f *engineFixture) do(method, path, body string) (int, string) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	f.mux.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func (f *engineFixture) keys() string {
	var out []string
	for _, it := range f.items {
		out = append(out, it.Key+":"+it.Name)
	}
	return strings.Join(out, ",")
}

// 列表输出 View 结构（脱敏、附加运行状态），顺序与条目一致。
func TestEngineList(t *testing.T) {
	f := newEngineFixture()
	code, body := f.do("GET", "/items", "")
	if code != 200 {
		t.Fatalf("列表应成功，实际 %d", code)
	}
	if !strings.Contains(body, `"secret":"********"`) || !strings.Contains(body, `"running":true`) || strings.Index(body, `"甲"`) > strings.Index(body, `"乙"`) {
		t.Fatalf("列表输出不符: %s", body)
	}
}

// 修改：沿用被脱敏的密钥、忽略视图独有的键、以路径 key 为准；Authorize 收到旧条目。
func TestEngineUpdate(t *testing.T) {
	f := newEngineFixture()
	code, body := f.do("PUT", "/items/a", `{"key":"zzz","name":"甲2","secret":"********","running":true}`)
	if code != 200 {
		t.Fatalf("修改应成功，实际 %d %s", code, body)
	}
	if f.items[0].Key != "a" || f.items[0].Name != "甲2" || f.items[0].Secret != "s1" {
		t.Fatalf("修改结果不符: %+v", f.items[0])
	}
	if len(f.authOld) != 1 || f.authOld[0] {
		t.Fatalf("修改时 Authorize 应收到旧条目: %v", f.authOld)
	}
	if strings.Join(f.changed, ",") != "a" || !strings.Contains(body, `"name":"甲2"`) {
		t.Fatalf("应调用 Changed 并返回视图: %v %s", f.changed, body)
	}
}

// 修改被拒绝（不存在、校验、授权、检查、未知字段）或保存失败时条目保持原样。
func TestEngineUpdateRejected(t *testing.T) {
	cases := []struct {
		path, body string
		code       int
		saveErr    error
	}{
		{"/items/x", `{"name":"新"}`, 404, nil},
		{"/items/a", `{"name":""}`, 400, nil},
		{"/items/a", `{"name":"禁止"}`, 403, nil},
		{"/items/a", `{"name":"重复"}`, 400, nil},
		{"/items/a", `{"name":"新","bogus":1}`, 400, nil},
		{"/items/a", `not json`, 400, nil},
		{"/items/a", `{"name":"新"}`, 500, errors.New("磁盘已满")},
	}
	for _, c := range cases {
		f := newEngineFixture()
		f.saveErr = c.saveErr
		if code, body := f.do("PUT", c.path, c.body); code != c.code {
			t.Fatalf("%s %s 应返回 %d，实际 %d %s", c.path, c.body, c.code, code, body)
		}
		if f.keys() != "a:甲,b:乙" || f.items[0].Secret != "s1" || len(f.changed) != 0 {
			t.Fatalf("%s 被拒绝后条目应不变: %s %v", c.body, f.keys(), f.changed)
		}
	}
}

// 新增：服务端分配 key、追加到末尾；Authorize 收到 nil 旧条目；保存失败时撤销插入。
func TestEngineCreate(t *testing.T) {
	f := newEngineFixture()
	code, body := f.do("POST", "/items", `{"key":"b","name":"丙"}`)
	if code != 200 {
		t.Fatalf("新增应成功，实际 %d %s", code, body)
	}
	last := f.items[len(f.items)-1]
	if len(f.items) != 3 || last.Name != "丙" || last.Key == "b" || last.Key == "" {
		t.Fatalf("新增结果不符: %+v", f.items)
	}
	if len(f.authOld) != 1 || !f.authOld[0] {
		t.Fatalf("新增时 Authorize 的旧条目应为 nil: %v", f.authOld)
	}
	var out engineView
	if err := json.Unmarshal([]byte(body), &out); err != nil || out.Key != last.Key {
		t.Fatalf("应返回新条目的视图: %s", body)
	}
	f.saveErr = errors.New("磁盘已满")
	if code, _ := f.do("POST", "/items", `{"name":"丁"}`); code != 500 || len(f.items) != 3 {
		t.Fatalf("保存失败应撤销插入: %d %s", code, f.keys())
	}
}

// 删除：BeforeRemove 拒绝返回 409，保存失败时恢复原列表，成功后调用 Removed。
func TestEngineRemove(t *testing.T) {
	f := newEngineFixture()
	f.items[1].Name = "占用"
	if code, _ := f.do("DELETE", "/items/b", ""); code != 409 || len(f.items) != 2 {
		t.Fatalf("被引用的条目应拒绝删除: %d", code)
	}
	if code, _ := f.do("DELETE", "/items/x", ""); code != 404 {
		t.Fatalf("不存在的条目应返回 404: %d", code)
	}
	f.saveErr = errors.New("磁盘已满")
	if code, _ := f.do("DELETE", "/items/a", ""); code != 500 || f.keys() != "a:甲,b:占用" {
		t.Fatalf("保存失败应恢复列表: %d %s", code, f.keys())
	}
	f.saveErr = nil
	if code, _ := f.do("DELETE", "/items/a", ""); code != 200 || f.keys() != "b:占用" || strings.Join(f.removed, ",") != "a" {
		t.Fatalf("删除结果不符: %d %s %v", code, f.keys(), f.removed)
	}
}

// 单个启停：保存失败时恢复原状态，不调用 Changed。
func TestEngineEnable(t *testing.T) {
	f := newEngineFixture()
	if code, _ := f.do("PUT", "/items/a/enable", `{"enable":true}`); code != 200 || !f.items[0].On || strings.Join(f.changed, ",") != "a" {
		t.Fatalf("启用结果不符: %d %+v %v", code, f.items[0], f.changed)
	}
	f.saveErr = errors.New("磁盘已满")
	if code, _ := f.do("PUT", "/items/a/enable", `{"enable":false}`); code != 500 || !f.items[0].On || len(f.changed) != 1 {
		t.Fatalf("保存失败应恢复启用状态: %d %+v", code, f.items[0])
	}
	if code, _ := f.do("PUT", "/items/x/enable", `{"enable":true}`); code != 404 {
		t.Fatalf("不存在的条目应返回 404: %d", code)
	}
	if code, _ := f.do("PUT", "/items/a/enable", `{"enable":"yes"}`); code != 400 {
		t.Fatalf("请求体无效应返回 400: %d", code)
	}
}

// 排序：数量不符、未知或重复 key 被拒绝；保存失败时恢复原顺序。
func TestEngineOrder(t *testing.T) {
	f := newEngineFixture()
	for _, body := range []string{`{"keys":["a"]}`, `{"keys":["a","x"]}`, `{"keys":["a","a"]}`} {
		if code, _ := f.do("PUT", "/items-order", body); code != 400 || f.keys() != "a:甲,b:乙" {
			t.Fatalf("%s 应被拒绝: %d %s", body, code, f.keys())
		}
	}
	f.saveErr = errors.New("磁盘已满")
	if code, _ := f.do("PUT", "/items-order", `{"keys":["b","a"]}`); code != 500 || f.keys() != "a:甲,b:乙" {
		t.Fatalf("保存失败应恢复顺序: %d %s", code, f.keys())
	}
	f.saveErr = nil
	if code, _ := f.do("PUT", "/items-order", `{"keys":["b","a"]}`); code != 200 || f.keys() != "b:乙,a:甲" {
		t.Fatalf("排序结果不符: %d %s", code, f.keys())
	}
}

// 没有提供 Group 与 Secrets 时不注册对应接口。
func TestEngineOptionalRoutes(t *testing.T) {
	f := newEngineFixture()
	if code, _ := f.do("PUT", "/items-group", `{"keys":["a"],"group":"g"}`); code != 404 && code != 405 {
		t.Fatalf("未提供 Group 时不应注册分组接口: %d", code)
	}
	if code, _ := f.do("GET", "/items/a/secrets", ""); code != 404 && code != 405 {
		t.Fatalf("未提供 Secrets 时不应注册密钥接口: %d", code)
	}
}

// 多个请求并发修改、启停、列表与新增：Mu 串行化全部操作，结束后条目完整（配合 -race）。
func TestEngineConcurrent(t *testing.T) {
	f := newEngineFixture()
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(4)
		go func() {
			defer wg.Done()
			f.do("PUT", "/items/a", fmt.Sprintf(`{"name":"甲%d","secret":"********"}`, i))
		}()
		go func() {
			defer wg.Done()
			f.do("PUT", "/items/b/enable", fmt.Sprintf(`{"enable":%v}`, i%2 == 0))
		}()
		go func() {
			defer wg.Done()
			f.do("GET", "/items", "")
		}()
		go func() {
			defer wg.Done()
			f.do("POST", "/items", fmt.Sprintf(`{"name":"新%d"}`, i))
		}()
	}
	wg.Wait()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.items) != 22 || f.items[0].Key != "a" || f.items[0].Secret != "s1" {
		t.Fatalf("并发操作后条目不符: %d %+v", len(f.items), f.items[0])
	}
	seen := map[string]bool{}
	for _, it := range f.items {
		if seen[it.Key] {
			t.Fatalf("key 重复: %s", it.Key)
		}
		seen[it.Key] = true
	}
}
