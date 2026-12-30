package docker

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/tarball"

	"github.com/wangwanjie/gately/internal/proxyx"
)

// proxyPullRepo 是代理拉取导入守护进程时使用的临时仓库名，导入后立即改回原名并删除。
const proxyPullRepo = "gately.invalid/proxy-pull"

// newProxyPullTag 为每次拉取生成独立的临时标签：多个拉取任务（手动拉取、升级）可能同时进行，
// 共用一个标签时后导入的镜像会覆盖先导入的，先完成的任务就会把别人的镜像改成自己的名字。
func newProxyPullTag() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return proxyPullRepo + ":" + hex.EncodeToString(b[:])
}

// proxySetting 返回模块配置的网络代理（未规整的原始值）。
func (m *Module) proxySetting() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.settings.Proxy
}

// proxyActive 返回当前配置是否会真正经过代理服务器（direct、空值与未设置的更新代理都不算）。
func proxyActive(setting string) bool {
	u, _ := proxyx.Resolve(setting)
	return u != nil
}

// registryCreds 返回镜像引用所属仓库在设置中保存的账号密码。
func (m *Module) registryCreds(ref string) (user, pass string, ok bool) {
	host := registryHost(ref)
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.settings.Registries {
		if normalizeRegistry(r.Server) == host && (r.Username != "" || r.Password != "") {
			return r.Username, r.Password, true
		}
	}
	return "", "", false
}

// daemonPlatform 按守护进程的系统与架构返回要拉取的镜像平台。
func daemonPlatform(ctx context.Context, c *Client) (v1.Platform, error) {
	var info struct {
		OSType       string `json:"OSType"`
		Architecture string `json:"Architecture"`
	}
	if err := c.do(ctx, "GET", "/info", nil, &info); err != nil {
		return v1.Platform{}, err
	}
	p := v1.Platform{OS: info.OSType}
	switch strings.ToLower(info.Architecture) {
	case "x86_64", "amd64":
		p.Architecture = "amd64"
	case "aarch64", "arm64":
		p.Architecture = "arm64"
	case "armv7l", "armv7":
		p.Architecture, p.Variant = "arm", "v7"
	case "armv6l", "armv6":
		p.Architecture, p.Variant = "arm", "v6"
	case "i386", "i686", "x86":
		p.Architecture = "386"
	default:
		p.Architecture = strings.ToLower(info.Architecture)
	}
	if p.OS == "" {
		p.OS = "linux"
	}
	return p, nil
}

// countWriter 统计写入字节数并定时汇报进度。
type countWriter struct {
	w        io.Writer
	n        atomic.Int64
	progress func(string)
	last     time.Time
	// bytes 非空时与 progress 同步上报字节数，total 为镜像各层压缩后的总大小
	bytes func(done, total int64)
	total int64
}

func (cw *countWriter) Write(p []byte) (int, error) {
	n, err := cw.w.Write(p)
	total := cw.n.Add(int64(n))
	if now := time.Now(); now.Sub(cw.last) >= time.Second {
		cw.last = now
		cw.progress(fmt.Sprintf("经代理下载并导入：已传输 %s", humanBytes(total)))
		if cw.bytes != nil {
			// 写出的 tar 带有文件头，略大于各层之和
			cw.bytes(min(total, cw.total), cw.total)
		}
	}
	return n, err
}

// layersSize 返回镜像各层压缩后的总字节数，读取清单失败时为 0。
func layersSize(img v1.Image) int64 {
	mf, err := img.Manifest()
	if err != nil {
		return 0
	}
	var n int64
	for _, l := range mf.Layers {
		n += l.Size
	}
	return n
}

// pullViaProxy 由 Gately 经配置的代理从镜像仓库下载镜像，再通过 /images/load 导入 Docker 守护进程。
// 这样守护进程自身无需配置代理。导入后镜像以原引用命名。仅支持带标签的引用（含省略标签的 latest）。
func (m *Module) pullViaProxy(ctx context.Context, c *Client, ref string, rep pullReporter) error {
	progress := rep.addLine
	setting := m.proxySetting()
	if strings.Contains(ref, "@") {
		return errors.New("经代理拉取暂不支持摘要引用")
	}
	parsed, err := name.ParseReference(ref)
	if err != nil {
		return fmt.Errorf("镜像引用无效: %w", err)
	}
	tag, ok := parsed.(name.Tag)
	if !ok {
		return errors.New("经代理拉取只支持带标签的引用")
	}
	plat, err := daemonPlatform(ctx, c)
	if err != nil {
		return fmt.Errorf("读取守护进程平台失败: %w", err)
	}
	opts := append(m.registryOptions(ctx, ref, setting), remote.WithPlatform(plat))
	progress(fmt.Sprintf("经代理 %s 获取镜像清单 %s", proxyx.Describe(setting), ref))
	img, err := remote.Image(tag, opts...)
	if err != nil {
		return fmt.Errorf("经代理获取镜像失败: %w", err)
	}
	// 本地已有同一镜像（镜像 ID 即配置摘要）时无需重复下载与导入
	if want, e := img.ConfigName(); e == nil {
		if have, e := c.ImageID(ctx, ref); e == nil && have == want.String() {
			progress(fmt.Sprintf("本地镜像已是最新：%s", ref))
			return nil
		}
	}
	tmpRef := newProxyPullTag()
	tmp, _ := name.NewTag(tmpRef)

	pr, pw := io.Pipe()
	cw := &countWriter{w: pw, progress: progress, last: time.Now(), bytes: rep.bytes, total: layersSize(img)}
	go func() {
		// 写出失败（含上下文取消）时关闭管道，让导入端立即报错
		pw.CloseWithError(tarball.Write(tmp, img, cw))
	}()
	var loadErr string
	err = c.resImageLoad(ctx, pr, func(msg jsonMessage) {
		if msg.Error != "" {
			loadErr = msg.Error
		}
	})
	// 导入端提前结束时让写出协程退出
	pr.CloseWithError(errors.New("导入结束"))
	if err != nil {
		return fmt.Errorf("导入镜像失败: %w", err)
	}
	if loadErr != "" {
		return fmt.Errorf("导入镜像失败: %s", loadErr)
	}
	repo, tg := originalName(ref)
	if tg == "" {
		tg = "latest"
	}
	tagErr := c.resImageTag(ctx, tmpRef, repo, tg)
	// 无论改名是否成功都删除临时标签，避免留下孤立镜像名
	if _, e := c.resImageRemove(ctx, tmpRef, false); e != nil {
		m.logWarn("删除临时标签 %s 失败: %v", tmpRef, e)
	}
	if tagErr != nil {
		return fmt.Errorf("经代理拉取成功，但 tag 回 %s 失败: %w", ref, tagErr)
	}
	progress(fmt.Sprintf("经代理拉取完成，共传输 %s", humanBytes(cw.n.Load())))
	return nil
}
