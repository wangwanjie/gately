package stun

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// notifiedStore 按规则 Key 记录最近一次全部通知成功的「公网地址|通知目标指纹」并落盘，
// 重启 Gately、保存规则后重建运行实例时，「仅地址变化时通知」据此判断地址是否真的变了。
type notifiedStore struct {
	mu   sync.Mutex
	path string
	m    map[string]string
}

func loadNotified(dir string) *notifiedStore {
	s := &notifiedStore{path: filepath.Join(dir, "stun-notified.json"), m: map[string]string{}}
	if b, err := os.ReadFile(s.path); err == nil {
		_ = json.Unmarshal(b, &s.m)
		if s.m == nil {
			s.m = map[string]string{}
		}
	}
	return s
}

func (s *notifiedStore) get(key string) string {
	if s == nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.m[key]
}

func (s *notifiedStore) set(key, addr string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m[key] == addr {
		return
	}
	s.m[key] = addr
	s.saveLocked()
}

// prune 删除已不存在规则的记录。
func (s *notifiedStore) prune(keys map[string]bool) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.m)
	for k := range s.m {
		if !keys[k] {
			delete(s.m, k)
		}
	}
	if len(s.m) != n {
		s.saveLocked()
	}
}

func (s *notifiedStore) saveLocked() {
	b, err := json.Marshal(s.m)
	if err != nil {
		return
	}
	tmp := s.path + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, s.path)
	}
}
