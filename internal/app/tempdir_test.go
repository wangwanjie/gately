package app

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// tempDir 代替 t.TempDir 作为用例的目录：每个 App 都订阅了全局事件总线，时间线等记录异步写入配置目录，
// 用例结束时可能还有写入在进行。t.TempDir 只删除一次，删除期间出现新文件就报 directory not empty，这里重试到写入停止。
func tempDir(t testing.TB) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "gately-app-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		deadline := time.Now().Add(5 * time.Second)
		for {
			err := os.RemoveAll(dir)
			if err == nil {
				return
			}
			if time.Now().After(deadline) {
				t.Errorf("清理临时目录失败: %v", err)
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	})
	return dir
}

// 用例结束后仍有协程往目录里写文件时，清理应等写入停止后成功。
func TestTempDirToleratesLateWrites(t *testing.T) {
	var dir string
	done := make(chan struct{})
	t.Run("late", func(t *testing.T) {
		dir = tempDir(t)
		sub := filepath.Join(dir, "timeline")
		if err := os.Mkdir(sub, 0o755); err != nil {
			t.Fatal(err)
		}
		started := make(chan struct{})
		go func() {
			defer close(done)
			stop := time.Now().Add(200 * time.Millisecond)
			for i := 0; time.Now().Before(stop); i++ {
				_ = os.WriteFile(filepath.Join(sub, strconv.Itoa(i)), nil, 0o600)
				if i == 100 {
					close(started)
				}
			}
		}()
		<-started
	})
	<-done
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("目录应已删除: %v", err)
	}
}
