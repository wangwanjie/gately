package config

import (
	"sync"
	"testing"
)

func TestWriteHook(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	type call struct {
		name       string
		prev, next string
		nilPrev    bool
		nilNext    bool
	}
	var mu sync.Mutex
	var calls []call
	s.SetWriteHook(func(name string, prev, next []byte) {
		mu.Lock()
		calls = append(calls, call{name, string(prev), string(next), prev == nil, next == nil})
		mu.Unlock()
		// 回调在释放存储锁之后执行：在回调里读取配置不会死锁
		if _, err := s.ReadRaw(name); err != nil && next != nil {
			t.Errorf("read in hook: %v", err)
		}
	})
	if err := s.WriteRaw("a", []byte("1")); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteRaw("a", []byte("1")); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteRaw("a", []byte("2")); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove("a"); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove("a"); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 3 {
		t.Fatalf("calls %+v", calls)
	}
	if !calls[0].nilPrev || calls[0].next != "1" {
		t.Fatalf("create %+v", calls[0])
	}
	if calls[1].prev != "1" || calls[1].next != "2" {
		t.Fatalf("update %+v", calls[1])
	}
	if calls[2].prev != "2" || !calls[2].nilNext {
		t.Fatalf("remove %+v", calls[2])
	}
}
