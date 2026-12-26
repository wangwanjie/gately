package docker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/registry"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/random"
	"github.com/google/go-containerregistry/pkg/v1/remote"
)

// checkEnv 是更新检查的测试环境：内存镜像仓库加只支持查询的守护进程，记录两者收到的请求。
type checkEnv struct {
	mu     sync.Mutex
	images map[string]localImage // 镜像 ID -> 本地镜像
	ctrs   [][2]string           // 容器 ID 与镜像引用
	ctrImg map[string]string     // 容器 ID -> 镜像 ID
	calls  []string
	// distribution 非空时处理 /distribution 请求，ref 为镜像引用
	distribution func(w http.ResponseWriter, r *http.Request, ref string)

	// identity 为镜像 ID -> 来源（JSON），按 API 1.53 查询镜像时返回；为 nil 表示 Docker 版本较旧
	identity map[string]string

	regHost  string
	regCalls []string
	m        *Module
	c        *Client
}

func newCheckEnv(t *testing.T) *checkEnv {
	t.Helper()
	e := &checkEnv{images: map[string]localImage{}, ctrImg: map[string]string{}}
	rh := registry.New(registry.Logger(log.New(io.Discard, "", 0)))
	reg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		e.mu.Lock()
		e.regCalls = append(e.regCalls, r.Method+" "+r.URL.Path)
		e.mu.Unlock()
		rh.ServeHTTP(w, r)
	}))
	t.Cleanup(reg.Close)
	e.regHost = strings.TrimPrefix(reg.URL, "http://")

	sock := filepath.Join(t.TempDir(), "d.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Skip("当前环境不支持 unix socket:", err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(e.serve)}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
	e.m = newModule(t, "unix://"+sock)
	e.m.registryTransport = nil
	if e.c, err = e.m.client(); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e *checkEnv) serve(w http.ResponseWriter, r *http.Request) {
	if ref, ok := strings.CutPrefix(r.URL.Path, "/v"+imageIdentityAPI+"/images/"); ok {
		if e.identity == nil {
			http.Error(w, `{"message":"client version 1.53 is too new"}`, http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, `{"Identity":%s}`, e.identity[strings.TrimSuffix(ref, "/json")])
		return
	}
	p := strings.TrimPrefix(r.URL.Path, "/v"+apiVersion)
	e.mu.Lock()
	e.calls = append(e.calls, r.Method+" "+p)
	dist := e.distribution
	e.mu.Unlock()
	if ref, ok := strings.CutPrefix(p, "/distribution/"); ok && dist != nil {
		dist(w, r, strings.TrimSuffix(ref, "/json"))
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	switch {
	case p == "/info":
		_, _ = w.Write([]byte(`{"OSType":"linux","Architecture":"x86_64"}`))
	case p == "/containers/json":
		var list []map[string]any
		for _, ct := range e.ctrs {
			list = append(list, map[string]any{"Id": ct[0], "Names": []string{"/" + ct[0]}, "Image": ct[1], "State": "running"})
		}
		_ = json.NewEncoder(w).Encode(list)
	case strings.HasPrefix(p, "/containers/"):
		id := strings.Split(p, "/")[2]
		for _, ct := range e.ctrs {
			if ct[0] == id {
				_ = json.NewEncoder(w).Encode(map[string]any{"Id": id, "Name": "/" + id, "Image": e.ctrImg[id], "Config": map[string]any{"Image": ct[1]}})
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
	case strings.HasPrefix(p, "/images/") && r.Method == http.MethodGet:
		if img, ok := e.images[strings.TrimSuffix(strings.TrimPrefix(p, "/images/"), "/json")]; ok {
			_ = json.NewEncoder(w).Encode(img)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// run 添加一个使用 img 的容器。
func (e *checkEnv) run(id, ref string, img localImage) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.ctrs = append(e.ctrs, [2]string{id, ref})
	e.ctrImg[id] = img.ID
	e.images[img.ID] = img
}

// assertReadOnly 确认检查没有改动守护进程，也没有从仓库下载镜像层。
func (e *checkEnv) assertReadOnly(t *testing.T, layers ...v1.Image) {
	t.Helper()
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, c := range e.calls {
		if !strings.HasPrefix(c, "GET ") {
			t.Errorf("检查更新不应改动 Docker: %s", c)
		}
	}
	for _, img := range layers {
		ls, _ := img.Layers()
		for _, l := range ls {
			d, _ := l.Digest()
			for _, c := range e.regCalls {
				if strings.HasPrefix(c, "GET ") && strings.HasSuffix(c, d.String()) {
					t.Errorf("检查更新不应下载镜像层: %s", c)
				}
			}
		}
	}
}

func (e *checkEnv) resetCalls() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.calls, e.regCalls = nil, nil
}

func (e *checkEnv) push(t *testing.T, ref string, img v1.Image) {
	t.Helper()
	tag, err := name.NewTag(ref)
	if err != nil {
		t.Fatal(err)
	}
	if err := remote.Write(tag, img); err != nil {
		t.Fatal(err)
	}
}

func (e *checkEnv) check(id string) (bool, string, error) {
	return newUpdateChecker(e.m, e.c).check(context.Background(), id)
}

// testImage 生成带平台与创建时间的随机镜像。
func testImage(t *testing.T, arch string) v1.Image {
	t.Helper()
	img, err := random.Image(1024, 2)
	if err != nil {
		t.Fatal(err)
	}
	cf, _ := img.ConfigFile()
	cf = cf.DeepCopy()
	cf.OS, cf.Architecture = "linux", arch
	cf.Created = v1.Time{Time: time.Now().UTC().Truncate(time.Second)}
	if img, err = mutate.ConfigFile(img, cf); err != nil {
		t.Fatal(err)
	}
	return img
}

// asLocal 返回镜像在经典镜像存储下的本地信息；digest 非空时带仓库摘要。
func asLocal(t *testing.T, img v1.Image, digest string) localImage {
	t.Helper()
	id, err := img.ConfigName()
	if err != nil {
		t.Fatal(err)
	}
	cf, _ := img.ConfigFile()
	l := localImage{ID: id.String(), Os: cf.OS, Architecture: cf.Architecture, Created: cf.Created.Format(time.RFC3339Nano)}
	for _, d := range cf.RootFS.DiffIDs {
		l.RootFS.Layers = append(l.RootFS.Layers, d.String())
	}
	if digest != "" {
		l.RepoDigests = []string{"app@" + digest}
	}
	return l
}

func digestOf(t *testing.T, d interface{ Digest() (v1.Hash, error) }) string {
	t.Helper()
	h, err := d.Digest()
	if err != nil {
		t.Fatal(err)
	}
	return h.String()
}

// #227：检查更新只读取清单，不下载镜像层、不导入镜像
func TestCheckUpdateReadOnly(t *testing.T) {
	e := newCheckEnv(t)
	ref := e.regHost + "/test/app:v1"
	old, next := testImage(t, "amd64"), testImage(t, "amd64")
	e.push(t, ref, old)
	oldDigest := digestOf(t, old)
	e.run("pulled", ref, asLocal(t, old, oldDigest))
	// 经代理导入的镜像没有仓库摘要
	e.run("loaded", ref, asLocal(t, old, ""))
	// containerd 镜像存储：导入后镜像 ID 与仓库、配置的摘要都不同
	ctrd := asLocal(t, old, "")
	ctrd.ID = "sha256:" + strings.Repeat("c", 64)
	e.run("containerd", ref, ctrd)
	ids := []string{"pulled", "loaded", "containerd"}

	e.resetCalls()
	for _, id := range ids {
		if has, _, err := e.check(id); err != nil || has {
			t.Errorf("%s: 镜像未变化时应为最新: %v %v", id, has, err)
		}
	}
	e.assertReadOnly(t, old)

	e.push(t, ref, next)
	e.resetCalls()
	want, _ := next.ConfigName()
	for _, id := range ids {
		if has, latest, err := e.check(id); err != nil || !has || latest != want.String() {
			t.Errorf("%s: 应检测到更新: %v %s %v", id, has, latest, err)
		}
	}
	e.assertReadOnly(t, old, next)
}

// 多平台镜像只更新了其他平台时，本机平台的镜像没有变化，不算有更新
func TestCheckUpdateOtherPlatformOnly(t *testing.T) {
	e := newCheckEnv(t)
	ref := e.regHost + "/test/multi:latest"
	tag, _ := name.NewTag(ref)
	amd, arm := testImage(t, "amd64"), testImage(t, "arm64")
	index := func(amd, arm v1.Image) v1.ImageIndex {
		return mutate.AppendManifests(empty.Index,
			mutate.IndexAddendum{Add: amd, Descriptor: v1.Descriptor{Platform: &v1.Platform{OS: "linux", Architecture: "amd64"}}},
			mutate.IndexAddendum{Add: arm, Descriptor: v1.Descriptor{Platform: &v1.Platform{OS: "linux", Architecture: "arm64"}}})
	}
	first := index(amd, arm)
	if err := remote.WriteIndex(tag, first); err != nil {
		t.Fatal(err)
	}
	e.run("amd", ref, asLocal(t, amd, digestOf(t, first)))
	armLocal := asLocal(t, arm, digestOf(t, first))
	armLocal.Variant = "v8" // 清单里没有写变体
	e.run("arm", ref, armLocal)
	if err := remote.WriteIndex(tag, index(amd, testImage(t, "arm64"))); err != nil {
		t.Fatal(err)
	}
	if has, _, err := e.check("amd"); err != nil || has {
		t.Fatalf("只更新了 arm64，amd64 不应有更新: %v %v", has, err)
	}
	if has, _, err := e.check("arm"); err != nil || !has {
		t.Fatalf("arm64 应有更新: %v %v", has, err)
	}
}

// 守护进程能查到摘要时不再由 Gately 访问仓库；认证信息传给守护进程
func TestCheckUpdateViaDaemon(t *testing.T) {
	e := newCheckEnv(t)
	digest := "sha256:" + strings.Repeat("d", 64)
	ref := "registry.example.com/team/app:v1"
	e.m.settings.Registries = []Registry{{Server: "registry.example.com", Username: "u", Password: "p"}}
	e.m.registryTransport = offlineTransport{}
	var auth, gotRef string
	e.distribution = func(w http.ResponseWriter, r *http.Request, r2 string) {
		auth, gotRef = r.Header.Get("X-Registry-Auth"), r2
		fmt.Fprintf(w, `{"Descriptor":{"digest":%q}}`, digest)
	}
	e.run("a", ref, localImage{ID: "sha256:a", RepoDigests: []string{"registry.example.com/team/app@" + digest}})
	if has, latest, err := e.check("a"); err != nil || has || latest != digest {
		t.Fatalf("摘要一致应为最新: %v %s %v", has, latest, err)
	}
	if auth == "" || gotRef != ref {
		t.Fatalf("应带认证查询原引用: %q %q", auth, gotRef)
	}
	// 摘要不同且读不到镜像配置时，按摘要判断为有更新
	e.run("b", ref, localImage{ID: "sha256:b", Os: "linux", Architecture: "amd64", RepoDigests: []string{"registry.example.com/team/app@sha256:other"}})
	if has, _, err := e.check("b"); err != nil || !has {
		t.Fatalf("摘要不同应有更新: %v %v", has, err)
	}
	// 没有仓库摘要可比、也读不到配置时报错，不能误报为有更新或最新
	e.run("c", ref, localImage{ID: "sha256:c", Os: "linux", Architecture: "amd64"})
	if has, _, err := e.check("c"); err == nil || has {
		t.Fatalf("无法比对时应报错: %v %v", has, err)
	}
}

// 直接查询失败时依次尝试镜像加速（含守护进程自己配置的）
func TestCheckUpdateViaMirror(t *testing.T) {
	e := newCheckEnv(t)
	e.m.settings.Mirrors = []string{"bad.example.com", "https://good.example.com/"}
	e.m.registryTransport = offlineTransport{}
	digest := "sha256:" + strings.Repeat("e", 64)
	var asked []string
	e.distribution = func(w http.ResponseWriter, r *http.Request, ref string) {
		asked = append(asked, ref)
		if strings.HasPrefix(ref, "good.example.com/") {
			fmt.Fprintf(w, `{"Descriptor":{"digest":%q}}`, digest)
			return
		}
		http.Error(w, `{"message":"connection refused"}`, http.StatusInternalServerError)
	}
	e.run("a", "nginx:1.27", localImage{ID: "sha256:a", RepoDigests: []string{"nginx@" + digest}})
	if has, _, err := e.check("a"); err != nil || has {
		t.Fatalf("应通过镜像加速查到同一摘要: %v %v", has, err)
	}
	if got := strings.Join(asked, " "); got != "nginx:1.27 bad.example.com/library/nginx:1.27 good.example.com/library/nginx:1.27" {
		t.Fatalf("查询顺序错误: %s", got)
	}
}

// 批量检查：并发执行，同一镜像引用只查询一次；某个仓库不通时按时限报错，不影响其他容器
func TestCheckAllConcurrentWithTimeout(t *testing.T) {
	oldSource, oldImage := checkSourceTimeout, checkImageTimeout
	checkSourceTimeout, checkImageTimeout = 300*time.Millisecond, 500*time.Millisecond
	t.Cleanup(func() { checkSourceTimeout, checkImageTimeout = oldSource, oldImage })
	e := newCheckEnv(t)
	e.m.registryTransport = offlineTransport{}
	digest := "sha256:" + strings.Repeat("f", 64)
	var running, peak, shared atomic.Int32
	e.distribution = func(w http.ResponseWriter, r *http.Request, ref string) {
		if n := running.Add(1); n > peak.Load() {
			peak.Store(n)
		}
		defer running.Add(-1)
		if strings.HasPrefix(ref, "stuck.example.com/") {
			<-r.Context().Done()
			return
		}
		if ref == "r.example.com/shared:1" {
			shared.Add(1)
		}
		time.Sleep(30 * time.Millisecond)
		fmt.Fprintf(w, `{"Descriptor":{"digest":%q}}`, digest)
	}
	local := localImage{ID: "sha256:l", RepoDigests: []string{"x@" + digest}}
	e.run("stuck", "stuck.example.com/app:1", local)
	for i := range 4 {
		e.run(fmt.Sprintf("shared%d", i), "r.example.com/shared:1", local)
	}
	for i := range 10 {
		e.run(fmt.Sprintf("c%d", i), fmt.Sprintf("r.example.com/app%d:1", i), local)
	}
	var lines []string
	if err := e.m.checkAll(context.Background(), e.c, func(s string) { lines = append(lines, s) }, nil); err != nil {
		t.Fatal(err)
	}
	if peak.Load() < 2 || peak.Load() > checkConcurrency {
		t.Errorf("并发数应在 2 到 %d 之间，实际 %d", checkConcurrency, peak.Load())
	}
	if shared.Load() != 1 {
		t.Errorf("同一引用应只查询一次，实际 %d 次", shared.Load())
	}
	if len(lines) != 16 || !strings.Contains(lines[15], "共 15 个运行中容器，0 个有更新") {
		t.Errorf("每个容器一行加汇总: %v", lines)
	}
	if got := e.m.updates["stuck"]; !strings.Contains(got.Error, "超时") {
		t.Errorf("不通的仓库应记为超时: %+v", got)
	}
	if got := e.m.updates["c9"]; got.Error != "" || got.HasUpdate {
		t.Errorf("其他容器应正常完成: %+v", got)
	}
	e.assertReadOnly(t)
}

// 中断批量检查时立即结束，未完成的容器保留上次的结果
func TestCheckAllCancel(t *testing.T) {
	e := newCheckEnv(t)
	e.m.registryTransport = offlineTransport{}
	started := make(chan struct{}, 1)
	e.distribution = func(w http.ResponseWriter, r *http.Request, ref string) {
		started <- struct{}{}
		<-r.Context().Done()
	}
	e.run("a", "r.example.com/app:1", localImage{ID: "sha256:l"})
	e.m.updates["a"] = UpdateInfo{HasUpdate: true}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-started
		cancel()
	}()
	if err := e.m.checkAll(ctx, e.c, func(string) {}, nil); err != context.Canceled {
		t.Fatalf("应返回取消错误: %v", err)
	}
	if got := e.m.updates["a"]; !got.HasUpdate || got.Error != "" {
		t.Fatalf("中断不应覆盖上次的结果: %+v", got)
	}
}

// containerd 镜像存储给所有镜像写上等于镜像 ID 的仓库摘要，按 Docker 记录的来源区分构建、导入与拉取
func TestCheckUpdateContainerdIdentity(t *testing.T) {
	e := newCheckEnv(t)
	e.m.registryTransport = offlineTransport{}
	img := func(id string) localImage {
		return localImage{ID: "sha256:" + id, Os: "linux", Architecture: "amd64", RepoDigests: []string{"app@sha256:" + id}}
	}
	for _, id := range []string{"built", "loaded", "pulled"} {
		e.run(id, id+":1", img(id))
	}
	e.identity = map[string]string{"sha256:built": `{"Build":[{"Ref":"x"}]}`, "sha256:loaded": `null`, "sha256:pulled": `{"Pull":[{"Repository":"docker.io/library/app"}]}`}

	// 仓库里没有该镜像：本机构建的标记为本地镜像，其余为检查失败
	e.distribution = func(w http.ResponseWriter, r *http.Request, ref string) {
		http.Error(w, `{"message":"errors:\ndenied: requested access to the resource is denied\n"}`, http.StatusForbidden)
	}
	for id, local := range map[string]bool{"built": true, "loaded": false, "pulled": false} {
		_, _, err := e.check(id)
		var se *skipError
		if err == nil || errors.As(err, &se) != local {
			t.Errorf("%s: 本地镜像判断应为 %v: %v", id, local, err)
		}
	}
	// 摘要不同但读不到镜像配置：拉取的镜像可按摘要判断，导入的不能
	e.distribution = func(w http.ResponseWriter, r *http.Request, ref string) {
		fmt.Fprint(w, `{"Descriptor":{"digest":"sha256:next"}}`)
	}
	if has, _, err := e.check("pulled"); err != nil || !has {
		t.Errorf("拉取的镜像摘要不同应有更新: %v %v", has, err)
	}
	if has, _, err := e.check("loaded"); err == nil || has {
		t.Errorf("导入的镜像无法比对时应报错: %v %v", has, err)
	}
	// 旧版 Docker 查不到来源时按摘要判断
	e.identity = nil
	if has, _, err := e.check("loaded"); err != nil || !has {
		t.Errorf("查不到来源时按摘要判断: %v %v", has, err)
	}
}

// 只改了环境变量的镜像，层与创建时间都不变，仍应检测到更新
func TestCheckUpdateConfigOnlyChange(t *testing.T) {
	e := newCheckEnv(t)
	ref := e.regHost + "/test/repro:latest"
	old := testImage(t, "amd64")
	e.run("a", ref, asLocal(t, old, digestOf(t, old)))
	cf, _ := old.ConfigFile()
	cf = cf.DeepCopy()
	cf.Config.Env = []string{"A=1"}
	next, err := mutate.ConfigFile(old, cf)
	if err != nil {
		t.Fatal(err)
	}
	e.push(t, ref, next)
	if has, _, err := e.check("a"); err != nil || !has {
		t.Fatalf("应检测到更新: %v %v", has, err)
	}
}

// 仓库账号失效、镜像加速地址拒绝访问都不能当成“本地镜像”；原仓库答复不存在时才是
func TestCheckUpdateMissingOnlyFromOrigin(t *testing.T) {
	for _, c := range []struct {
		name, ref, origin, mirror string
		creds, skipped            bool
	}{
		{"加速地址拒绝", "nginx:1.27", "connection refused", "denied: not in whitelist", false, false},
		{"账号失效", "registry.example.com/app:v1", "unauthorized: authentication required", "", true, false},
		{"没有账号", "registry.example.com/app:v1", "unauthorized: authentication required", "", false, true},
		{"有账号但镜像不存在", "myapp:latest", "denied: requested access to the resource is denied", "", true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newCheckEnv(t)
			e.m.registryTransport = offlineTransport{}
			if c.mirror != "" {
				e.m.settings.Mirrors = []string{"mirror.example.com"}
			}
			if c.creds {
				e.m.settings.Registries = []Registry{{Server: registryHost(c.ref), Username: "u", Password: "p"}}
			}
			e.distribution = func(w http.ResponseWriter, _ *http.Request, ref string) {
				msg := c.origin
				if strings.HasPrefix(ref, "mirror.example.com/") {
					msg = c.mirror
				}
				http.Error(w, fmt.Sprintf(`{"message":%q}`, msg), http.StatusInternalServerError)
			}
			e.run("a", c.ref, localImage{ID: "sha256:a"})
			_, _, err := e.check("a")
			var se *skipError
			if err == nil || errors.As(err, &se) != c.skipped {
				t.Fatalf("应跳过=%v，实际: %v", c.skipped, err)
			}
		})
	}
}
