//go:build !windows

package ssl

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/hooktest"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

// 证书变化脚本测试：变量与正式执行一致；证书文件尚未写入时 certFile/keyFile 标为示例值；缺目录、文件名或脚本时返回 400。
func TestTestMappingScript(t *testing.T) {
	st, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m := New()
	if err := m.Init(module.Env{Store: st, Logs: logbuf.New(100, log.New(io.Discard, "", 0))}); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	m.Routes(sslTestRouter{mux})
	post := func(body string) (int, hooktest.Result, string) {
		req := httptest.NewRequest("POST", "/api/ssl/test-script", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		var res hooktest.Result
		_ = json.Unmarshal(w.Body.Bytes(), &res)
		return w.Code, res, w.Body.String()
	}
	dir := t.TempDir()
	body := func(script string) string {
		b, _ := json.Marshal(testScriptReq{Remark: "*.example.com", Mapping: Mapping{Enable: true, Dir: dir, Script: script}})
		return string(b)
	}
	code, res, raw := post(body(`echo "$certName $GATELY_KEYFILE"`))
	if code != 200 || res.Script == nil || !res.Script.OK || strings.TrimSpace(res.Script.Output) != "_.example.com "+filepath.Join(dir, "_.example.com.key") {
		t.Fatalf("脚本结果不对: %d %s", code, raw)
	}
	samples := map[string]bool{}
	for _, v := range res.Vars {
		samples[v.Name] = v.Sample
	}
	if !samples["certFile"] || !samples["keyFile"] || samples["certDir"] {
		t.Fatalf("文件不存在时应标为示例值: %+v", res.Vars)
	}
	_ = os.WriteFile(filepath.Join(dir, "_.example.com.crt"), []byte("x"), 0o644)
	_, res, _ = post(body("true"))
	for _, v := range res.Vars {
		if v.Name == "certFile" && v.Sample {
			t.Fatalf("文件已存在时不应标为示例值: %+v", v)
		}
	}
	for _, bad := range []string{
		`{"remark":"a","mapping":{"dir":"` + dir + `","script":" "}}`,
		`{"remark":"a","mapping":{"dir":"","script":"true"}}`,
		`{"remark":"","mapping":{"dir":"` + dir + `","script":"true"}}`,
	} {
		if code, _, _ := post(bad); code != http.StatusBadRequest {
			t.Errorf("%s 应返回 400: %d", bad, code)
		}
	}
}

type sslTestRouter struct{ mux *http.ServeMux }

func (tr sslTestRouter) HandleFunc(p string, h http.HandlerFunc) {
	method, path, _ := strings.Cut(p, " ")
	tr.mux.HandleFunc(method+" /api/ssl"+path, h)
}
