package ssl

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/wangwanjie/gately/internal/hooktest"
	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/script"
)

// mappingVarOrder 是证书变化脚本可用变量的展示顺序。
var mappingVarOrder = []string{"certName", "certDir", "certFile", "keyFile"}

// mappingVars 返回证书文件变化后执行脚本使用的变量。
func mappingVars(c *Cert) map[string]string {
	return map[string]string{
		"certName": c.fileBase(),
		"certDir":  c.Mapping.Dir,
		"certFile": filepath.Join(c.Mapping.Dir, c.fileBase()+".crt"),
		"keyFile":  filepath.Join(c.Mapping.Dir, c.fileBase()+".key"),
	}
}

// testScriptReq 是测试证书变化脚本的请求，取对话框中（可以尚未保存的）文件名与映射设置。
type testScriptReq struct {
	Remark  string  `json:"remark"`
	Mapping Mapping `json:"mapping"`
}

// handleTestScript 处理 POST /test-script：按证书变化时相同的变量实际执行一次脚本。
// 证书文件尚未写入目录时（例如新证书还没签发），certFile、keyFile 标为示例值。
func (m *Module) handleTestScript(w http.ResponseWriter, r *http.Request) {
	var req testScriptReq
	if err := httpx.ReadJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	c := &Cert{Remark: strings.TrimSpace(req.Remark), Mapping: req.Mapping}
	if strings.TrimSpace(c.Mapping.Script) == "" {
		httpx.Error(w, http.StatusBadRequest, "脚本内容为空")
		return
	}
	if strings.TrimSpace(c.Mapping.Dir) == "" {
		httpx.Error(w, http.StatusBadRequest, "请先填写目录")
		return
	}
	if c.Remark == "" {
		httpx.Error(w, http.StatusBadRequest, "请先填写文件名")
		return
	}
	vars := mappingVars(c)
	var samples []string
	for _, name := range []string{"certFile", "keyFile"} {
		if _, err := os.Stat(vars[name]); err != nil {
			samples = append(samples, name)
		}
	}
	trial := script.Try(r.Context(), c.Mapping.Script, vars)
	httpx.OK(w, hooktest.Result{Vars: hooktest.NewVars(mappingVarOrder, vars, samples...), Script: &trial})
}
