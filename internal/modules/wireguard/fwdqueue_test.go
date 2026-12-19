package wireguard

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/logbuf"
)

// 执行中的任务不阻塞登记；同一实例未执行的登记只执行最新的一次；按登记顺序执行；wait 等到全部完成
func TestFwdQueue(t *testing.T) {
	release := make(chan struct{})
	var mu sync.Mutex
	var ran []string
	type result struct {
		key string
		gen uint64
		err error
	}
	var results []result
	q := newFwdQueue(func(key string, gen uint64, _ []string, err error) {
		mu.Lock()
		results = append(results, result{key, gen, err})
		mu.Unlock()
	})
	q.run = func(_ context.Context, key string, r fwdRules) ([]string, error) {
		if key == "slow" {
			<-release
		}
		mu.Lock()
		ran = append(ran, key+":"+r.Iface)
		mu.Unlock()
		if key == "bad" {
			return nil, errors.New("boom")
		}
		return nil, nil
	}
	q.put("slow", fwdRules{Iface: "wg0", Forward: true})
	time.Sleep(20 * time.Millisecond)

	// 慢任务执行期间登记立即返回
	start := time.Now()
	q.put("a", fwdRules{Iface: "wg1", Forward: true})
	q.put("bad", fwdRules{Iface: "wg2", Forward: true})
	last := q.put("a", fwdRules{Iface: "wg1b"})
	if d := time.Since(start); d > 50*time.Millisecond {
		t.Fatalf("登记被执行中的任务阻塞 %v", d)
	}
	if q.wait(50 * time.Millisecond) {
		t.Fatal("慢任务未完成时 wait 不应返回 true")
	}
	close(release)
	if !q.wait(2 * time.Second) {
		t.Fatal("wait 超时")
	}
	mu.Lock()
	defer mu.Unlock()
	want := []string{"slow:wg0", "bad:wg2", "a:wg1b"}
	if len(ran) != len(want) {
		t.Fatalf("执行顺序 %v，应为 %v", ran, want)
	}
	for i := range want {
		if ran[i] != want[i] {
			t.Fatalf("执行顺序 %v，应为 %v", ran, want)
		}
	}
	if results[1].key != "bad" || results[1].err == nil || results[2].gen != last {
		t.Fatalf("回调结果 %+v", results)
	}
	// 空闲后再次登记会重新启动后台协程
	q.put("c", fwdRules{Iface: "wg3"})
	mu.Unlock()
	ok := q.wait(time.Second)
	mu.Lock()
	if !ok || ran[len(ran)-1] != "c:wg3" {
		t.Fatalf("再次登记未执行: %v", ran)
	}
}

// 回写结果只认最近一次登记：执行期间又修改了配置时，旧结果不显示在运行状态中
func TestFwdDoneStaleGen(t *testing.T) {
	m := New()
	m.logs = logbuf.New(100, nil)
	m.runs["k"] = &instRuntime{fwdGen: 2}
	m.fwdDone("k", 1, []string{"旧提示"}, nil)
	if len(m.runs["k"].fwdNotes) != 0 {
		t.Fatalf("旧结果不应回写: %v", m.runs["k"].fwdNotes)
	}
	m.fwdDone("k", 2, []string{"IP 转发未开启"}, errors.New("写入失败"))
	if n := m.runs["k"].fwdNotes; len(n) != 2 || n[1] != "写入失败" {
		t.Fatalf("fwdNotes = %v", n)
	}
}
