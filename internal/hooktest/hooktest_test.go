package hooktest

import "testing"

// 先按给定顺序，其余按名称排序；示例值按名称标记，给定顺序中不存在的变量跳过。
func TestNewVars(t *testing.T) {
	vars := NewVars([]string{"b", "missing", "a"}, map[string]string{"a": "1", "b": "2", "STUN_x_PORT": "3", "c": "4"}, "a")
	got := ""
	for _, v := range vars {
		got += v.Name + "=" + v.Value
		if v.Sample {
			got += "*"
		}
		got += " "
	}
	if got != "b=2 a=1* STUN_x_PORT=3 c=4 " {
		t.Fatalf("顺序或示例标记不对: %q", got)
	}
}
