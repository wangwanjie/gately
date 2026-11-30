package webservice

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

// 站点自带的 robots.txt 与 favicon.ico（#137）：由 Gately 直接响应，不经过后端，适合自身不能修改这两个文件的站点。
// 只响应精确路径 /robots.txt 与 /favicon.ico 的 GET 与 HEAD，位于访问控制与 WAF 之后、认证之前
// （爬虫与浏览器取这两个文件时不会带登录凭据，需要登录的站点同样可以声明禁止爬虫、在登录页显示图标）。

// robots.txt 的模式：空为不处理（交给站点类型原有的行为），disallow 为禁止所有爬虫，custom 为自定义内容。
const (
	RobotsOff      = ""
	RobotsDisallow = "disallow"
	RobotsCustom   = "custom"
)

const (
	// maxRobotsText 为自定义 robots.txt 的字节上限（搜索引擎本身通常只读取前 500 KiB，站点级设置无需这么大）
	maxRobotsText = 16 << 10
	// maxFaviconBytes 为站点图标解码后的字节上限，配置中以 data: 地址保存，随站点列表一起返回，所以限制得较小
	maxFaviconBytes = 64 << 10
	// robotsDisallowAll 为“禁止爬虫”模式的内容
	robotsDisallowAll = "User-agent: *\nDisallow: /\n"
)

// siteFile 是编译好的、固定内容的响应。
type siteFile struct {
	body        []byte
	contentType string
	etag        string
	// sandbox 为 true 时附加沙箱 CSP（SVG 被直接打开时不能执行脚本）
	sandbox bool
}

// validateSiteFiles 校验并规范化站点的 robots.txt 与 favicon 设置。
func (s *Site) validateSiteFiles() error {
	s.Robots = strings.TrimSpace(s.Robots)
	switch s.Robots {
	case RobotsOff, RobotsDisallow:
		// 与内容无关的模式不保留文本，避免保存里看不见的内容
		s.RobotsText = ""
	case RobotsCustom:
		s.RobotsText = strings.ReplaceAll(s.RobotsText, "\r\n", "\n")
		if strings.TrimSpace(s.RobotsText) == "" {
			return errors.New("自定义 robots.txt 的内容不能为空")
		}
		if len(s.RobotsText) > maxRobotsText {
			return errors.New("自定义 robots.txt 内容过长（上限 16 KB）")
		}
		if !utf8.ValidString(s.RobotsText) || strings.ContainsRune(s.RobotsText, 0) {
			return errors.New("自定义 robots.txt 需为 UTF-8 文本")
		}
		if !strings.HasSuffix(s.RobotsText, "\n") {
			s.RobotsText += "\n"
		}
	default:
		return errors.New("robots.txt 设置无效")
	}
	s.Favicon = strings.TrimSpace(s.Favicon)
	if s.Favicon != "" {
		if _, err := parseFavicon(s.Favicon); err != nil {
			return err
		}
	}
	return nil
}

// parseFavicon 把 data: 地址解码为图标。格式由内容判断（PNG、ICO、JPEG、GIF、WebP、SVG），不信任声明的类型。
func parseFavicon(uri string) (*siteFile, error) {
	rest, ok := strings.CutPrefix(uri, "data:")
	if !ok {
		return nil, errors.New("站点图标需为上传的图片")
	}
	meta, payload, ok := strings.Cut(rest, ",")
	if !ok || !strings.HasSuffix(meta, ";base64") {
		return nil, errors.New("站点图标格式无效")
	}
	// 编码后长度先做粗略检查，避免为超大输入分配解码缓冲
	if len(payload) > maxFaviconBytes*4/3+8 {
		return nil, errors.New("站点图标过大（上限 64 KB）")
	}
	data, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return nil, errors.New("站点图标格式无效")
	}
	if len(data) == 0 {
		return nil, errors.New("站点图标格式无效")
	}
	if len(data) > maxFaviconBytes {
		return nil, errors.New("站点图标过大（上限 64 KB）")
	}
	ct, sandbox := sniffIcon(data)
	if ct == "" {
		return nil, errors.New("站点图标需为 PNG、ICO、JPEG、GIF、WebP 或 SVG 图片")
	}
	sum := sha256.Sum256(data)
	return &siteFile{body: data, contentType: ct, etag: `"` + hex.EncodeToString(sum[:8]) + `"`, sandbox: sandbox}, nil
}

// sniffIcon 按文件头识别图标格式，返回内容类型；SVG 需要沙箱 CSP。
func sniffIcon(b []byte) (ct string, sandbox bool) {
	switch {
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png", false
	case bytes.HasPrefix(b, []byte{0, 0, 1, 0}) && len(b) >= 6:
		return "image/x-icon", false
	case bytes.HasPrefix(b, []byte{0xff, 0xd8, 0xff}):
		return "image/jpeg", false
	case bytes.HasPrefix(b, []byte("GIF87a")), bytes.HasPrefix(b, []byte("GIF89a")):
		return "image/gif", false
	case len(b) >= 12 && bytes.Equal(b[:4], []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")):
		return "image/webp", false
	}
	head := b
	if len(head) > 1024 {
		head = head[:1024]
	}
	h := strings.ToLower(string(bytes.TrimPrefix(bytes.TrimSpace(head), []byte("\xef\xbb\xbf"))))
	// 常见导出工具会在 <svg 前加 XML 声明、DOCTYPE 或注释，这些开头也按 SVG 识别（前 1KB 内须出现 <svg）
	if utf8.Valid(b) && (strings.HasPrefix(h, "<svg") || (strings.HasPrefix(h, "<?xml") || strings.HasPrefix(h, "<!doctype svg") || strings.HasPrefix(h, "<!--")) && strings.Contains(h, "<svg")) {
		return "image/svg+xml", true
	}
	return "", false
}

// compileSiteFiles 编译站点的固定响应；站点没有相应设置时返回 nil。
func compileSiteFiles(s *Site) (robots, favicon *siteFile) {
	switch s.Robots {
	case RobotsDisallow:
		robots = newTextFile(robotsDisallowAll)
	case RobotsCustom:
		if s.RobotsText != "" {
			robots = newTextFile(s.RobotsText)
		}
	}
	if s.Favicon != "" {
		// 保存时已校验；旧版本写入的无效内容在这里忽略
		favicon, _ = parseFavicon(s.Favicon)
	}
	return robots, favicon
}

func newTextFile(text string) *siteFile {
	sum := sha256.Sum256([]byte(text))
	return &siteFile{body: []byte(text), contentType: "text/plain; charset=utf-8", etag: `"` + hex.EncodeToString(sum[:8]) + `"`}
}

// serveSiteFile 在请求命中站点自带的 robots.txt 或 favicon.ico 时直接响应并返回 true。
func (h *siteHandler) serveSiteFile(w http.ResponseWriter, r *http.Request) bool {
	if h.robotsFile == nil && h.faviconFile == nil {
		return false
	}
	var f *siteFile
	switch r.URL.Path {
	case "/robots.txt":
		f = h.robotsFile
	case "/favicon.ico":
		f = h.faviconFile
	}
	if f == nil || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		return false
	}
	hd := w.Header()
	hd.Set("Content-Type", f.contentType)
	hd.Set("Content-Length", strconv.Itoa(len(f.body)))
	hd.Set("X-Content-Type-Options", "nosniff")
	hd.Set("ETag", f.etag)
	// 图标缓存一天，robots.txt 缓存一小时：修改设置后爬虫与浏览器能较快看到新内容
	if f.sandbox || f.contentType != "text/plain; charset=utf-8" {
		hd.Set("Cache-Control", "public, max-age=86400")
	} else {
		hd.Set("Cache-Control", "public, max-age=3600")
	}
	if f.sandbox {
		hd.Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'")
	}
	if etagMatches(r.Header.Get("If-None-Match"), f.etag) {
		w.WriteHeader(http.StatusNotModified)
		return true
	}
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(f.body)
	}
	return true
}
