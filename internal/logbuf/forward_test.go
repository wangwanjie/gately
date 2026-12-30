package logbuf

import "testing"

// 转发只收到达到最低级别的日志；没有开启转发时不增加内存分配。
func TestSetForward(t *testing.T) {
	b := New(10, nil)
	b.SetMinLevel(LevelInfo)
	var got []Entry
	b.SetForward(func(e *Entry) { got = append(got, *e) })
	b.Add(LevelDebug, "s", "a")
	b.AddFields(LevelWarn, "s", "b", Fields{FieldIP: "1.1.1.1"})
	b.SetForward(nil)
	b.Add(LevelInfo, "s", "c")
	if len(got) != 1 || got[0].Message != "b" || got[0].Seq != 1 || got[0].Fields[FieldIP] != "1.1.1.1" {
		t.Fatalf("%+v", got)
	}
	for range 20 {
		b.Add(LevelInfo, "s", "c")
	}
	if n := testing.AllocsPerRun(1000, func() { b.Add(LevelInfo, "s", "c") }); n != 0 {
		t.Errorf("未开启转发时每条日志分配 %v 次", n)
	}
}
