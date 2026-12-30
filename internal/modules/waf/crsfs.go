package waf

import (
	"embed"
	"io/fs"
	"path"
	"strings"

	crslts "github.com/corazawaf/coraza-coreruleset/lts/v4"
)

// 编译规则时使用的路径，自定义规则里的 Include 也用这些名称，更换规则包时保持不变。
const (
	crsDir           = "@owasp_crs"
	crsSetupFile     = "@crs-setup.conf.example"
	corazaConfigFile = "@coraza.conf-recommended"
)

// 长期支持版规则包（lts/v4）里对应的名称。设置文件用不带 SecDefaultAction 的变体：
// 4.25.1 起默认的设置文件给阶段 1~5 都写了 SecDefaultAction，自定义规则再写同一阶段的会因重复定义而编译失败，
// 引用该实例的站点随之失去 WAF 保护；去掉的几行与引擎默认动作相同，不影响判定。
const (
	ltsDir       = "@owasp_crs_lts"
	ltsSetupFile = "@crs-setup-lts.conf.example-nodefaultact"
)

// recommendedFS 内嵌 Coraza 的推荐配置（取自 coraza-coreruleset v4.25.0，Apache-2.0），长期支持版规则包不含这个文件。
// 暂不使用 Coraza 3.9 附带的新版：其中 200010 会拒绝 GBK 等字符集的表单，只用自定义规则的实例也会受影响。
//
//go:embed rules/coraza.conf-recommended
var recommendedFS embed.FS

// rulesFS 把上面的固定名称对应到规则包与内嵌配置中的实际文件。
type rulesFS struct{}

// Open 实现 fs.FS。
func (rulesFS) Open(name string) (fs.File, error) {
	switch {
	case !fs.ValidPath(name):
		// 含 .. 等的路径不合法，避免拼接后读到规则目录以外的文件
	case name == corazaConfigFile:
		return recommendedFS.Open("rules/coraza.conf-recommended")
	case name == crsSetupFile:
		return crslts.FS.Open(ltsSetupFile)
	case name == crsDir || strings.HasPrefix(name, crsDir+"/"):
		return crslts.FS.Open(path.Join(ltsDir, strings.TrimPrefix(name, crsDir)))
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

// slashFS 把路径里的反斜杠换成正斜杠后再访问底层文件系统。
// Coraza 解析 Include 时对相对路径调用 filepath.Join，Windows 上会把
// "@owasp_crs/REQUEST-901-INITIALIZATION.conf" 变成 "@owasp_crs\REQUEST-901-INITIALIZATION.conf"，
// 而内嵌文件系统（embed.FS）只认正斜杠，结果报 file does not exist。
type slashFS struct {
	base fs.FS
}

// Open 实现 fs.FS，先规范化分隔符。
func (s slashFS) Open(name string) (fs.File, error) {
	return s.base.Open(strings.ReplaceAll(name, `\`, "/"))
}

// crsFS 是编译 WAF 实例时使用的根文件系统：内置 CRS 与推荐配置，并兼容 Windows 路径分隔符。
var crsFS fs.FS = slashFS{base: rulesFS{}}
