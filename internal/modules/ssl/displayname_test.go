package ssl

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wangwanjie/gately/internal/luckyimport"
)

// TestDisplayNameValidate 验证显示名称可用任意文字、折叠空白并限制长度，文件名仍只接受限定字符（issue #251）。
func TestDisplayNameValidate(t *testing.T) {
	now := time.Now()
	certPEM, keyPEM := selfSigned(t, []string{"nas.example.com"}, now, now.Add(24*time.Hour))
	base := Cert{Source: SourceUpload, CertPEM: certPEM, KeyPEM: keyPEM}

	c := base
	c.Name = "  家里 NAS\n证书/主用  "
	c.Remark = "nas"
	if err := c.Validate(defaultSettings()); err != nil {
		t.Fatalf("显示名称应接受中文与符号: %v", err)
	}
	if c.Name != "家里 NAS 证书/主用" || c.Remark != "nas" {
		t.Fatalf("空白应折叠且文件名不变: %q %q", c.Name, c.Remark)
	}

	c = base
	c.Name = strings.Repeat("证", maxNameLen)
	if err := c.Validate(defaultSettings()); err != nil {
		t.Fatalf("%d 个字符应允许: %v", maxNameLen, err)
	}
	c.Name += "书"
	if err := c.Validate(defaultSettings()); err == nil {
		t.Fatal("超过长度上限应拒绝")
	}

	c = base
	c.Remark = "家里"
	if err := c.Validate(defaultSettings()); err == nil {
		t.Fatal("文件名不应接受中文")
	}

	// 显示名称不能代替映射所需的文件名
	c = base
	c.Name = "家里"
	c.Mapping = Mapping{Enable: true, Dir: "/tmp/certs"}
	if err := c.Validate(defaultSettings()); err == nil {
		t.Fatal("开启映射时文件名不能为空")
	}
}

// TestDisplayNameLabel 验证显示名的优先级，以及没有显示名称的旧配置行为不变、不多写字段。
func TestDisplayNameLabel(t *testing.T) {
	c := Cert{Key: "k", ACME: ACMEConfig{Domains: []string{"a.example.com"}}}
	for _, step := range []struct {
		set  func()
		want string
	}{
		{func() {}, "a.example.com"},
		{func() { c.Remark = "file" }, "file"},
		{func() { c.Name = "显示" }, "显示"},
	} {
		step.set()
		if got := label(&c); got != step.want {
			t.Fatalf("显示名应为 %q，实际 %q", step.want, got)
		}
	}
	raw, _ := json.Marshal(Cert{Key: "k", Remark: "file"})
	if strings.Contains(string(raw), `"name"`) {
		t.Fatalf("没有显示名称时不应写入该字段: %s", raw)
	}
}

// TestDisplayNameKeepsFiles 验证修改显示名称不影响映射文件名、脚本变量与部署哈希，并用于证书匹配结果。
func TestDisplayNameKeepsFiles(t *testing.T) {
	m := newTestModule(t)
	now := time.Now()
	certPEM, keyPEM := selfSigned(t, []string{"nas.example.com"}, now, now.Add(24*time.Hour))
	dir := filepath.Join(t.TempDir(), "certs")
	c := Cert{Key: "a", Remark: "nas", Enable: true, Source: SourceUpload, CertPEM: certPEM, KeyPEM: keyPEM,
		Mapping: Mapping{Enable: true, Dir: dir}}
	d := Deploy{Enable: true, Type: "local", Dir: dir}
	before := deployHash(&c, &d)
	c.Name = "家里 NAS"
	if deployHash(&c, &d) != before {
		t.Fatal("修改显示名称不应触发重新部署")
	}
	if got := mappingVars(&c)["certName"]; got != "nas" {
		t.Fatalf("certName 应为文件名，实际 %q", got)
	}
	m.cfg.Certs = []Cert{c}
	m.changedLocked("a")
	if _, err := os.Stat(filepath.Join(dir, "nas.crt")); err != nil {
		t.Fatalf("映射文件应使用文件名: %v", err)
	}
	if got := m.CertFor([]string{"nas.example.com"}, "")["nas.example.com"].Name; got != "家里 NAS" {
		t.Fatalf("匹配结果应为显示名称，实际 %q", got)
	}
}

// TestDisplayNameImportDedup 验证给已导入的证书加上显示名称后，再次导入仍按文件名识别为重复。
func TestDisplayNameImportDedup(t *testing.T) {
	m := newTestModule(t)
	now := time.Now()
	certPEM, keyPEM := selfSigned(t, []string{"nas.example.com"}, now, now.Add(24*time.Hour))
	m.cfg.Certs = []Cert{{Key: "a", Name: "家里 NAS", Remark: "nas", Source: SourceUpload, CertPEM: certPEM, KeyPEM: keyPEM}}
	raw, _ := json.Marshal([]map[string]any{{"Enable": true, "AddFrom": "file", "Remark": "nas", "CertBase64": encodeB64(certPEM), "KeyBase64": encodeB64(keyPEM)}})
	rep, err := m.ImportLucky(map[string]json.RawMessage{"SSLCertficateList": raw}, luckyimport.Options{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Found != 1 || rep.Imported != 0 || !strings.Contains(strings.Join(rep.Warnings, "\n"), "nas") {
		t.Fatalf("应识别为重复: %+v", rep)
	}
}
