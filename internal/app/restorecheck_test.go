package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/apitoken"
	"github.com/wangwanjie/gately/internal/explain"
)

// dirSnapshot 记录配置目录下的配置文件、历史版本与 backup-* 目录（路径、大小、修改时间与内容摘要），用于断言没有任何写入。
func dirSnapshot(t *testing.T, dir string) string {
	t.Helper()
	var lines []string
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, _ := d.Info()
		rel, _ := filepath.Rel(dir, p)
		// 审计日志与运行日志按请求追加（与预检无关），只比较配置文件、历史版本与恢复时创建的 backup-* 目录
		if rel == "." || rel == "audit.log" || rel == "logs" || strings.HasPrefix(rel, "logs"+string(filepath.Separator)) {
			return nil
		}
		line := rel + "|" + strconv.FormatBool(d.IsDir()) + "|" + info.ModTime().Format(time.RFC3339Nano)
		if !d.IsDir() {
			b, _ := os.ReadFile(p)
			sum := sha256.Sum256(b)
			line += "|" + strconv.Itoa(len(b)) + "|" + hex.EncodeToString(sum[:])
		}
		lines = append(lines, line)
		return nil
	})
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

// TestRestoreCheckNoWrite 验证恢复预检列出按对象的变化，配置目录在预检前后完全一致，且不请求重启。
func TestRestoreCheckNoWrite(t *testing.T) {
	a, srv, c := loginApp(t)
	addRule := func(name string) string {
		rule := map[string]any{"name": name, "enable": false, "protocols": []string{"tcp4"}, "listenAddress": "127.0.0.1",
			"listenPorts": strconv.Itoa(freeTCPPort(t)), "targetAddresses": []string{"127.0.0.1"}, "targetPorts": "80"}
		code, body := doJSON(t, c, "POST", srv.URL+"/api/portforward/rules", rule)
		if code != 200 {
			t.Fatalf("%d %s", code, body)
		}
		var v struct {
			Key string `json:"key"`
		}
		_ = json.Unmarshal(body, &v)
		return v.Key
	}
	keep := addRule("保留")
	gone := addRule("备份后删除")
	resp, err := c.Get(srv.URL + "/api/system/backup")
	if err != nil {
		t.Fatal(err)
	}
	backup, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	// 备份之后：删除一条、新增一条、修改一条
	if code, body := doJSON(t, c, "DELETE", srv.URL+"/api/portforward/rules/"+gone, nil); code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	added := addRule("备份后新增")
	if code, body := doJSON(t, c, "PUT", srv.URL+"/api/portforward/rules/"+keep, map[string]any{"name": "保留（改名）", "enable": false, "protocols": []string{"tcp4"},
		"listenAddress": "127.0.0.1", "listenPorts": strconv.Itoa(freeTCPPort(t)), "targetAddresses": []string{"127.0.0.1"}, "targetPorts": "81"}); code != 200 {
		t.Fatalf("%d %s", code, body)
	}

	before := dirSnapshot(t, a.opts.ConfigDir)
	code, body := restoreWithFields(t, c, srv.URL+"/api/system/restore/check", backup, nil)
	if code != 200 {
		t.Fatalf("预检失败 %d %s", code, body)
	}
	if after := dirSnapshot(t, a.opts.ConfigDir); after != before {
		t.Fatalf("预检不应写入任何文件：\n前 %s\n后 %s", before, after)
	}
	select {
	case <-a.restartCh:
		t.Fatal("预检不应请求重启")
	case <-time.After(300 * time.Millisecond):
	}
	var res restoreCheckResult
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatal(err)
	}
	if !res.SessionsReset || !res.Restart {
		t.Fatalf("恢复账号文件应提示会话失效: %+v", res)
	}
	files := map[string]explain.FileChange{}
	for _, f := range res.Files {
		files[f.Name] = f
	}
	pf := files["portforward"]
	if pf.Change != explain.ChangeModified {
		t.Fatalf("portforward 应为修改: %+v", pf)
	}
	changes := map[string]string{}
	for _, o := range pf.Objects {
		if o.Collection == "rules" {
			changes[o.Key] = o.Change
		}
	}
	// 恢复备份：备份后新增的规则会被删除，备份后删除的规则会恢复，改名的规则会被改回
	if changes[added] != explain.ChangeRemoved || changes[gone] != explain.ChangeAdded || changes[keep] != explain.ChangeModified {
		t.Fatalf("对象变化异常: %v", changes)
	}
	if acc := files[accountName]; len(acc.Objects) != 0 {
		t.Fatalf("账号文件不应列出对象: %+v", acc)
	}
	if res.Summary.Added < 1 || res.Summary.Removed < 1 || res.Summary.Modified < 1 {
		t.Fatalf("统计异常: %+v", res.Summary)
	}

	// keepAccount=1：不恢复账号文件，不提示会话失效
	code, body = restoreWithFields(t, c, srv.URL+"/api/system/restore/check", backup, map[string]string{"keepAccount": "1"})
	if code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	res = restoreCheckResult{}
	_ = json.Unmarshal(body, &res)
	if res.SessionsReset {
		t.Fatal("保留账号时不应提示会话失效")
	}
	for _, f := range res.Files {
		if f.Name == accountName && f.Change != explain.ChangeKept {
			t.Fatalf("保留账号时账号文件应为 kept: %+v", f)
		}
	}
	// 非法备份同样拒绝，且不写入
	if code, _ := restoreWithFields(t, c, srv.URL+"/api/system/restore/check", zipOf(t, map[string]string{"x.json": "{}"}), nil); code != 400 {
		t.Fatalf("缺少账号文件应被拒绝，实际 %d", code)
	}
	if code, _ := restoreWithFields(t, c, srv.URL+"/api/system/restore/check", []byte("not a zip"), nil); code != 400 {
		t.Fatalf("损坏的备份应被拒绝，实际 %d", code)
	}
	if after := dirSnapshot(t, a.opts.ConfigDir); after != before {
		t.Fatal("被拒绝的预检不应写入任何文件")
	}
	// 预检与恢复一样只允许登录会话：令牌不可调用
	if need := apitoken.Required("POST", "/api/system/restore/check"); need != apitoken.Denied {
		t.Fatalf("令牌不应能调用预检: %q", need)
	}
}

// TestHistoryChanges 验证历史版本的对象级变化说明，以及回滚前后的读取不写入。
func TestHistoryChanges(t *testing.T) {
	a, srv, c := loginApp(t)
	rule := map[string]any{"name": "a", "enable": false, "protocols": []string{"tcp4"}, "listenAddress": "127.0.0.1",
		"listenPorts": strconv.Itoa(freeTCPPort(t)), "targetAddresses": []string{"127.0.0.1"}, "targetPorts": "80"}
	for i := 0; i < 2; i++ {
		if code, body := doJSON(t, c, "POST", srv.URL+"/api/portforward/rules", rule); code != 200 {
			t.Fatalf("%d %s", code, body)
		}
	}
	vs, err := a.store.Versions("portforward")
	if err != nil || len(vs) == 0 {
		t.Fatalf("应有历史版本: %v %v", vs, err)
	}
	before := dirSnapshot(t, a.opts.ConfigDir)
	code, body := doJSON(t, c, "GET", srv.URL+"/api/history/portforward/"+vs[0].ID+"/changes", nil)
	if code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	var out struct {
		File    explain.FileChange `json:"file"`
		Summary explain.Summary    `json:"summary"`
	}
	_ = json.Unmarshal(body, &out)
	if out.File.Name != "portforward" || out.Summary.Removed < 1 {
		t.Fatalf("回滚到较早版本应删除之后新增的规则: %s", body)
	}
	if dirSnapshot(t, a.opts.ConfigDir) != before {
		t.Fatal("查看变化不应写入")
	}
	if code, _ := doJSON(t, c, "GET", srv.URL+"/api/history/portforward/nope/changes", nil); code != http.StatusNotFound {
		t.Fatalf("不存在的版本应返回 404，实际 %d", code)
	}
}
