package explain

import (
	"strings"
	"testing"
)

func TestDiffObjectsCollectionsAndNested(t *testing.T) {
	cur := []byte(`{"settings":{"a":1},"listeners":[
		{"key":"l1","name":"主","port":443,"sites":[{"key":"s1","name":"相册","x":1},{"key":"s2","domains":["b.test"]}]},
		{"key":"l2","name":"旧","sites":[]}],"secret":"old"}`)
	next := []byte(`{"settings":{"a":2},"listeners":[
		{"key":"l1","name":"主","port":443,"sites":[{"key":"s1","name":"相册","x":2},{"key":"s3","domains":["c.test"]}]},
		{"key":"l3","name":"新"}],"extra":true,"secret":"new-password"}`)
	got := DiffObjects(cur, next)
	byKey := map[string]ObjectChange{}
	for _, o := range got {
		byKey[o.Collection+o.Field+"/"+o.Key] = o
	}
	want := map[string]string{"listeners/l1": ChangeModified, "listeners/l2": ChangeRemoved, "listeners/l3": ChangeAdded,
		"settings/": ChangeModified, "extra/": ChangeAdded, "secret/": ChangeModified}
	if len(byKey) != len(want) {
		t.Fatalf("变化 %+v，预期 %v", got, want)
	}
	for k, v := range want {
		if byKey[k].Change != v {
			t.Fatalf("%s: %s，预期 %s", k, byKey[k].Change, v)
		}
	}
	l1 := byKey["listeners/l1"]
	kids := map[string]string{}
	for _, c := range l1.Children {
		kids[c.Collection+"/"+c.Key+"/"+c.Name] = c.Change
	}
	if kids["sites/s1/相册"] != ChangeModified || kids["sites/s2/b.test"] != ChangeRemoved || kids["sites/s3/c.test"] != ChangeAdded || len(kids) != 3 {
		t.Fatalf("站点变化异常: %v", kids)
	}
	// 差异只含 key、名称与变化类型，不含字段取值
	for _, o := range got {
		if strings.Contains(o.Name, "password") {
			t.Fatal("差异中不应出现字段取值")
		}
	}
}

func TestDiffFiles(t *testing.T) {
	cur := map[string][]byte{"a": []byte(`{"rules":[{"key":"1"}]}`), "b": []byte(`{"x": 1, "y": [1,2]}`), "c": []byte(`{}`)}
	next := map[string][]byte{"a": []byte(`{"rules":[{"key":"1"},{"key":"2","name":"二"}]}`), "b": []byte("{\"y\":[1,2],\n \"x\":1}"), "d": []byte(`{"rules":[{"key":"9"}]}`), "e": []byte(`{bad`)}
	files := DiffFiles(cur, next)
	got := map[string]FileChange{}
	names := []string{}
	for _, f := range files {
		got[f.Name] = f
		names = append(names, f.Name)
	}
	if strings.Join(names, ",") != "a,b,c,d,e" {
		t.Fatalf("应按名称排序: %v", names)
	}
	if got["a"].Change != ChangeModified || len(got["a"].Objects) != 1 || got["a"].Objects[0].Name != "二" {
		t.Fatalf("a: %+v", got["a"])
	}
	if got["b"].Change != ChangeUnchanged {
		t.Fatalf("字段顺序与空白不同应视为不变: %+v", got["b"])
	}
	if got["c"].Change != ChangeKept || got["d"].Change != ChangeAdded || got["d"].Objects[0].Change != ChangeAdded || got["e"].Change != ChangeInvalid {
		t.Fatalf("文件变化异常: %+v", files)
	}
	s := Summarize(files)
	if s.Added != 2 || s.Modified != 0 || s.Removed != 0 {
		t.Fatalf("统计异常: %+v", s)
	}
	// 非集合数组（元素不是带 key 的对象）按字段整体比较
	o := DiffObjects([]byte(`{"list":[1,2]}`), []byte(`{"list":[1,3]}`))
	if len(o) != 1 || o[0].Field != "list" || o[0].Change != ChangeModified {
		t.Fatalf("普通数组应按字段比较: %+v", o)
	}
	// 当前为空（新文件）时全部为新增
	o = DiffObjects(nil, []byte(`{"rules":[{"key":"1"}],"settings":{}}`))
	if len(o) != 2 {
		t.Fatalf("新文件应全部为新增: %+v", o)
	}
}
