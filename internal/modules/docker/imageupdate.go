package docker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/remote/transport"

	"github.com/wangwanjie/gately/internal/proxyx"
)

// 检查镜像更新只读取仓库中的清单（几 KB），不下载镜像层，也不改动本地镜像；下载只在升级时进行。
var (
	// checkSourceTimeout 是向一个来源（代理、守护进程、某个镜像加速）查询一次的时限
	checkSourceTimeout = 12 * time.Second
	// checkImageTimeout 是查询一个镜像的总时限，某个仓库不通时不拖住整批检查
	checkImageTimeout = 40 * time.Second
)

// checkConcurrency 是批量检查时同时检查的容器数量。
const checkConcurrency = 6

// localImage 是本地镜像中与更新检查有关的信息。
type localImage struct {
	ID           string   `json:"Id"`
	RepoDigests  []string `json:"RepoDigests"`
	Created      string   `json:"Created"`
	Os           string   `json:"Os"`
	Architecture string   `json:"Architecture"`
	Variant      string   `json:"Variant"`
	RootFS       struct {
		Layers []string `json:"Layers"`
	} `json:"RootFS"`
}

// hasDigest 判断本地镜像是否就是仓库中摘要为 digest 的镜像。
// 使用 containerd 镜像存储时镜像 ID 本身就是清单摘要。
func (l localImage) hasDigest(digest string) bool {
	if l.ID == digest {
		return true
	}
	return slices.ContainsFunc(l.RepoDigests, func(d string) bool { return strings.HasSuffix(d, "@"+digest) })
}

// selfDigest 判断仓库摘要是否都等于镜像 ID。containerd 镜像存储会给所有镜像（包括本地构建和导入的）
// 写上这样的摘要，不能据此认为镜像来自仓库。
func (l localImage) selfDigest() bool {
	return !slices.ContainsFunc(l.RepoDigests, func(d string) bool { return !strings.HasSuffix(d, "@"+l.ID) })
}

// imageIdentity 是 Docker 记录的镜像来源（API 1.53 起提供）。
type imageIdentity struct {
	Known  bool // Docker 支持查询来源
	Pulled bool // 从仓库拉取
	Built  bool // 在本机构建
}

// imageIdentityAPI 是开始提供镜像来源的 API 版本。
const imageIdentityAPI = "1.53"

// imageIdentity 查询镜像来源；Docker 版本较旧或查询失败时 Known 为 false。
func (c *Client) imageIdentity(ctx context.Context, id string) (out imageIdentity) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.root+"/v"+imageIdentityAPI+"/images/"+url.PathEscape(id)+"/json", nil)
	if err != nil {
		return out
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return out
	}
	defer resp.Body.Close()
	var img struct {
		Identity struct {
			Pull  []json.RawMessage `json:"Pull"`
			Build []json.RawMessage `json:"Build"`
		} `json:"Identity"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&img) != nil {
		return out
	}
	return imageIdentity{Known: true, Pulled: len(img.Identity.Pull) > 0, Built: len(img.Identity.Build) > 0}
}

// localImage 读取本地镜像信息；镜像不存在时 found 为 false。
func (c *Client) localImage(ctx context.Context, ref string) (img localImage, found bool, err error) {
	err = c.do(ctx, http.MethodGet, "/images/"+url.PathEscape(ref)+"/json", nil, &img)
	var ae *APIError
	if errors.As(err, &ae) && ae.Status == http.StatusNotFound {
		return localImage{}, false, nil
	}
	return img, err == nil, err
}

// remoteDigest 让守护进程查询引用在仓库中的当前摘要，不下载镜像。auth 为 X-Registry-Auth 头值，可为空。
func (c *Client) remoteDigest(ctx context.Context, ref, auth string) (string, error) {
	base, err := c.endpoint(ctx)
	if err != nil {
		return "", err
	}
	segs := strings.Split(ref, "/")
	for i := range segs {
		segs[i] = url.PathEscape(segs[i])
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/distribution/"+strings.Join(segs, "/")+"/json", nil)
	if err != nil {
		return "", err
	}
	if auth != "" {
		req.Header.Set("X-Registry-Auth", auth)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	var out struct {
		Message    string `json:"message"`
		Descriptor struct {
			Digest string `json:"digest"`
		} `json:"Descriptor"`
	}
	jerr := json.Unmarshal(b, &out)
	if resp.StatusCode != http.StatusOK {
		msg := out.Message
		if msg == "" {
			msg = string(b)
		}
		// 守护进程的错误可能有多行，合并为一行便于在列表与日志中显示
		return "", &APIError{Status: resp.StatusCode, Message: strings.Join(strings.Fields(msg), " ")}
	}
	if jerr != nil {
		return "", jerr
	}
	if out.Descriptor.Digest == "" {
		return "", errors.New("仓库没有返回镜像摘要")
	}
	return out.Descriptor.Digest, nil
}

// remoteConfig 是仓库中某个平台的镜像配置里用于比对的部分。
type remoteConfig struct {
	id      string // 配置摘要，经典镜像存储下即镜像 ID
	created time.Time
	layers  []string
}

// sameAs 判断本地镜像与仓库中的镜像内容是否相同。经代理导入的镜像没有仓库摘要，
// 使用 containerd 镜像存储时镜像 ID 也不是配置摘要，此时比较镜像层与创建时间。
func (r remoteConfig) sameAs(l localImage) bool {
	if r.id == l.ID {
		return true
	}
	// 仓库摘要与镜像 ID 不同，说明是经典镜像存储，镜像 ID 就是配置摘要：不同即内容不同，
	// 包括只改了环境变量等配置、镜像层与创建时间都没变的镜像
	if len(l.RepoDigests) > 0 && !l.selfDigest() {
		return false
	}
	if len(r.layers) == 0 || !slices.Equal(r.layers, l.RootFS.Layers) {
		return false
	}
	created, err := time.Parse(time.RFC3339Nano, l.Created)
	if err != nil {
		// 镜像没有创建时间
		return r.created.IsZero()
	}
	return created.Equal(r.created)
}

// remoteImage 是一个镜像引用在仓库中的当前版本。
type remoteImage struct {
	digest string
	// source 是查到摘要的引用（可能是镜像加速地址下的引用），proxy 是访问它使用的代理设置
	source string
	proxy  string

	mu      sync.Mutex
	configs map[string]remoteConfigResult // 平台 -> 配置
}

type remoteConfigResult struct {
	cfg remoteConfig
	err error
}

// updateChecker 执行一轮更新检查。同一个镜像引用在一轮中只查询一次，可并发使用。
type updateChecker struct {
	m *Module
	c *Client

	mu      sync.Mutex
	entries map[string]*updateEntry

	mirrorsOnce sync.Once
	mirrors     []string

	platMu sync.Mutex
	plat   *v1.Platform
}

type updateEntry struct {
	once sync.Once
	img  *remoteImage
	err  error
}

func newUpdateChecker(m *Module, c *Client) *updateChecker {
	return &updateChecker{m: m, c: c, entries: map[string]*updateEntry{}}
}

// check 比较容器当前使用的镜像与仓库中同一引用的版本，返回是否有更新及仓库中最新镜像的标识。
func (u *updateChecker) check(ctx context.Context, id string) (bool, string, error) {
	info, err := u.c.Inspect(ctx, id)
	if err != nil {
		return false, "", err
	}
	ref, cur, _, err := containerImage(info)
	if err != nil {
		return false, "", err
	}
	// 引用里固定了摘要：升级只会得到同一个镜像，检查更新没有意义
	if strings.Contains(ref, "@sha256:") {
		return false, "", &skipError{Reason: skipPinned, Ref: ref}
	}
	local, found, err := u.c.localImage(ctx, cur)
	if err != nil {
		return false, "", err
	}
	if !found {
		local = localImage{ID: cur}
	}
	latest, err := u.remote(ctx, ref)
	if err != nil {
		// 仓库里找不到该镜像，且本地镜像不是从仓库拉取的，说明是本地构建的镜像
		var missing *repoMissingError
		if found && errors.As(err, &missing) && u.builtLocally(ctx, local) {
			return false, "", &skipError{Reason: skipLocal, Ref: ref}
		}
		return false, "", fmt.Errorf("查询 %s 的最新版本失败: %w", ref, err)
	}
	if local.hasDigest(latest.digest) {
		return false, latest.digest, nil
	}
	// 摘要不同时再核对本机平台的镜像：多平台镜像可能只更新了其他平台；经代理导入的镜像没有仓库摘要
	cfg, err := u.config(ctx, latest, local)
	if err != nil {
		if u.pulled(ctx, local) {
			return true, latest.digest, nil
		}
		return false, "", fmt.Errorf("读取 %s 的镜像信息失败: %w", ref, err)
	}
	return !cfg.sameAs(local), cfg.id, nil
}

// builtLocally 判断镜像是否在本机构建：没有仓库摘要，或 Docker 记录的来源只有构建。
func (u *updateChecker) builtLocally(ctx context.Context, l localImage) bool {
	if len(l.RepoDigests) == 0 {
		return true
	}
	if !l.selfDigest() {
		return false
	}
	id := u.c.imageIdentity(ctx, l.ID)
	return id.Built && !id.Pulled
}

// pulled 判断镜像的仓库摘要是否可用于比对，即镜像由 Docker 从仓库拉取，而不是导入的。
func (u *updateChecker) pulled(ctx context.Context, l localImage) bool {
	if len(l.RepoDigests) == 0 {
		return false
	}
	if !l.selfDigest() {
		return true
	}
	id := u.c.imageIdentity(ctx, l.ID)
	return id.Pulled || !id.Known
}

// registryError 简化镜像仓库返回的错误，只保留错误码与说明。
func registryError(err error) string {
	var te *transport.Error
	if !errors.As(err, &te) || len(te.Errors) == 0 {
		return err.Error()
	}
	var out []string
	for _, d := range te.Errors {
		out = append(out, fmt.Sprintf("%s: %s", d.Code, d.Message))
	}
	return strings.Join(out, "; ")
}

// remote 返回引用在仓库中的当前版本，同一引用的并发调用共用一次查询。
func (u *updateChecker) remote(ctx context.Context, ref string) (*remoteImage, error) {
	u.mu.Lock()
	e, ok := u.entries[ref]
	if !ok {
		e = &updateEntry{}
		u.entries[ref] = e
	}
	u.mu.Unlock()
	e.once.Do(func() { e.img, e.err = u.query(ctx, ref) })
	return e.img, e.err
}

// query 依次向各来源查询摘要，顺序与拉取一致：代理、守护进程、镜像加速；
// 都失败时由 Gately 直接访问仓库（守护进程的接口可能被套接字代理屏蔽）。
func (u *updateChecker) query(ctx context.Context, ref string) (*remoteImage, error) {
	ctx, cancel := context.WithTimeout(ctx, checkImageTimeout)
	defer cancel()
	var errs []string
	missing := false // 原仓库是否答复没有这个镜像
	_, _, hasCreds := u.m.registryCreds(ref)
	// try 查询一个来源，返回 nil 表示应继续尝试下一个；label 为错误信息中的来源名，守护进程的错误自带来源
	try := func(label, source, proxy string, fn func(context.Context) (string, error)) *remoteImage {
		if ctx.Err() != nil {
			return nil
		}
		sctx, cancel := context.WithTimeout(ctx, checkSourceTimeout)
		defer cancel()
		digest, err := fn(sctx)
		if err == nil {
			return &remoteImage{digest: digest, source: source, proxy: proxy, configs: map[string]remoteConfigResult{}}
		}
		msg := registryError(err)
		if errors.Is(sctx.Err(), context.DeadlineExceeded) {
			msg = "连接镜像仓库超时"
		}
		if source == ref && isRepoMissing(msg, hasCreds) {
			missing = true
		}
		if label != "" {
			msg = label + ": " + msg
		}
		errs = append(errs, msg)
		return nil
	}
	daemon := func(source string) func(context.Context) (string, error) {
		return func(sctx context.Context) (string, error) {
			return u.c.remoteDigest(sctx, source, u.m.registryAuth(source))
		}
	}
	direct := func(proxy string) func(context.Context) (string, error) {
		return func(sctx context.Context) (string, error) { return u.registryDigest(sctx, ref, proxy) }
	}

	// fallback 是不经过所设代理时 Gately 访问仓库的方式：设为 direct 时强制直连，否则沿用环境变量中的代理
	fallback := u.m.proxySetting()
	if proxyActive(fallback) {
		setting := fallback
		if img := try(proxyx.Describe(setting), ref, setting, direct(setting)); img != nil {
			return img, nil
		}
		fallback = ""
	}
	if img := try("", ref, fallback, daemon(ref)); img != nil {
		return img, nil
	}
	for _, mirror := range u.mirrorsFor(ctx, ref) {
		mref, ok := mirrorImageRef(mirror, ref)
		if !ok {
			continue
		}
		if img := try(mirror, mref, fallback, daemon(mref)); img != nil {
			return img, nil
		}
	}
	if img := try("Gately", ref, fallback, direct(fallback)); img != nil {
		return img, nil
	}
	if len(errs) == 0 {
		return nil, ctx.Err()
	}
	msg := strings.Join(errs, "；")
	if missing {
		return nil, &repoMissingError{msg}
	}
	return nil, errors.New(msg)
}

// mirrorsFor 返回可用于该引用的镜像加速地址：模块设置里的，以及守护进程自己配置的（只用于 Docker Hub 的镜像，
// 旧版 Docker 查询摘要时不经过它们）。
func (u *updateChecker) mirrorsFor(ctx context.Context, ref string) []string {
	u.m.mu.Lock()
	out := append([]string(nil), u.m.settings.Mirrors...)
	u.m.mu.Unlock()
	if registryHost(ref) != "docker.io" {
		return out
	}
	u.mirrorsOnce.Do(func() {
		var info struct {
			RegistryConfig struct {
				Mirrors []string `json:"Mirrors"`
			} `json:"RegistryConfig"`
		}
		if u.c.do(ctx, http.MethodGet, "/info", nil, &info) == nil {
			u.mirrors = info.RegistryConfig.Mirrors
		}
	})
	return append(out, u.mirrors...)
}

// registryOptions 返回由 Gately 访问镜像仓库的选项。
func (m *Module) registryOptions(ctx context.Context, ref, proxy string) []remote.Option {
	tr := m.registryTransport
	if tr == nil {
		tr = proxyx.Client(proxy, 0, false).Transport
	}
	opts := []remote.Option{remote.WithContext(ctx), remote.WithTransport(tr)}
	if user, pass, ok := m.registryCreds(ref); ok {
		opts = append(opts, remote.WithAuth(authn.FromConfig(authn.AuthConfig{Username: user, Password: pass})))
	}
	return opts
}

// registryDigest 由 Gately 查询引用在仓库中的当前摘要。先用 HEAD：Docker Hub 不把它计入拉取次数。
func (u *updateChecker) registryDigest(ctx context.Context, ref, proxy string) (string, error) {
	parsed, err := name.ParseReference(ref)
	if err != nil {
		return "", fmt.Errorf("镜像引用无效: %w", err)
	}
	opts := u.m.registryOptions(ctx, ref, proxy)
	desc, err := remote.Head(parsed, opts...)
	if err == nil {
		return desc.Digest.String(), nil
	}
	// 仅在仓库有应答时改用 GET：有的仓库不支持 HEAD，且 HEAD 的错误不带原因
	var te *transport.Error
	if ctx.Err() != nil || errors.As(err, &te) && te.StatusCode == http.StatusTooManyRequests {
		return "", err
	}
	got, err := remote.Get(parsed, opts...)
	if err != nil {
		return "", err
	}
	return got.Digest.String(), nil
}

// config 读取仓库中与本地镜像同平台的镜像配置（清单与配置共几 KB），同一平台只读取一次。
func (u *updateChecker) config(ctx context.Context, img *remoteImage, local localImage) (remoteConfig, error) {
	ctx, cancel := context.WithTimeout(ctx, checkSourceTimeout)
	defer cancel()
	plat, err := u.platform(ctx, local)
	if err != nil {
		return remoteConfig{}, fmt.Errorf("读取守护进程平台失败: %w", err)
	}
	key := plat.String()
	img.mu.Lock()
	defer img.mu.Unlock()
	if r, ok := img.configs[key]; ok {
		return r.cfg, r.err
	}
	cfg, err := u.fetchConfig(ctx, img, plat)
	img.configs[key] = remoteConfigResult{cfg, err}
	return cfg, err
}

func (u *updateChecker) fetchConfig(ctx context.Context, img *remoteImage, plat v1.Platform) (remoteConfig, error) {
	parsed, err := name.ParseReference(img.source)
	if err != nil {
		return remoteConfig{}, fmt.Errorf("镜像引用无效: %w", err)
	}
	opts := append(u.m.registryOptions(ctx, img.source, img.proxy), remote.WithPlatform(plat))
	// 按刚查到的摘要读取，避免两次请求之间标签又被更新
	ri, err := remote.Image(parsed.Context().Digest(img.digest), opts...)
	if err != nil {
		return remoteConfig{}, err
	}
	id, err := ri.ConfigName()
	if err != nil {
		return remoteConfig{}, err
	}
	cf, err := ri.ConfigFile()
	if err != nil {
		return remoteConfig{}, err
	}
	out := remoteConfig{id: id.String(), created: cf.Created.Time}
	for _, l := range cf.RootFS.DiffIDs {
		out.layers = append(out.layers, l.String())
	}
	return out, nil
}

// platform 返回要比对的平台：以本地镜像自身的平台为准，信息不全时按守护进程的平台。
func (u *updateChecker) platform(ctx context.Context, local localImage) (v1.Platform, error) {
	if local.Os != "" && local.Architecture != "" && (local.Architecture != "arm" || local.Variant != "") {
		p := v1.Platform{OS: local.Os, Architecture: local.Architecture}
		// 只有 32 位 ARM 需要区分变体；arm64 的 v8 在清单里常被省略，带上会匹配不到
		if p.Architecture == "arm" {
			p.Variant = local.Variant
		}
		return p, nil
	}
	u.platMu.Lock()
	defer u.platMu.Unlock()
	if u.plat == nil {
		p, err := daemonPlatform(ctx, u.c)
		if err != nil {
			return v1.Platform{}, err
		}
		u.plat = &p
	}
	return *u.plat, nil
}
