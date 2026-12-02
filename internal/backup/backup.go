// Package backup 负责配置备份的打包、加密、解析与保留策略，供手动导出、定时备份与恢复共用。
package backup

import (
	"archive/zip"
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"golang.org/x/crypto/scrypt"

	"github.com/wangwanjie/gately/internal/servername"
)

// 文件名约定
const (
	// NamePrefix 是备份文件名前缀，保留策略只处理带此前缀的文件
	NamePrefix = "gately-backup-"
	// ExtZip 是未加密备份的扩展名
	ExtZip = ".zip"
	// ExtEncrypted 是加密备份的扩展名
	ExtEncrypted = ".zip.enc"
)

// magic 标识加密备份，后接 16 字节盐、12 字节 nonce 与密文。
var magic = []byte("GATELYBK1")

const (
	saltLen  = 16
	nonceLen = 12
	// maxFileSize 限制单个配置文件解压后的大小
	maxFileSize = 32 << 20
	// maxTotalSize 限制全部配置文件解压后的总大小，maxFiles 限制文件数量，防止小体积压缩包解压后耗尽内存
	maxTotalSize = 128 << 20
	maxFiles     = 256
)

// ErrPasswordRequired 表示备份已加密但未提供口令。
var ErrPasswordRequired = errors.New("备份已加密，需要提供备份口令")

// ErrBadPassword 表示口令错误或备份已损坏。
var ErrBadPassword = errors.New("备份口令错误或文件已损坏")

// stampLayout 是文件名中的时间戳格式，固定 15 个字符。
const stampLayout = "20060102-150405"

// maxLabelLen 限制服务器标识的长度，避免文件名过长。
const maxLabelLen = 48

// Name 生成备份文件名。label 为服务器标识（见 SanitizeLabel），非空时写在时间戳之前，
// 多台服务器备份到同一个目录或邮箱时可从文件名区分来源。
func Name(label string, now time.Time, encrypted bool) string {
	ext := ExtZip
	if encrypted {
		ext = ExtEncrypted
	}
	if label == "" {
		return NamePrefix + now.Format(stampLayout) + ext
	}
	return NamePrefix + label + "-" + now.Format(stampLayout) + ext
}

// SanitizeLabel 把主机名、域名或 IP（可带端口）规范为可用于文件名的服务器标识：
// 去掉端口，只保留字母、数字、点和连字符，其余字符（如 IPv6 的冒号）替换为连字符，统一小写。
// 无法得到有效标识时返回空串。
func SanitizeLabel(host string) string {
	host = strings.TrimSpace(host)
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	var b strings.Builder
	for _, r := range strings.ToLower(host) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '.':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-.")
	if len(out) > maxLabelLen {
		out = strings.Trim(out[:maxLabelLen], "-.")
	}
	return out
}

// ServerLabel 返回当前服务器写入备份文件名的标识：取全局服务器名称并按 SanitizeLabel 规范，
// 名称全是中文等无法写入文件名的字符时回退到系统主机名。
func ServerLabel() string {
	if l := SanitizeLabel(servername.Get()); l != "" {
		return l
	}
	return SanitizeLabel(servername.Hostname())
}

// IsBackupName 判断文件名是否为本包生成的备份。
func IsBackupName(name string) bool {
	return strings.HasPrefix(name, NamePrefix) && (strings.HasSuffix(name, ExtZip) || strings.HasSuffix(name, ExtEncrypted))
}

// StampOf 取出备份文件名中的时间戳，供跨服务器标识排序；格式不符时返回整个文件名。
func StampOf(name string) string {
	base := strings.TrimSuffix(strings.TrimSuffix(name, ExtEncrypted), ExtZip)
	if len(base) >= len(stampLayout) {
		return base[len(base)-len(stampLayout):]
	}
	return base
}

// IsOwnName 判断文件名是否为服务器标识 label 生成的备份：前缀后恰好是时间戳加扩展名。
// label 为空时只匹配没有标识的旧命名。
func IsOwnName(name, label string) bool {
	if !IsBackupName(name) {
		return false
	}
	rest := strings.TrimPrefix(name, NamePrefix)
	if label != "" {
		if !strings.HasPrefix(rest, label+"-") {
			return false
		}
		rest = strings.TrimPrefix(rest, label+"-")
	}
	ext := ExtZip
	if strings.HasSuffix(rest, ExtEncrypted) {
		ext = ExtEncrypted
	}
	return len(rest) == len(stampLayout)+len(ext) && strings.HasSuffix(rest, ext)
}

// Collect 读取配置目录下全部 *.json。
func Collect(dir string) (map[string][]byte, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	out := make(map[string][]byte, len(paths))
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("读取 %s 失败: %w", filepath.Base(p), err)
		}
		out[filepath.Base(p)] = data
	}
	return out, nil
}

// Zip 把文件集合打包为 zip，文件按名称排序以保证输出稳定。
func Zip(files map[string][]byte, now time.Time) ([]byte, error) {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range names {
		fw, err := zw.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Deflate, Modified: now})
		if err != nil {
			return nil, err
		}
		if _, err := fw.Write(files[n]); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Build 打包配置目录。password 非空时加密输出。
func Build(dir, password string, now time.Time) ([]byte, error) {
	files, err := Collect(dir)
	if err != nil {
		return nil, err
	}
	data, err := Zip(files, now)
	if err != nil {
		return nil, err
	}
	if password == "" {
		return data, nil
	}
	return Encrypt(data, password)
}

func deriveKey(password string, salt []byte) ([]byte, error) {
	return scrypt.Key([]byte(password), salt, 1<<15, 8, 1, 32)
}

// IsEncrypted 判断数据是否为加密备份。
func IsEncrypted(data []byte) bool {
	return bytes.HasPrefix(data, magic)
}

// Encrypt 用口令以 scrypt + AES-256-GCM 加密。
func Encrypt(data []byte, password string) ([]byte, error) {
	salt := make([]byte, saltLen)
	nonce := make([]byte, nonceLen)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	key, err := deriveKey(password, salt)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(magic)+saltLen+nonceLen+len(data)+gcm.Overhead())
	out = append(out, magic...)
	out = append(out, salt...)
	out = append(out, nonce...)
	return gcm.Seal(out, nonce, data, magic), nil
}

// Decrypt 解密 Encrypt 的输出。
func Decrypt(data []byte, password string) ([]byte, error) {
	if !IsEncrypted(data) {
		return data, nil
	}
	if password == "" {
		return nil, ErrPasswordRequired
	}
	if len(data) < len(magic)+saltLen+nonceLen {
		return nil, ErrBadPassword
	}
	rest := data[len(magic):]
	salt, rest := rest[:saltLen], rest[saltLen:]
	nonce, sealed := rest[:nonceLen], rest[nonceLen:]
	key, err := deriveKey(password, salt)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain, err := gcm.Open(nil, nonce, sealed, magic)
	if err != nil {
		return nil, ErrBadPassword
	}
	return plain, nil
}

// Parse 解析备份（自动识别是否加密），返回其中的配置文件。
// 只接受位于 zip 根目录、非隐藏的 *.json，且内容必须是合法 JSON。
func Parse(data []byte, password string) (map[string][]byte, error) {
	data, err := Decrypt(data, password)
	if err != nil {
		return nil, err
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, errors.New("不是有效的 zip 文件")
	}
	out := map[string][]byte{}
	total := 0
	for _, f := range zr.File {
		name := path.Base(f.Name)
		if f.FileInfo().IsDir() || !strings.HasSuffix(name, ".json") || strings.HasPrefix(name, ".") || name != f.Name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(io.LimitReader(rc, maxFileSize))
		rc.Close()
		if err != nil || !json.Valid(b) {
			return nil, fmt.Errorf("%s 不是有效的 JSON", name)
		}
		if total += len(b); total > maxTotalSize || len(out) >= maxFiles {
			return nil, errors.New("备份解压后过大")
		}
		out[name] = b
	}
	return out, nil
}

// Pick 返回 names 中应被删除的旧备份：只统计备份文件，按时间倒序保留 keep 个。
// keep 小于 1 时不删除任何文件。用于只存放本机备份的目录（服务器标识可能变化，所以不按标识过滤）。
func Pick(names []string, keep int) []string {
	return pick(names, keep, IsBackupName)
}

// PickOwn 与 Pick 相同，但只统计服务器标识为 labels 之一的备份，用于多台服务器共用的目录，
// 避免清理掉其他服务器的备份。labels 为本服务器当前与以往用过的标识（服务器名或容器主机名变化后，
// 旧标识的备份仍按同一保留份数清理）。
func PickOwn(names []string, keep int, labels ...string) []string {
	return pick(names, keep, func(n string) bool {
		for _, l := range labels {
			if IsOwnName(n, l) {
				return true
			}
		}
		return false
	})
}

func pick(names []string, keep int, own func(string) bool) []string {
	if keep < 1 {
		return nil
	}
	var mine []string
	for _, n := range names {
		if own(n) {
			mine = append(mine, n)
		}
	}
	sort.Slice(mine, func(i, j int) bool {
		a, b := StampOf(mine[i]), StampOf(mine[j])
		if a != b {
			return a > b
		}
		return mine[i] > mine[j]
	})
	if len(mine) <= keep {
		return nil
	}
	return mine[keep:]
}
