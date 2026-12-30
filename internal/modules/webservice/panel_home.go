package webservice

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// 导航面板的主屏幕图标（添加到桌面 / Web Clip）。
// iOS 添加到主屏幕时读取 apple-touch-icon（PNG，不支持 SVG），安卓 Chrome 读取 Web App Manifest 中的图标；
// 面板页面原先只声明了 SVG 的标签页图标，两个系统都拿不到可用的图标，桌面上显示成标题首字母或页面截图。
// 现在页面声明 apple-touch-icon 与 manifest，图标取自（按优先级）：
//  1. 面板设置的“主屏幕图标”（HomeIcon，管理界面把上传的图片转成不透明的方形 PNG）；
//  2. 面板的页面图标或标签页图标是内联的 PNG/JPEG/GIF 位图时，铺在白底上使用；
//  3. 内置的默认图标（homeicons 目录，SVG 源文件与 PNG 成品）。
//
// 这几个地址不需要认证：iOS 添加到主屏幕时的图标请求不带 Cookie，开启网页认证的面板同样需要能取到图标。
// 内容只有图标图片与 manifest（名称），不含链接等面板内容。
const (
	// panelHomePath 为主屏幕图标相关文件所在的路径前缀
	panelHomePath = "/__gately_panel/"
	// 各文件名：touch.png 为 apple-touch-icon（180 像素），icon-192、icon-512 为 manifest 中的普通图标，
	// icon-maskable.png 为 manifest 中的可遮罩图标（图形缩在中间 80% 的安全区内）
	homeTouch     = "touch.png"
	homeIcon192   = "icon-192.png"
	homeIcon512   = "icon-512.png"
	homeMaskable  = "icon-maskable.png"
	homeManifest  = "manifest.webmanifest"
	homeDefaultV  = "default"
	homeBrandHex  = "#0e7c66"
	maxHomeIconPx = 1024
	minHomeIconPx = 120
	// maxHomeIconLen 为主屏幕图标 data:image/png 的字符数上限（512 像素的 PNG 通常不到 100 KB）
	maxHomeIconLen = 384 << 10
)

//go:embed homeicons/*.png
var homeIconFS embed.FS

// homeDataPNGRe 校验主屏幕图标：只接受 base64 的 PNG（管理界面上传时统一转成 PNG）。
var homeDataPNGRe = regexp.MustCompile(`^data:image/png;base64,([A-Za-z0-9+/]+={0,2})$`)

// validateHomeIcon 校验主屏幕图标，返回其占用的字节数（计入面板的图标总量）。
// 要求是方形 PNG，边长在 120 到 1024 像素之间：非方形的图在桌面上会被拉伸或裁切。
func validateHomeIcon(icon string) (int, error) {
	if icon == "" {
		return 0, nil
	}
	if len(icon) > maxHomeIconLen {
		return 0, fmt.Errorf("主屏幕图标不能超过 %d KB", maxHomeIconLen>>10)
	}
	m := homeDataPNGRe.FindStringSubmatch(icon)
	if m == nil {
		return 0, errors.New("主屏幕图标需为 PNG 图片（上传时会自动转换）")
	}
	raw, err := base64.StdEncoding.DecodeString(m[1])
	if err != nil {
		return 0, errors.New("主屏幕图标的图片数据无效")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return 0, errors.New("主屏幕图标不是有效的 PNG 图片")
	}
	if cfg.Width != cfg.Height {
		return 0, errors.New("主屏幕图标需为正方形图片")
	}
	if cfg.Width < minHomeIconPx || cfg.Width > maxHomeIconPx {
		return 0, fmt.Errorf("主屏幕图标的边长需在 %d 到 %d 像素之间", minHomeIconPx, maxHomeIconPx)
	}
	return len(icon), nil
}

// homeIcons 是面板编译出的主屏幕图标成品：files 为文件名到 PNG 内容，tag 为内容指纹（页面中地址的版本参数）。
type homeIcons struct {
	files map[string][]byte
	tag   string
}

// buildHomeIcons 按优先级选出图标来源并生成各尺寸的 PNG；任何一步失败都退回内置默认图标。
func buildHomeIcons(p *Panel) *homeIcons {
	for _, src := range []string{p.HomeIcon, p.Icon, p.Favicon} {
		img := decodeInlineBitmap(src)
		if img == nil {
			continue
		}
		if h := homeFromImage(img); h != nil {
			return h
		}
	}
	return defaultHomeIcons()
}

var defaultHome = func() *homeIcons {
	files := map[string][]byte{}
	for name, embedded := range map[string]string{homeTouch: "touch-180.png", homeIcon192: "icon-192.png", homeIcon512: "icon-512.png", homeMaskable: "maskable-512.png"} {
		data, err := homeIconFS.ReadFile("homeicons/" + embedded)
		if err != nil {
			panic("missing embedded home icon " + embedded)
		}
		files[name] = data
	}
	return &homeIcons{files: files, tag: homeDefaultV}
}()

// defaultHomeIcons 返回内置的默认主屏幕图标（只读，所有面板共用）。
func defaultHomeIcons() *homeIcons {
	return defaultHome
}

// maxInlineBitmapPx 是用作主屏幕图标来源的内联位图允许的最大边长。
const maxInlineBitmapPx = 4096

// decodeInlineBitmap 解码内联的 PNG/JPEG/GIF 位图；其他写法（内置图标、SVG、ICO、图片地址、文字）返回 nil。
func decodeInlineBitmap(icon string) image.Image {
	m := panelDataImageRe.FindStringSubmatch(icon)
	if m == nil {
		return nil
	}
	if !strings.HasPrefix(icon, "data:image/png") && !strings.HasPrefix(icon, "data:image/jpeg") && !strings.HasPrefix(icon, "data:image/gif") {
		return nil
	}
	raw, err := base64.StdEncoding.DecodeString(m[2])
	if err != nil {
		return nil
	}
	// 先只读图片头确认尺寸：数 KB 的图片可以声明数万像素见方，整图解码会一次分配数 GB 内存，
	// 在小内存设备上直接触发 OOM；超出 homeFromImage 可处理范围的图片不解码
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width < 16 || cfg.Height < 16 || cfg.Width > maxInlineBitmapPx || cfg.Height > maxInlineBitmapPx {
		return nil
	}
	var img image.Image
	switch {
	case strings.HasPrefix(icon, "data:image/png"):
		img, err = png.Decode(bytes.NewReader(raw))
	case strings.HasPrefix(icon, "data:image/jpeg"):
		img, err = jpeg.Decode(bytes.NewReader(raw))
	default:
		img, err = gif.Decode(bytes.NewReader(raw))
	}
	if err != nil {
		return nil
	}
	return img
}

// homeFromImage 把任意比例的位图整理成各尺寸的主屏幕图标：先铺在白底的方形画布上（透明区域在 iOS 上会变成黑色，
// 所以必须不透明），再缩放到各尺寸；可遮罩版本把图形缩到 80% 放在与图标边缘同色的底上。
func homeFromImage(src image.Image) *homeIcons {
	b := src.Bounds()
	if b.Dx() < 16 || b.Dy() < 16 || b.Dx() > maxInlineBitmapPx || b.Dy() > maxInlineBitmapPx {
		return nil
	}
	side := max(b.Dx(), b.Dy())
	sq := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(sq, sq.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(sq, image.Rect((side-b.Dx())/2, (side-b.Dy())/2, (side-b.Dx())/2+b.Dx(), (side-b.Dy())/2+b.Dy()), src, b.Min, draw.Over)
	files := map[string][]byte{}
	for name, size := range map[string]int{homeTouch: 180, homeIcon192: 192, homeIcon512: 512} {
		data, err := encodePNG(resizeSquare(sq, size))
		if err != nil {
			return nil
		}
		files[name] = data
	}
	// 可遮罩图标：底色取画布左上角（图标边缘）的颜色，图形居中缩到 410 像素（512 的 80%）
	bg := sq.At(0, 0)
	canvas := image.NewRGBA(image.Rect(0, 0, 512, 512))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
	inner := resizeSquare(sq, 410)
	draw.Draw(canvas, image.Rect(51, 51, 461, 461), inner, image.Point{}, draw.Src)
	data, err := encodePNG(canvas)
	if err != nil {
		return nil
	}
	files[homeMaskable] = data
	sum := sha256.Sum256(files[homeIcon512])
	return &homeIcons{files: files, tag: hex.EncodeToString(sum[:6])}
}

func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// resizeSquare 把不透明的方形图缩放到 size×size：按覆盖面积加权平均，缩小时等价于盒式滤波，放大时退化为最近邻，
// 不引入外部依赖，图标只在保存后生成一次。
func resizeSquare(src *image.RGBA, size int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	sw := src.Bounds().Dx()
	scale := float64(sw) / float64(size)
	for y := range size {
		y0, y1 := float64(y)*scale, float64(y+1)*scale
		for x := range size {
			x0, x1 := float64(x)*scale, float64(x+1)*scale
			var r, g, b, wsum float64
			for sy := int(y0); sy < sw && float64(sy) < y1; sy++ {
				wy := min(float64(sy+1), y1) - max(float64(sy), y0)
				for sx := int(x0); sx < sw && float64(sx) < x1; sx++ {
					w := (min(float64(sx+1), x1) - max(float64(sx), x0)) * wy
					c := src.RGBAAt(sx, sy)
					r += float64(c.R) * w
					g += float64(c.G) * w
					b += float64(c.B) * w
					wsum += w
				}
			}
			if wsum == 0 {
				continue
			}
			dst.SetRGBA(x, y, color.RGBA{R: uint8(r/wsum + 0.5), G: uint8(g/wsum + 0.5), B: uint8(b/wsum + 0.5), A: 255})
		}
	}
	return dst
}

// homeManifest 返回面板的 Web App Manifest：安卓 Chrome 添加到主屏幕时据此取名称与图标。
// display 用 browser：面板里的链接多为其他网站，在独立窗口中打开反而不便；起始地址为面板所在的路径，base 见 newPanel。
func (p *compiledPanel) homeManifest(base string) []byte {
	name := p.TabTitle
	if name == "" {
		name = p.Title
	}
	if name == "" {
		name = p.Name
	}
	short := []rune(name)
	if len(short) > 12 {
		short = short[:12]
	}
	v := "?v=" + p.home.tag
	type icon struct {
		Src     string `json:"src"`
		Sizes   string `json:"sizes"`
		Type    string `json:"type"`
		Purpose string `json:"purpose"`
	}
	m := map[string]any{
		"name":             name,
		"short_name":       string(short),
		"start_url":        base + "/",
		"scope":            base + "/",
		"display":          "browser",
		"background_color": "#ffffff",
		"theme_color":      homeBrandHex,
		"icons": []icon{
			{Src: base + panelHomePath + homeIcon192 + v, Sizes: "192x192", Type: "image/png", Purpose: "any"},
			{Src: base + panelHomePath + homeIcon512 + v, Sizes: "512x512", Type: "image/png", Purpose: "any"},
			{Src: base + panelHomePath + homeMaskable + v, Sizes: "512x512", Type: "image/png", Purpose: "maskable"},
		},
	}
	out, _ := json.Marshal(m)
	return out
}

// panelAt 返回请求路径对应的导航面板与它所在的路径前缀：分路径规则先于站点类型匹配，
// 命中的规则不是导航面板，或站点本身不是导航面板时 ok 为 false。
func (h *siteHandler) panelAt(reqPath string) (key, base string, ok bool) {
	if h.site.Type != TypePanel && !h.hasPanelLocation {
		return "", "", false
	}
	if l := matchLocation(h.locations, reqPath); l != nil {
		return l.panel, l.base(), l.action == TypePanel
	}
	return h.site.Panel, "", h.site.Type == TypePanel
}

// showsPanel 判断请求是否可能显示导航面板，需要识别已登录的访客。有路径重写时面板可能由改写后的路径命中，一律按可能处理。
func (h *siteHandler) showsPanel(reqPath string) bool {
	if len(h.rewrites) > 0 {
		return h.site.Type == TypePanel || h.hasPanelLocation
	}
	_, _, ok := h.panelAt(reqPath)
	return ok
}

// servePanelHome 响应导航面板的主屏幕图标与 manifest（不需要认证），命中时返回 true。
func (h *siteHandler) servePanelHome(w http.ResponseWriter, r *http.Request) bool {
	key, base, ok := h.panelAt(r.URL.Path)
	if !ok || !strings.HasPrefix(r.URL.Path, base+panelHomePath) {
		return false
	}
	name := strings.TrimPrefix(r.URL.Path, base+panelHomePath)
	if name != homeTouch && name != homeIcon192 && name != homeIcon512 && name != homeMaskable && name != homeManifest {
		return false
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	var p *compiledPanel
	if h.auth != nil {
		p, _ = h.auth.panels.get(key)
	}
	if p == nil || !p.Enable || p.home == nil {
		return false
	}
	var body []byte
	ctype := "image/png"
	if name == homeManifest {
		body, ctype = p.homeManifest(base), "application/manifest+json; charset=utf-8"
	} else {
		body = p.home.files[name]
	}
	sum := sha256.Sum256(body)
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`
	hd := w.Header()
	hd.Set("Content-Type", ctype)
	hd.Set("ETag", etag)
	// 地址带 ?v=内容指纹，内容变化时地址随之变化，可以放心缓存一天；manifest 内容随名称变化，缓存时间短些
	if name == homeManifest {
		hd.Set("Cache-Control", "public, max-age=300")
	} else {
		hd.Set("Cache-Control", "public, max-age=86400")
	}
	hd.Set("X-Content-Type-Options", "nosniff")
	hd.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	if etagMatches(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return true
	}
	hd.Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
	return true
}
