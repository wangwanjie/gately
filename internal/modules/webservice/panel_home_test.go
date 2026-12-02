package webservice

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

var (
	touchRe    = regexp.MustCompile(`<link rel="apple-touch-icon" href="([^"]*)">`)
	manifestRe = regexp.MustCompile(`<link rel="manifest" href="([^"]*)">`)
)

// testPNG 生成 w×h 的纯色 PNG（data:image/png）。
func homePNG(t *testing.T, w, h int, c color.Color) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func pngSize(t *testing.T, data []byte) (int, int) {
	t.Helper()
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("不是有效的 PNG: %v", err)
	}
	return cfg.Width, cfg.Height
}

// 没有任何自定义图标时，页面声明 apple-touch-icon 与 manifest，指向内置默认图标。
func TestPanelHomeDefault(t *testing.T) {
	h, _ := panelHandler(t, []Panel{{Key: "p1", Name: "家里", Enable: true, Title: "我的导航", Links: []PanelLink{{Name: "NAS", URL: "https://nas.example.com"}}}})
	page := panelGet(h, "/", "203.0.113.9:1").Body.String()
	m := touchRe.FindStringSubmatch(page)
	if m == nil || !strings.HasPrefix(m[1], "/__gately_panel/touch.png?v=") {
		t.Fatalf("页面应声明 apple-touch-icon: %v", m)
	}
	if mm := manifestRe.FindStringSubmatch(page); mm == nil || !strings.HasPrefix(mm[1], "/__gately_panel/manifest.webmanifest?v=") {
		t.Fatalf("页面应声明 manifest: %v", mm)
	}
	// 未登录、不带 Cookie 的请求（iOS 取图标的方式）也能取到图标
	w := panelGet(h, m[1], "203.0.113.9:1")
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("touch 图标: %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	if wd, ht := pngSize(t, w.Body.Bytes()); wd != 180 || ht != 180 {
		t.Errorf("apple-touch-icon 应为 180 像素: %dx%d", wd, ht)
	}
	for name, want := range map[string]int{"icon-192.png": 192, "icon-512.png": 512, "icon-maskable.png": 512} {
		w := panelGet(h, "/__gately_panel/"+name, "203.0.113.9:1")
		if w.Code != 200 {
			t.Fatalf("%s: %d", name, w.Code)
		}
		if wd, ht := pngSize(t, w.Body.Bytes()); wd != want || ht != want {
			t.Errorf("%s 尺寸 %dx%d", name, wd, ht)
		}
	}
	// manifest：名称取页面标题，图标地址都在 /__gately_panel/ 下
	w = panelGet(h, "/__gately_panel/manifest.webmanifest", "203.0.113.9:1")
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/manifest+json") {
		t.Fatalf("manifest: %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	var mf struct {
		Name  string `json:"name"`
		Icons []struct {
			Src     string `json:"src"`
			Purpose string `json:"purpose"`
		} `json:"icons"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &mf); err != nil {
		t.Fatal(err)
	}
	if mf.Name != "我的导航" || len(mf.Icons) != 3 || mf.Icons[2].Purpose != "maskable" {
		t.Errorf("manifest 内容: %+v", mf)
	}
	for _, ic := range mf.Icons {
		if r := panelGet(h, ic.Src, "203.0.113.9:1"); r.Code != 200 {
			t.Errorf("manifest 图标 %s 取不到: %d", ic.Src, r.Code)
		}
	}
	// 条件请求与 HEAD
	etag := w.Header().Get("ETag")
	r := panelGetHeader(h, "/__gately_panel/touch.png", "If-None-Match", panelGet(h, "/__gately_panel/touch.png", "203.0.113.9:1").Header().Get("ETag"))
	if r.Code != 304 {
		t.Errorf("ETag 命中应返回 304: %d (%s)", r.Code, etag)
	}
	// 其他路径仍是 404
	if r := panelGet(h, "/__gately_panel/secret.png", "203.0.113.9:1"); r.Code != 404 {
		t.Errorf("未登记的路径应为 404: %d", r.Code)
	}
}

// 自定义主屏幕图标优先；没有时用内联位图的页面图标；SVG、内置图标等无法光栅化的写法退回默认图标。
func TestPanelHomeSources(t *testing.T) {
	red := color.RGBA{R: 200, A: 255}
	build := func(p Panel) *homeIcons {
		p.Key, p.Enable = "p1", true
		p.Name = "家里"
		p.Links = []PanelLink{{Name: "NAS", URL: "https://nas.example.com"}}
		h, auth := panelHandler(t, []Panel{p})
		_ = h
		cp, ok := auth.panels.get("p1")
		if !ok {
			t.Fatal("面板未载入")
		}
		return cp.home
	}
	pixel := func(h *homeIcons, name string, x, y int) color.RGBA {
		img, err := png.Decode(bytes.NewReader(h.files[name]))
		if err != nil {
			t.Fatal(err)
		}
		r, g, b, a := img.At(x, y).RGBA()
		return color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
	}
	if h := build(Panel{}); h.tag != homeDefaultV {
		t.Errorf("没有图标时应为默认图标: %s", h.tag)
	}
	h := build(Panel{HomeIcon: homePNG(t, 512, 512, red)})
	if h.tag == homeDefaultV || pixel(h, homeTouch, 90, 90) != red || pixel(h, homeIcon192, 10, 10) != red {
		t.Errorf("应使用自定义主屏幕图标: %s", h.tag)
	}
	// 可遮罩图标：四角为底色，中间为图形
	if pixel(h, homeMaskable, 2, 2) != red || pixel(h, homeMaskable, 256, 256) != red {
		t.Error("可遮罩图标的底色与图形应与源图一致")
	}
	// 自定义图标优先于页面图标
	h = build(Panel{HomeIcon: homePNG(t, 256, 256, red), Icon: homePNG(t, 64, 64, color.RGBA{B: 200, A: 255})})
	if pixel(h, homeIcon512, 100, 100) != red {
		t.Error("主屏幕图标应优先于页面图标")
	}
	// 没有主屏幕图标时用页面图标；非方形图居中铺在白底上，透明区域变为不透明
	h = build(Panel{Icon: homePNG(t, 128, 64, color.RGBA{B: 200, A: 255})})
	if got := pixel(h, homeIcon512, 256, 256); got != (color.RGBA{B: 200, A: 255}) {
		t.Errorf("页面图标应作为主屏幕图标: %v", got)
	}
	if got := pixel(h, homeIcon512, 256, 5); got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Errorf("上下留白应为不透明白底: %v", got)
	}
	// JPEG 页面图标也可用
	var jb bytes.Buffer
	_ = jpeg.Encode(&jb, image.NewRGBA(image.Rect(0, 0, 40, 40)), nil)
	if h := build(Panel{Icon: "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(jb.Bytes())}); h.tag == homeDefaultV {
		t.Error("JPEG 页面图标应可作为主屏幕图标")
	}
	// 文字、内置图标、SVG 无法在服务端光栅化，退回默认
	for _, ic := range []string{"📦", "builtin:github", "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte("<svg xmlns='http://www.w3.org/2000/svg'/>"))} {
		if h := build(Panel{Icon: ic}); h.tag != homeDefaultV {
			t.Errorf("%.20s 应退回默认图标", ic)
		}
	}
}

func TestValidateHomeIcon(t *testing.T) {
	red := color.RGBA{R: 200, A: 255}
	if n, err := validateHomeIcon(""); err != nil || n != 0 {
		t.Errorf("空图标应有效: %d %v", n, err)
	}
	ok := homePNG(t, 512, 512, red)
	if n, err := validateHomeIcon(ok); err != nil || n != len(ok) {
		t.Errorf("方形 PNG 应有效: %v", err)
	}
	var jb bytes.Buffer
	_ = jpeg.Encode(&jb, image.NewRGBA(image.Rect(0, 0, 200, 200)), nil)
	bad := map[string]string{
		"非方形":    homePNG(t, 300, 200, red),
		"太小":     homePNG(t, 64, 64, red),
		"太大":     homePNG(t, 1100, 1100, red),
		"JPEG":   "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(jb.Bytes()),
		"SVG":    "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte("<svg/>")),
		"图片地址":   "https://example.com/a.png",
		"伪造数据":   "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("not a png")),
		"base64": "data:image/png;base64,@@@",
	}
	for name, v := range bad {
		if _, err := validateHomeIcon(v); err == nil {
			t.Errorf("%s 应被拒绝", name)
		}
	}
	// 经面板保存校验
	p := Panel{Name: "家", HomeIcon: homePNG(t, 300, 200, red), Links: []PanelLink{{Name: "NAS", URL: "https://nas.example.com"}}}
	if err := p.validate(); err == nil {
		t.Error("面板保存时应校验主屏幕图标")
	}
}

// 停用的面板与预览不声明、不输出主屏幕图标。
func TestPanelHomeDisabled(t *testing.T) {
	h, _ := panelHandler(t, []Panel{{Key: "p1", Name: "家里", Enable: false, Links: []PanelLink{{Name: "NAS", URL: "https://nas.example.com"}}}})
	if w := panelGet(h, "/__gately_panel/touch.png", "203.0.113.9:1"); w.Code != 404 {
		t.Errorf("停用面板的图标应为 404: %d", w.Code)
	}
}

// panelGetHeader 带一个请求头发起 GET。
func panelGetHeader(h *siteHandler, path, key, val string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", "http://home.nav.test"+path, nil)
	r.Host = "home.nav.test"
	r.RemoteAddr = "203.0.113.9:1"
	r.Header.Set(key, val)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// 页面的 CSP 默认拒绝一切，必须单独放行同源 manifest，否则安卓 Chrome 加载 manifest 会被 CSP 拦截。
func TestPanelHomeCSP(t *testing.T) {
	h, _ := panelHandler(t, []Panel{{Key: "p1", Name: "家里", Enable: true, Links: []PanelLink{{Name: "NAS", URL: "https://nas.example.com"}}}})
	csp := panelGet(h, "/", "203.0.113.9:1").Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "manifest-src 'self'") {
		t.Errorf("CSP 应放行同源 manifest: %s", csp)
	}
}

// 声明超大尺寸的小图片不做整图解码（否则会一次分配数 GB 内存），退回默认图标。
func TestDecodeInlineBitmapRejectsHugeDimensions(t *testing.T) {
	// 只改写 IHDR 中的宽高：图片数据只有 32×32，头部声明 60000×60000
	src := homePNG(t, 32, 32, color.RGBA{G: 200, A: 255})
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(src, "data:image/png;base64,"))
	if err != nil {
		t.Fatal(err)
	}
	// PNG 签名 8 字节 + 长度 4 + 类型 4 后即为宽、高（大端），CRC 不重算：DecodeConfig 先读尺寸
	binaryPut := func(off int, v uint32) {
		raw[off], raw[off+1], raw[off+2], raw[off+3] = byte(v>>24), byte(v>>16), byte(v>>8), byte(v)
	}
	binaryPut(16, 60000)
	binaryPut(20, 60000)
	huge := "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw)
	if img := decodeInlineBitmap(huge); img != nil {
		t.Fatalf("超大尺寸图片不应被解码: %v", img.Bounds())
	}
	if h := buildHomeIcons(&Panel{Icon: huge}); h != defaultHomeIcons() {
		t.Fatal("超大尺寸图片应退回默认图标")
	}
	if img := decodeInlineBitmap(src); img == nil {
		t.Fatal("正常尺寸的图片应能解码")
	}
}

// 图标来源不变时重建面板库沿用已生成的图标，来源变化时重新生成。
func TestPanelStoreReusesHomeIcons(t *testing.T) {
	s := newPanelStore()
	p := Panel{Key: "p1", Enable: true, Name: "家里", Icon: homePNG(t, 64, 64, color.RGBA{R: 200, A: 255}),
		Links: []PanelLink{{Name: "NAS", URL: "https://nas.example.com"}}}
	s.set([]Panel{p})
	first, ok := s.get("p1")
	if !ok || first.home == defaultHomeIcons() {
		t.Fatal("面板未载入或未使用页面图标")
	}
	p.Title = "改了标题"
	s.set([]Panel{p})
	second, _ := s.get("p1")
	if second.home != first.home {
		t.Fatal("图标来源未变时应沿用已生成的图标")
	}
	p.Icon = homePNG(t, 64, 64, color.RGBA{B: 200, A: 255})
	s.set([]Panel{p})
	third, _ := s.get("p1")
	if third.home == first.home || third.home.tag == first.home.tag {
		t.Fatal("图标来源变化后应重新生成")
	}
}
