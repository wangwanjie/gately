package app

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/wangwanjie/gately/internal/demo"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/wangwanjie/gately/internal/httpx"
	"github.com/wangwanjie/gately/internal/i18n"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/outbound"
	"github.com/wangwanjie/gately/internal/releasesig"
	"github.com/wangwanjie/gately/internal/version"
)

// ---- 在线升级 ----
//
// 只在 Linux 二进制部署（systemd、PVE LXC、手动安装的 OpenWrt 等）中开放：下载与本机平台对应的发布包，
// 先用编进程序的公钥验证 checksums.txt 的 minisign 签名（checksums.txt.minisig），再核对其中的 SHA-256，试运行新二进制确认能在本机执行并读出版本号，
// 再原地替换可执行文件并以相同参数重启。旧版本保留为同目录下的 <文件名>.old，便于手动回滚。
// Docker 镜像与飞牛 fnOS 安装包分别由镜像更新与应用中心负责升级，不提供在线升级。
// OpenWrt 的 ipk / apk 安装包与 Debian / Ubuntu 的 deb 安装包同样不原地替换可执行文件（会让包管理器记录的版本与实际运行的版本不一致），
// 而是下载发布页对应架构的安装包，核对签名与 SHA-256 后交给 opkg / apk / dpkg 安装：
// OpenWrt 由安装包自带的脚本重启服务；deb 的安装脚本在在线升级时不重启服务（systemd 停止服务会连同正在执行的 dpkg 一起结束），由本进程装完后重启。

// 不支持在线升级的原因，前端据此显示对应的升级方式
const (
	upgradeReasonOS       = "os"       // 非 Linux 系统
	upgradeReasonDocker   = "docker"   // 运行在 Docker / Podman 容器中
	upgradeReasonFnOS     = "fnos"     // 飞牛 fnOS 安装包
	upgradeReasonOpkg     = "opkg"     // OpenWrt 24.10 及以前的 ipk 安装包（系统里找不到 opkg 命令时才作为不可升级的原因）
	upgradeReasonApk      = "apk"      // OpenWrt 25.12 起的 apk 安装包（系统里找不到 apk 命令时才作为不可升级的原因）
	upgradeReasonDpkg     = "dpkg"     // Debian / Ubuntu 的 deb 安装包（apt 仓库或发布页下载；系统里找不到 dpkg 命令时才作为不可升级的原因）
	upgradeReasonReadonly = "readonly" // 可执行文件所在目录不可写
	upgradeReasonCustom   = "custom"   // 定制构建（去掉了部分模块或语言），在线升级下载的发布页完整包会装回全部功能
	upgradeReasonHomebrew = "homebrew" // 通过 Homebrew 安装（macOS / Linux），由 brew upgrade 升级
	// upgradeReasonPackage 仅用于拒绝上传升级包：安装包部署只能经包管理器升级
	upgradeReasonPackage = "package"
)

const (
	// maxUpgradeArchive 为发布压缩包的大小上限，maxUpgradeBinary 为解压后二进制的大小上限
	maxUpgradeArchive = 128 << 20
	maxUpgradeBinary  = 256 << 20
	// upgradeTimeout 为一次在线升级（查询版本、下载、校验）的总时长上限
	upgradeTimeout = 10 * time.Minute
)

// 以下变量在测试中可替换
var (
	upgradeGOOS       = runtime.GOOS
	upgradeGOARCH     = runtime.GOARCH
	upgradeExecutable = os.Executable
	// upgradeLookPath 在 PATH 中查找包管理器命令
	upgradeLookPath = exec.LookPath
	// runPackageInstaller 用包管理器安装本地安装包，返回包管理器的输出
	runPackageInstaller = runPackageInstallerCmd
	// containerMarkers 存在任一文件即视为运行在 Docker / Podman 容器中。
	// 这两个文件由容器运行时在创建容器时生成，PVE 用 OCI 镜像创建的 LXC 中不存在，仍可在线升级
	containerMarkers = []string{"/.dockerenv", "/run/.containerenv"}
	// OpenWrt 与 deb 安装包把程序装到 packagedExecutable，并分别在 opkg 的包信息目录、apk 的已安装数据库与 dpkg 的包信息目录中留下记录
	packagedExecutable = "/usr/bin/gately"
	opkgControlFile    = "/usr/lib/opkg/info/gately.control"
	apkInstalledDB     = "/lib/apk/db/installed"
	dpkgListFile       = "/var/lib/dpkg/info/gately.list"
	// upgradeTrustedKeys 为验证发布签名的受信公钥
	upgradeTrustedKeys = releasesig.TrustedKeys()
)

// upgradeReasonText 是拒绝在线升级时返回的说明。
var upgradeReasonText = map[string]string{
	upgradeReasonOS:       "在线升级只支持 Linux，请下载新版本后手动替换程序",
	upgradeReasonDocker:   "运行在容器中，请拉取新镜像后重建容器",
	upgradeReasonFnOS:     "飞牛 fnOS 安装包请在应用中心手动安装新版 .fpk",
	upgradeReasonOpkg:     "通过 OpenWrt 安装包安装，但系统中找不到 opkg 命令，请下载新版 .ipk 后手动安装升级",
	upgradeReasonApk:      "通过 OpenWrt 安装包安装，但系统中找不到 apk 命令，请下载新版 .apk 后手动安装升级",
	upgradeReasonDpkg:     "通过 deb 安装包安装，但系统中找不到 dpkg 命令，请用 apt 升级",
	upgradeReasonPackage:  "通过安装包（OpenWrt ipk / apk 或 deb）安装，不支持上传升级包替换程序，请在线升级或使用包管理器升级（apt upgrade、opkg install、apk add --allow-untrusted）",
	upgradeReasonReadonly: "程序所在目录不可写，无法在线升级",
	upgradeReasonCustom:   "这是定制构建，在线升级会装回完整版本；请到 https://build.gately.cn 用相同选项生成新版本后上传升级包",
	upgradeReasonHomebrew: "通过 Homebrew 安装，请运行 brew upgrade gately 升级，再用 brew services restart gately 重启",
}

// upgradeSupport 描述当前部署方式能否在线升级。
type upgradeSupport struct {
	Supported bool   `json:"supported"`
	Reason    string `json:"reason,omitempty"`
	// Executable 为将被替换的可执行文件路径
	Executable string `json:"executable,omitempty"`
	// Custom 为定制构建：可以上传升级包，但不提供在线下载升级
	Custom bool `json:"custom,omitempty"`
	// Package 为安装包部署所用的包管理器（opkg / apk / dpkg）：在线升级下载安装包并交给它安装，不支持上传升级包
	Package string `json:"package,omitempty"`
}

func (a *App) upgradeSupport() upgradeSupport {
	sup := a.deployUpgradeSupport()
	// 在线升级下载的是发布页的完整版本，定制构建升级后会变回完整版本，因此只允许上传升级包
	sup.Custom = a.buildProfile().Custom
	return sup
}

// deployUpgradeSupport 按部署方式判断能否替换可执行文件。
func (a *App) deployUpgradeSupport() upgradeSupport {
	// Homebrew 安装的程序位于 <前缀>/Cellar/gately/<版本>/ 下，原地替换会让 brew 记录的版本与实际不一致，
	// macOS 与 Linux 都交给 brew upgrade；放在系统判断之前，macOS 上也能给出 brew 的升级方式
	if exe, err := upgradeExecutable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		if homebrewInstalled(exe) {
			return upgradeSupport{Reason: upgradeReasonHomebrew, Executable: exe}
		}
	}
	if upgradeGOOS != "linux" {
		return upgradeSupport{Reason: upgradeReasonOS}
	}
	for _, m := range containerMarkers {
		if fileExists(m) {
			return upgradeSupport{Reason: upgradeReasonDocker}
		}
	}
	exe, err := upgradeExecutable()
	if err != nil {
		return upgradeSupport{Reason: upgradeReasonReadonly}
	}
	// 可执行文件是符号链接时替换链接指向的真实文件
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	// 飞牛安装包以统一网关方式运行，程序位于 /var/apps/<应用>/ 下，运行时带有 TRIM_APPDEST 环境变量
	if a.opts.GatewaySocket != "" || os.Getenv("TRIM_APPDEST") != "" || strings.HasPrefix(exe, "/var/apps/") {
		return upgradeSupport{Reason: upgradeReasonFnOS, Executable: exe}
	}
	if mgr := packageManagerReason(exe); mgr != "" {
		// 安装包部署经包管理器在线升级；系统里找不到包管理器命令时无法升级，提示手动安装
		if _, err := upgradeLookPath(mgr); err != nil {
			return upgradeSupport{Reason: mgr, Executable: exe}
		}
		return upgradeSupport{Supported: true, Executable: exe, Package: mgr}
	}
	if !dirWritable(filepath.Dir(exe)) {
		return upgradeSupport{Reason: upgradeReasonReadonly, Executable: exe}
	}
	return upgradeSupport{Supported: true, Executable: exe}
}

// packageManagerReason 判断程序是否由 OpenWrt 的 ipk / apk 安装包或 deb 安装包安装，是则返回对应的包管理器。
// 只认安装包的程序路径，同一台设备上另行手动部署到其他目录的程序仍可在线升级。
func packageManagerReason(exe string) string {
	if exe != packagedExecutable {
		return ""
	}
	if fileExists(opkgControlFile) {
		return upgradeReasonOpkg
	}
	if apkInstalled("gately") {
		return upgradeReasonApk
	}
	if fileExists(dpkgListFile) {
		return upgradeReasonDpkg
	}
	return ""
}

// homebrewInstalled 判断可执行文件是否位于 Homebrew 的 Cellar 中（<前缀>/Cellar/gately/<版本>/bin/gately）。
func homebrewInstalled(exe string) bool {
	return strings.Contains(filepath.ToSlash(exe), "/Cellar/gately/")
}

// apkInstalled 在 apk 的已安装数据库中查找软件包：每个包是以空行分隔的一段，包名写在 "P:" 行。
func apkInstalled(name string) bool {
	f, err := os.Open(apkInstalledDB)
	if err != nil {
		return false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if sc.Text() == "P:"+name {
			return true
		}
	}
	return false
}

// dirWritable 通过创建临时文件判断目录是否可写，比检查权限位更能反映只读挂载等情况。
func dirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".gately-wtest-*")
	if err != nil {
		return false
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	return true
}

// validateProxyURL 校验代理地址，支持 http、https 与 socks5。
func validateProxyURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "socks5" && u.Scheme != "socks5h") {
		return fmt.Errorf("更新代理地址需为 http://、https:// 或 socks5:// 开头的地址，例如 http://127.0.0.1:7890")
	}
	return nil
}

// updateClient 返回访问 GitHub 检查与下载新版本使用的客户端：设置了更新代理时走该代理，
// 否则沿用默认客户端（遵循 HTTPS_PROXY 等环境变量）。
func (a *App) updateClient() *http.Client {
	p := a.settingsSnapshot().UpdateProxy
	if p == "" {
		return outbound.DefaultClient()
	}
	u, err := url.Parse(p)
	if err != nil {
		// 保存设置时已校验，这里仅防御异常配置
		return outbound.DefaultClient()
	}
	return &http.Client{Transport: outbound.ProxyTransport(u)}
}

// releaseAPI 是检查更新使用的地址，只在用户点击“检查更新”或执行在线升级时访问。
var releaseAPI = "https://api.github.com/repos/wangwanjie/gately/releases/latest"

type releaseAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

type releaseInfo struct {
	TagName     string         `json:"tag_name"`
	HTMLURL     string         `json:"html_url"`
	Body        string         `json:"body"`
	PublishedAt time.Time      `json:"published_at"`
	Assets      []releaseAsset `json:"assets"`
}

func (r *releaseInfo) asset(name string) *releaseAsset {
	for i := range r.Assets {
		if r.Assets[i].Name == name {
			return &r.Assets[i]
		}
	}
	return nil
}

// fetchLatestRelease 查询 GitHub 上的最新正式版本。
func fetchLatestRelease(ctx context.Context, client *http.Client) (*releaseInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releaseAPI, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("无法访问 GitHub: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		// 匿名访问 API 每小时限额很低，共用出口 IP 时容易用完而返回 403/429；改读网页上的发布页，不受 API 限额影响
		rel, webErr := fetchLatestReleaseWeb(ctx, client)
		if webErr != nil {
			return nil, fmt.Errorf("GitHub API 返回 %s（多为匿名访问次数用完），改读发布页也失败: %v", resp.Status, webErr)
		}
		return rel, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub 返回 %s", resp.Status)
	}
	var rel releaseInfo
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&rel); err != nil {
		return nil, fmt.Errorf("解析版本信息失败: %v", err)
	}
	return &rel, nil
}

// releaseWebBase 是发布页地址，API 限额用完时用它确定最新版本并列出附件。
var releaseWebBase = "https://github.com/wangwanjie/gately"

// releaseAssetHrefRe 匹配发布页附件列表中的下载链接，捕获文件名。
var releaseAssetHrefRe = regexp.MustCompile(`href="[^"]*/releases/download/[^"/]+/([^"/?]+)"`)

// fetchLatestReleaseWeb 不经过 API，读取 releases/latest 的跳转得到最新标签，
// 再读 expanded_assets 页面得到附件列表。附件大小未知（记为 0），下载进度改用响应头的长度。
func fetchLatestReleaseWeb(ctx context.Context, client *http.Client) (*releaseInfo, error) {
	// 复制客户端并禁止自动跳转，以便读取 Location 中的标签
	noRedirect := *client
	noRedirect.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releaseWebBase+"/releases/latest", nil)
	if err != nil {
		return nil, err
	}
	resp, err := noRedirect.Do(req)
	if err != nil {
		return nil, fmt.Errorf("无法访问 GitHub: %v", err)
	}
	resp.Body.Close()
	loc := resp.Header.Get("Location")
	i := strings.LastIndex(loc, "/releases/tag/")
	if resp.StatusCode < 300 || resp.StatusCode >= 400 || i < 0 {
		return nil, fmt.Errorf("GitHub 返回 %s", resp.Status)
	}
	tag, err := url.PathUnescape(loc[i+len("/releases/tag/"):])
	if err != nil || tag == "" {
		return nil, errors.New("无法从发布页识别最新版本")
	}
	rel := &releaseInfo{TagName: tag, HTMLURL: releaseWebBase + "/releases/tag/" + url.PathEscape(tag)}
	areq, err := http.NewRequestWithContext(ctx, http.MethodGet, releaseWebBase+"/releases/expanded_assets/"+url.PathEscape(tag), nil)
	if err != nil {
		return nil, err
	}
	aresp, err := client.Do(areq)
	if err != nil {
		return nil, fmt.Errorf("无法访问 GitHub: %v", err)
	}
	defer aresp.Body.Close()
	if aresp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub 返回 %s", aresp.Status)
	}
	page, err := io.ReadAll(io.LimitReader(aresp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("无法访问 GitHub: %v", err)
	}
	seen := map[string]bool{}
	for _, m := range releaseAssetHrefRe.FindAllStringSubmatch(string(page), -1) {
		name, err := url.PathUnescape(m[1])
		if err != nil || seen[name] {
			continue
		}
		seen[name] = true
		rel.Assets = append(rel.Assets, releaseAsset{
			Name: name,
			URL:  releaseWebBase + "/releases/download/" + url.PathEscape(tag) + "/" + url.PathEscape(name),
		})
	}
	if len(rel.Assets) == 0 {
		return nil, errors.New("发布页中没有找到附件")
	}
	return rel, nil
}

// progressReader 在读取时累计字节数并回调，用于报告下载进度。
type progressReader struct {
	r    io.Reader
	n    int64
	tick func(n int64)
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	if n > 0 {
		p.n += int64(n)
		p.tick(p.n)
	}
	return n, err
}

// downloadBytes 下载文件到内存，超过 limit 字节视为异常。
// progress 非空时随下载回调已下载与总字节数（服务器未给出长度时 total 为 0）。
func downloadBytes(ctx context.Context, client *http.Client, rawURL string, limit int64, progress func(done, total int64)) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("下载 %s 失败: %v", urlBase(rawURL), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("下载 %s 失败: %s", urlBase(rawURL), resp.Status)
	}
	var body io.Reader = resp.Body
	if progress != nil {
		total := max(resp.ContentLength, 0)
		progress(0, total)
		body = &progressReader{r: body, tick: func(n int64) { progress(n, total) }}
	}
	data, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("下载 %s 失败: %v", urlBase(rawURL), err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s 超过 %d MB，已中止", urlBase(rawURL), limit>>20)
	}
	return data, nil
}

// urlBase 返回 URL 路径的最后一段，用于错误提示。
func urlBase(rawURL string) string {
	if u, err := url.Parse(rawURL); err == nil {
		return filepath.Base(u.Path)
	}
	return rawURL
}

// checksumFor 从 checksums.txt（sha256sum 输出格式）中找出指定文件的 SHA-256。
func checksumFor(sums []byte, name string) (string, bool) {
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == name {
			return strings.ToLower(fields[0]), true
		}
	}
	return "", false
}

// extractBinary 从升级包中取出 gately 可执行文件：支持发布用的 tar.gz，也接受直接上传的二进制。
func extractBinary(data []byte) ([]byte, error) {
	if !bytes.HasPrefix(data, []byte{0x1f, 0x8b}) {
		// 非 gzip 视为二进制本身，能否在本机运行由后续试运行确认
		return data, nil
	}
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("升级包不是有效的 tar.gz: %v", err)
	}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("升级包不是有效的 tar.gz: %v", err)
		}
		if h.Typeflag != tar.TypeReg || filepath.Base(h.Name) != "gately" {
			continue
		}
		bin, err := io.ReadAll(io.LimitReader(tr, maxUpgradeBinary+1))
		if err != nil {
			return nil, fmt.Errorf("解压升级包失败: %v", err)
		}
		if len(bin) > maxUpgradeBinary {
			return nil, errors.New("升级包中的程序过大，已中止")
		}
		return bin, nil
	}
	return nil, errors.New("升级包中没有 gately 可执行文件")
}

// probeBinary 以 -version 试运行新二进制，确认它能在本机执行（架构正确、文件完整）并返回其版本号。
// 使用 -version 参数：即使是不认识该参数的旧版本也只会报错退出，不会启动第二个服务实例。
func probeBinary(ctx context.Context, path string) (string, error) {
	// 演示模式下不执行任何外部命令
	if err := demo.Check(); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "-version").Output()
	if err != nil {
		return "", fmt.Errorf("新版本无法在本机运行，可能与本机架构不符或文件已损坏: %v", err)
	}
	var v struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(out), &v); err != nil || v.Version == "" {
		return "", errors.New("无法读取新版本的版本号，可能不是 Gately 程序")
	}
	return v.Version, nil
}

// installBinary 把新二进制写入可执行文件所在目录，试运行确认可用后替换原文件。
// 原文件以硬链接（不支持时复制）保留为 <文件名>.old；新文件经同目录 rename 原子替换，
// 运行中的进程不受影响，随后的重启会执行新文件。
func installBinary(ctx context.Context, exe string, bin []byte) (string, error) {
	dir := filepath.Dir(exe)
	mode := os.FileMode(0o755)
	if fi, err := os.Stat(exe); err == nil {
		mode = fi.Mode().Perm() | 0o111
	}
	f, err := os.CreateTemp(dir, ".gately-upgrade-*")
	if err != nil {
		return "", fmt.Errorf("无法在 %s 中写入新版本: %v", dir, err)
	}
	tmp := f.Name()
	// 任一步骤失败都删除临时文件
	installed := false
	defer func() {
		if !installed {
			os.Remove(tmp)
		}
	}()
	_, err = f.Write(bin)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		if errors.Is(err, syscall.ENOSPC) {
			return "", fmt.Errorf("%s 所在磁盘空间不足，升级需要约 %d MB 可用空间", dir, len(bin)>>20+1)
		}
		return "", fmt.Errorf("写入新版本失败: %v", err)
	}
	if err := os.Chmod(tmp, mode); err != nil {
		return "", fmt.Errorf("写入新版本失败: %v", err)
	}
	ver, err := probeBinary(ctx, tmp)
	if err != nil {
		return "", err
	}
	old := exe + ".old"
	if err := os.Remove(old); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("无法删除上次保留的旧版本 %s: %v", old, err)
	}
	if err := os.Link(exe, old); err != nil {
		if err := copyFile(exe, old, mode); err != nil {
			os.Remove(old)
			return "", fmt.Errorf("备份当前版本到 %s 失败: %v", old, err)
		}
	}
	if err := os.Rename(tmp, exe); err != nil {
		return "", fmt.Errorf("替换 %s 失败: %v", exe, err)
	}
	installed = true
	return ver, nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// beginUpgrade 检查能否升级并占用升级锁；online 为在线下载升级。返回 false 时已写出错误响应。
func (a *App) beginUpgrade(w http.ResponseWriter, online bool) (upgradeSupport, bool) {
	sup := a.upgradeSupport()
	if !sup.Supported {
		httpx.Error(w, http.StatusConflict, "%s", upgradeReasonText[sup.Reason])
		return sup, false
	}
	if online && sup.Custom {
		httpx.Error(w, http.StatusConflict, "%s", upgradeReasonText[upgradeReasonCustom])
		return sup, false
	}
	// 安装包部署的程序由包管理器记录，上传升级包原地替换会让记录与实际版本不一致
	if !online && sup.Package != "" {
		httpx.Error(w, http.StatusConflict, "%s", upgradeReasonText[upgradeReasonPackage])
		return sup, false
	}
	if !a.upgrading.CompareAndSwap(false, true) {
		httpx.Error(w, http.StatusConflict, "正在升级中，请稍候")
		return sup, false
	}
	return sup, true
}

// finishUpgrade 记录日志、返回结果并安排重启。
func (a *App) finishUpgrade(w http.ResponseWriter, exe, to string) {
	a.sysLogs.Add(logbuf.LevelWarn, "system", fmt.Sprintf("已升级 %s → %s，旧版本保留为 %s，正在重启", version.Version, to, exe+".old"))
	httpx.OK(w, map[string]any{"from": version.Version, "to": to, "executable": exe, "previous": exe + ".old"})
	a.scheduleRestart()
}

// 在线升级任务的阶段
const (
	upgradeStateChecking    = "checking"    // 查询最新版本
	upgradeStateDownloading = "downloading" // 下载升级包
	upgradeStateVerifying   = "verifying"   // 校验 SHA-256 并解压
	upgradeStateInstalling  = "installing"  // 试运行并替换可执行文件
	upgradeStateRestarting  = "restarting"  // 已替换，正在重启
	upgradeStateFailed      = "failed"      // 失败，Error 为原因
	upgradeStateCanceled    = "canceled"    // 已被用户取消
)

// upgradeStatus 是在线升级任务的进度，前端轮询 GET /api/system/upgrade/status 获取。
type upgradeStatus struct {
	// State 为空表示没有执行过在线升级
	State string `json:"state"`
	From  string `json:"from"`
	To    string `json:"to,omitempty"`
	// Downloaded / Total 为升级包已下载与总字节数，Total 为 0 表示未知
	Downloaded int64     `json:"downloaded"`
	Total      int64     `json:"total"`
	Error      string    `json:"error,omitempty"`
	StartedAt  time.Time `json:"startedAt"`
	// Unsigned 为目标版本没有发布签名（签名上线之前的版本）：只核对 SHA-256，界面据此显示警告
	Unsigned bool `json:"unsigned,omitempty"`
}

// setUpgradeStatus 在锁内修改升级进度。
func (a *App) setUpgradeStatus(fn func(st *upgradeStatus)) {
	a.upgradeMu.Lock()
	defer a.upgradeMu.Unlock()
	fn(&a.upgradeSt)
}

// handleUpgrade 在后台开始在线升级到 GitHub 上的最新版本，立即返回；进度见 handleUpgradeStatus。
func (a *App) handleUpgrade(w http.ResponseWriter, r *http.Request) {
	sup, ok := a.beginUpgrade(w, true)
	if !ok {
		return
	}
	a.setUpgradeStatus(func(st *upgradeStatus) {
		*st = upgradeStatus{State: upgradeStateChecking, From: version.Version, StartedAt: time.Now()}
	})
	// 先取状态再启动后台升级：后台协程可能立即进入下载阶段，响应应固定为刚开始时的 checking
	st := a.upgradeSnapshot()
	go a.runUpgrade(sup.Executable, sup.Package)
	httpx.WriteJSON(w, http.StatusAccepted, st)
}

func (a *App) upgradeSnapshot() upgradeStatus {
	a.upgradeMu.Lock()
	defer a.upgradeMu.Unlock()
	return a.upgradeSt
}

// handleUpgradeStatus 返回在线升级进度；失败原因按请求语言翻译。
func (a *App) handleUpgradeStatus(w http.ResponseWriter, r *http.Request) {
	st := a.upgradeSnapshot()
	if st.Error != "" {
		st.Error = i18n.Tr(i18n.RequestLang(r), st.Error)
	}
	httpx.OK(w, st)
}

// handleUpgradeCancel 取消进行中的在线升级。只能在替换可执行文件之前取消：
// 安装阶段（试运行与替换）很短且需要完整执行，此时返回 409。
func (a *App) handleUpgradeCancel(w http.ResponseWriter, r *http.Request) {
	a.upgradeMu.Lock()
	state, cancel := a.upgradeSt.State, a.upgradeCancel
	switch state {
	case upgradeStateChecking, upgradeStateDownloading, upgradeStateVerifying:
		if cancel != nil {
			cancel()
		}
	}
	a.upgradeMu.Unlock()
	switch state {
	case upgradeStateChecking, upgradeStateDownloading, upgradeStateVerifying:
		httpx.OK(w, map[string]bool{"ok": true})
	case upgradeStateInstalling, upgradeStateRestarting:
		httpx.Error(w, http.StatusConflict, "正在安装新版本，无法取消")
	default:
		httpx.Error(w, http.StatusConflict, "当前没有进行中的在线升级")
	}
}

// runUpgrade 执行在线升级；失败时记录原因并释放升级锁，成功后安排重启（升级锁保持到进程重启）。
func (a *App) runUpgrade(exe, pkgMgr string) {
	ctx, cancel := context.WithTimeout(context.Background(), upgradeTimeout)
	defer cancel()
	a.setUpgradeStatus(func(*upgradeStatus) { a.upgradeCancel = cancel })
	to, err := a.downloadAndInstall(ctx, exe, pkgMgr)
	if err != nil {
		canceled := errors.Is(ctx.Err(), context.Canceled)
		a.setUpgradeStatus(func(st *upgradeStatus) {
			a.upgradeCancel = nil
			if canceled {
				st.State, st.Error = upgradeStateCanceled, ""
			} else {
				st.State, st.Error = upgradeStateFailed, err.Error()
			}
			// 与失败状态在同一临界区内释放升级锁：前端看到“失败”后立即重试时不会再收到 409
			a.upgrading.Store(false)
		})
		if canceled {
			a.sysLogs.Add(logbuf.LevelInfo, "system", "已取消在线升级")
		} else {
			a.sysLogs.Add(logbuf.LevelWarn, "system", fmt.Sprintf("在线升级失败: %v", err))
		}
		return
	}
	a.setUpgradeStatus(func(*upgradeStatus) { a.upgradeCancel = nil })
	a.setUpgradeStatus(func(st *upgradeStatus) {
		st.State, st.To = upgradeStateRestarting, to
	})
	if pkgMgr != "" {
		// 安装包升级后服务通常已由安装脚本重启；仍在运行到这里说明脚本没有重启本进程，补一次重启以执行新程序
		a.sysLogs.Add(logbuf.LevelWarn, "system", fmt.Sprintf("已通过 %s 升级 %s → %s，正在重启", pkgMgr, version.Version, to))
	} else {
		a.sysLogs.Add(logbuf.LevelWarn, "system", fmt.Sprintf("已升级 %s → %s，旧版本保留为 %s，正在重启", version.Version, to, exe+".old"))
	}
	a.scheduleRestart()
}

// downloadAndInstall 下载最新版本、校验并安装，返回新版本号。
// pkgMgr 非空时下载对应架构的 OpenWrt 安装包并交给包管理器安装，否则替换可执行文件。
func (a *App) downloadAndInstall(ctx context.Context, exe, pkgMgr string) (string, error) {
	client := a.updateClient()
	rel, err := fetchLatestRelease(ctx, client)
	if err != nil {
		return "", err
	}
	if !versionNewer(rel.TagName, version.Version) {
		return "", fmt.Errorf("当前版本 %s 已是最新，无需升级", version.Version)
	}
	name := fmt.Sprintf("gately_%s_%s_%s.tar.gz", rel.TagName, upgradeGOOS, upgradeGOARCH)
	switch pkgMgr {
	case "":
	case upgradeReasonDpkg:
		// deb 安装包与 Linux 压缩包同名：gately_<标签>_linux_<Go 架构>.deb
		name = fmt.Sprintf("gately_%s_%s_%s.deb", rel.TagName, upgradeGOOS, upgradeGOARCH)
	default:
		// OpenWrt 安装包名为 gately_<标签>_openwrt_<Go 架构>.ipk / .apk，opkg 用 ipk，apk 用 apk
		name = fmt.Sprintf("gately_%s_openwrt_%s.%s", rel.TagName, upgradeGOARCH, packageExt(pkgMgr))
	}
	pkg, sums := rel.asset(name), rel.asset("checksums.txt")
	if pkg == nil || sums == nil {
		return "", fmt.Errorf("版本 %s 中缺少 %s 或 checksums.txt", rel.TagName, name)
	}
	sumData, err := downloadBytes(ctx, client, sums.URL, 1<<20, nil)
	if err != nil {
		return "", err
	}
	if err := a.verifyReleaseSignature(ctx, client, rel, sumData); err != nil {
		return "", err
	}
	want, ok := checksumFor(sumData, name)
	if !ok {
		return "", fmt.Errorf("checksums.txt 中没有 %s 的校验值", name)
	}
	a.setUpgradeStatus(func(st *upgradeStatus) {
		st.State, st.To, st.Total = upgradeStateDownloading, rel.TagName, pkg.Size
	})
	data, err := downloadBytes(ctx, client, pkg.URL, maxUpgradeArchive, func(done, total int64) {
		a.setUpgradeStatus(func(st *upgradeStatus) {
			st.Downloaded = done
			// 服务器未返回长度时沿用发布信息中的文件大小
			if total > 0 {
				st.Total = total
			}
		})
	})
	if err != nil {
		return "", err
	}
	a.setUpgradeStatus(func(st *upgradeStatus) { st.State = upgradeStateVerifying })
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != want {
		return "", fmt.Errorf("%s 的 SHA-256 校验失败，下载内容可能被篡改或不完整", name)
	}
	var bin []byte
	if pkgMgr == "" {
		if bin, err = extractBinary(data); err != nil {
			return "", err
		}
	}
	// 进入安装阶段后不再响应取消，这里先确认此前没有被取消
	if err := ctx.Err(); err != nil {
		return "", err
	}
	a.setUpgradeStatus(func(st *upgradeStatus) { st.State = upgradeStateInstalling })
	if pkgMgr != "" {
		if err := installPackage(pkgMgr, data); err != nil {
			return "", err
		}
		return rel.TagName, nil
	}
	return installBinary(ctx, exe, bin)
}

// packageExt 返回包管理器使用的安装包扩展名。
func packageExt(mgr string) string {
	switch mgr {
	case upgradeReasonApk:
		return "apk"
	case upgradeReasonDpkg:
		return "deb"
	}
	return "ipk"
}

// installPackage 把安装包写入临时目录并交给包管理器安装。
// 安装脚本会停止并重启 Gately 服务，当前进程随之退出，所以包管理器放进独立会话运行并把输出写到文件，
// 不依赖本进程；包管理器安装失败（此时旧服务仍在运行）时返回其输出的末尾，便于排查。
func installPackage(mgr string, data []byte) error {
	if err := demo.Check(); err != nil {
		return err
	}
	f, err := os.CreateTemp("", "gately-upgrade-*."+packageExt(mgr))
	if err != nil {
		return fmt.Errorf("无法写入安装包: %v", err)
	}
	path := f.Name()
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path)
		if errors.Is(err, syscall.ENOSPC) {
			return fmt.Errorf("临时目录空间不足，升级需要约 %d MB 可用空间", len(data)>>20+1)
		}
		return fmt.Errorf("写入安装包失败: %v", err)
	}
	out, err := runPackageInstaller(mgr, path)
	if err != nil {
		return fmt.Errorf("%s 安装新版本失败: %v: %s", mgr, err, out)
	}
	return nil
}

// runPackageInstallerCmd 运行 opkg / apk / dpkg 安装本地安装包。命令放进新会话，由 sh 在安装结束后删除安装包；
// 输出写入临时日志文件而不是管道，进程被安装脚本停止后也不会因管道断开而中断安装。
func runPackageInstallerCmd(mgr, path string) (string, error) {
	logFile, err := os.CreateTemp("", "gately-upgrade-*.log")
	if err != nil {
		os.Remove(path)
		return "", err
	}
	defer os.Remove(logFile.Name())
	args := []string{"install", path}
	switch mgr {
	case upgradeReasonApk:
		args = []string{"add", "--allow-untrusted", path}
	case upgradeReasonDpkg:
		// 只装这一个包，不需要依赖解析；配置文件冲突时保留本机的版本，避免交互提问卡住
		args = []string{"--force-confold", "-i", path}
	}
	// 位置参数：$1 为安装包路径，$2 为日志路径，其后是包管理器命令与参数；装完（无论成败）删除安装包，成功时再删除日志
	// （成功时安装脚本会停掉本进程，只有这个独立的 sh 还能清理；失败时日志留给本进程读出后删除）
	cmd := exec.Command("sh", append([]string{"-c", `p=$1; l=$2; shift 2; "$@"; rc=$?; rm -f "$p"; [ $rc -eq 0 ] && rm -f "$l"; exit $rc`, "sh", path, logFile.Name(), mgr}, args...)...)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	// GATELY_SELF_UPGRADE 告诉 deb 的安装脚本由 Gately 自己重启（见 deploy/debian/postinst）；DEBIAN_FRONTEND 避免 dpkg 交互提问
	cmd.Env = append(os.Environ(), "GATELY_SELF_UPGRADE=1", "DEBIAN_FRONTEND=noninteractive")
	detachSession(cmd)
	runErr := cmd.Run()
	logFile.Close()
	tail, _ := os.ReadFile(logFile.Name())
	if len(tail) > 600 {
		tail = tail[len(tail)-600:]
	}
	return strings.TrimSpace(string(tail)), runErr
}

// firstSignedRelease 是第一个带发布签名的版本。不低于它的版本缺少签名文件时拒绝升级：
// 否则攻击者控制发布页后只要删掉 .minisig 并换掉 checksums.txt 就能绕过签名校验。
const firstSignedRelease = "v0.6.8"

// verifyReleaseSignature 验证 checksums.txt 的发布签名：有签名文件时必须由受信公钥签名，否则拒绝升级；
// 没有签名文件时，签名上线之前发布的版本允许继续（进度与系统日志给出警告），之后的版本一律拒绝。
func (a *App) verifyReleaseSignature(ctx context.Context, client *http.Client, rel *releaseInfo, sumData []byte) error {
	asset := rel.asset(releasesig.SignatureFile)
	if asset == nil {
		if releaseRequiresSignature(rel.TagName) {
			return fmt.Errorf("版本 %s 缺少发布签名（%s），已拒绝升级；如确需安装请从发布页下载后用上传升级包方式升级", rel.TagName, releasesig.SignatureFile)
		}
		a.setUpgradeStatus(func(st *upgradeStatus) { st.Unsigned = true })
		a.sysLogs.Add(logbuf.LevelWarn, "system", fmt.Sprintf("版本 %s 没有发布签名（%s），只核对 SHA-256 后继续升级", rel.TagName, releasesig.SignatureFile))
		return nil
	}
	sig, err := downloadBytes(ctx, client, asset.URL, 64<<10, nil)
	if err != nil {
		return err
	}
	id, err := releasesig.Verify(upgradeTrustedKeys, sumData, sig)
	if err != nil {
		return fmt.Errorf("checksums.txt 的签名验证失败，已拒绝升级: %v", err)
	}
	a.sysLogs.Add(logbuf.LevelInfo, "system", fmt.Sprintf("已验证版本 %s 的发布签名（密钥 %s）", rel.TagName, id))
	return nil
}

// releaseRequiresSignature 判断版本号是否不低于第一个签名版本；版本号无法解析时按需要签名处理。
func releaseRequiresSignature(tag string) bool {
	v, ok := parseLooseVersion(tag)
	if !ok {
		return true
	}
	first, _ := parseLooseVersion(firstSignedRelease)
	return compareVersion(v, first) >= 0
}

// handleUpgradeUpload 用上传的升级包（发布页的 tar.gz 或解压后的 gately 二进制）升级。
// 不限制版本高低，可用于离线环境或回退到旧版本；能否在本机运行由试运行确认。
func (a *App) handleUpgradeUpload(w http.ResponseWriter, r *http.Request) {
	sup, ok := a.beginUpgrade(w, false)
	if !ok {
		return
	}
	defer a.upgrading.Store(false)
	r.Body = http.MaxBytesReader(w, r.Body, maxUpgradeArchive+(1<<20))
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		httpx.Error(w, http.StatusBadRequest, "读取上传文件失败: %v", err)
		return
	}
	fhs := r.MultipartForm.File["file"]
	if len(fhs) != 1 {
		httpx.Error(w, http.StatusBadRequest, "请上传一个升级包")
		return
	}
	f, err := fhs[0].Open()
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "读取上传文件失败: %v", err)
		return
	}
	data, err := io.ReadAll(io.LimitReader(f, maxUpgradeArchive+1))
	f.Close()
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "读取上传文件失败: %v", err)
		return
	}
	if len(data) > maxUpgradeArchive {
		httpx.Error(w, http.StatusBadRequest, "升级包超过 %d MB", maxUpgradeArchive>>20)
		return
	}
	bin, err := extractBinary(data)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	to, err := installBinary(r.Context(), sup.Executable, bin)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	a.finishUpgrade(w, sup.Executable, to)
}

// versionNewer 判断版本 a 是否比 b 新。版本格式为 v主.次.修订[.补丁][-预发布]，无法解析（如 dev）时返回 false。
func versionNewer(a, b string) bool {
	va, okA := parseVersion(a)
	vb, okB := parseVersion(b)
	if !okA || !okB {
		return false
	}
	for i := range va.nums {
		if va.nums[i] != vb.nums[i] {
			return va.nums[i] > vb.nums[i]
		}
	}
	// 数字部分相同时，正式版比预发布版新；两者都是预发布版时按字符串比较
	switch {
	case va.pre == vb.pre:
		return false
	case va.pre == "":
		return true
	case vb.pre == "":
		return false
	}
	return va.pre > vb.pre
}

// versionComparable 判断两个版本号能否比较新旧，用于在检查更新时提示开发版等无法比较的情况。
func versionComparable(a, b string) bool {
	_, okA := parseVersion(a)
	_, okB := parseVersion(b)
	return okA && okB
}

// maxVersionParts 是版本号数字部分的最大段数；不足的段按 0 补齐，因此 v0.5.4 与 v0.5.4.0 相同、v0.5.4.1 比 v0.5.4 新。
const maxVersionParts = 4

type parsedVersion struct {
	nums [maxVersionParts]int
	pre  string
}

func parseVersion(s string) (parsedVersion, bool) {
	var v parsedVersion
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	if i := strings.IndexByte(s, '+'); i >= 0 {
		s = s[:i]
	}
	if i := strings.IndexByte(s, '-'); i >= 0 {
		s, v.pre = s[:i], s[i+1:]
	}
	parts := strings.Split(s, ".")
	// 至少要有 主.次.修订 三段，最多四段
	if len(parts) < 3 || len(parts) > maxVersionParts {
		return v, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return v, false
		}
		v.nums[i] = n
	}
	return v, true
}
