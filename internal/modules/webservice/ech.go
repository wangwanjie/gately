package webservice

import (
	"crypto/ecdh"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/cryptobyte"

	"github.com/wangwanjie/gately/internal/applyhold"
	"github.com/wangwanjie/gately/internal/httpx"
)

// ECH（Encrypted Client Hello，RFC 9849）让访客把真实的 SNI 加密在 ClientHello 里，
// 网络上只能看到外层的公开域名（public_name）。服务端为每个监听器生成一对 X25519 密钥与对应的 ECHConfig，
// 管理员把 ECHConfigList 发布到站点域名的 HTTPS 记录（ech=...）中，支持 ECH 的浏览器据此加密 SNI。

const (
	echConfigVersion = 0xfe0d // ECHConfig 的版本号，同时也是 TLS 扩展号
	echKEMX25519     = 0x0020 // DHKEM(X25519, HKDF-SHA256)
	echKDFSHA256     = 0x0001 // HKDF-SHA256
	echAEADAES128    = 0x0001 // AES-128-GCM
	echAEADChaCha    = 0x0003 // ChaCha20Poly1305
	// echMaxNameLength 为客户端内层 SNI 的填充长度（ECHConfig 的 maximum_name_length），
	// 内层域名不超过它时外层密文长度相同，网络上无法凭长度猜出域名
	echMaxNameLength = 64
	// echMaxKeys 为每个监听器保留的密钥数：当前密钥与上一把（轮换后尚缓存着旧配置的客户端仍能解密）
	echMaxKeys = 2
)

// ECHSettings 是监听器的 ECH 设置。
type ECHSettings struct {
	// Enable 开启后监听器接受 ECH 握手，并生成密钥与 ECHConfigList
	Enable bool `json:"enable"`
	// PublicName 为外层 ClientHello 的公开域名（ECHConfig 的 public_name）：
	// ECH 被拒绝（客户端配置过期、解密失败）时服务端以它的证书完成握手并下发新配置，所以证书模块里需要有覆盖它的证书
	PublicName string `json:"publicName"`
	// Keys 由服务端维护，Keys[0] 为当前密钥，其余为轮换前的旧密钥；接口提交的值被忽略，视图中不含私钥
	Keys []ECHKey `json:"keys,omitempty"`
	// ConfigList 为当前密钥对应的 base64 ECHConfigList，仅在视图中输出，保存时清除
	ConfigList string `json:"configList,omitempty"`
	// fresh 标记复制出的新监听：不沿用模板的密钥
	fresh bool
}

// ECHKey 是一对 ECH 密钥。
type ECHKey struct {
	ID         uint8  `json:"id"`
	PublicName string `json:"publicName"`
	// Config 为 base64 的 ECHConfig（公开信息）
	Config string `json:"config"`
	// PrivateKey 为 base64 的 X25519 私钥，不经接口输出
	PrivateKey string `json:"privateKey,omitempty"`
	Created    string `json:"created"`
}

// newECHKey 生成一对新密钥，config_id 避开已有密钥。
func newECHKey(publicName string, used []ECHKey) (ECHKey, error) {
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return ECHKey{}, err
	}
	var id uint8
	for tries := 0; ; tries++ {
		var b [1]byte
		if _, err := rand.Read(b[:]); err != nil {
			return ECHKey{}, err
		}
		id = b[0]
		clash := false
		for _, k := range used {
			if k.ID == id {
				clash = true
			}
		}
		if !clash {
			break
		}
		if tries > 64 {
			return ECHKey{}, errors.New("无法分配 ECH 配置编号")
		}
	}
	cfg, err := marshalECHConfig(id, priv.PublicKey().Bytes(), publicName)
	if err != nil {
		return ECHKey{}, err
	}
	return ECHKey{
		ID:         id,
		PublicName: publicName,
		Config:     base64.StdEncoding.EncodeToString(cfg),
		PrivateKey: base64.StdEncoding.EncodeToString(priv.Bytes()),
		Created:    time.Now().Format(time.RFC3339),
	}, nil
}

// marshalECHConfig 按 RFC 9849 序列化一个 ECHConfig。
func marshalECHConfig(id uint8, pub []byte, publicName string) ([]byte, error) {
	var b cryptobyte.Builder
	b.AddUint16(echConfigVersion)
	b.AddUint16LengthPrefixed(func(c *cryptobyte.Builder) {
		c.AddUint8(id)
		c.AddUint16(echKEMX25519)
		c.AddUint16LengthPrefixed(func(k *cryptobyte.Builder) { k.AddBytes(pub) })
		c.AddUint16LengthPrefixed(func(s *cryptobyte.Builder) {
			for _, aead := range []uint16{echAEADAES128, echAEADChaCha} {
				s.AddUint16(echKDFSHA256)
				s.AddUint16(aead)
			}
		})
		c.AddUint8(echMaxNameLength)
		c.AddUint8LengthPrefixed(func(n *cryptobyte.Builder) { n.AddBytes([]byte(publicName)) })
		c.AddUint16LengthPrefixed(func(*cryptobyte.Builder) {}) // 无扩展
	})
	return b.Bytes()
}

// echConfigListOf 把单个 ECHConfig 包成 ECHConfigList。
func echConfigListOf(cfg []byte) []byte {
	var b cryptobyte.Builder
	b.AddUint16LengthPrefixed(func(l *cryptobyte.Builder) { l.AddBytes(cfg) })
	out, _ := b.Bytes()
	return out
}

// configListB64 返回当前密钥的 base64 ECHConfigList，没有密钥时为空。
func (e ECHSettings) configListB64() string {
	if !e.Enable || len(e.Keys) == 0 {
		return ""
	}
	cfg, err := base64.StdEncoding.DecodeString(e.Keys[0].Config)
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(echConfigListOf(cfg))
}

// tlsKeys 转为 crypto/tls 的服务端 ECH 密钥：只有当前密钥作为重试配置下发。
func (e ECHSettings) tlsKeys() ([]tls.EncryptedClientHelloKey, error) {
	out := []tls.EncryptedClientHelloKey{}
	if !e.Enable {
		return out, nil
	}
	for i, k := range e.Keys {
		cfg, err := base64.StdEncoding.DecodeString(k.Config)
		if err != nil {
			return nil, fmt.Errorf("ECH 配置 %d 无法解码: %w", k.ID, err)
		}
		priv, err := base64.StdEncoding.DecodeString(k.PrivateKey)
		if err != nil {
			return nil, fmt.Errorf("ECH 私钥 %d 无法解码: %w", k.ID, err)
		}
		out = append(out, tls.EncryptedClientHelloKey{Config: cfg, PrivateKey: priv, SendAsRetry: i == 0})
	}
	return out, nil
}

// validateECHPublicName 检查公开域名：小写 DNS 名称，至少两段，不是 IP 地址。
func validateECHPublicName(name string) error {
	if name == "" {
		return errors.New("ECH 公开域名不能为空")
	}
	if len(name) > 253 {
		return errors.New("ECH 公开域名过长")
	}
	if net.ParseIP(name) != nil {
		return errors.New("ECH 公开域名必须是域名，不能是 IP 地址")
	}
	labels := strings.Split(name, ".")
	if len(labels) < 2 {
		return errors.New("ECH 公开域名需要是完整域名，例如 public.example.com")
	}
	for _, l := range labels {
		if l == "" || len(l) > 63 || l[0] == '-' || l[len(l)-1] == '-' {
			return fmt.Errorf("ECH 公开域名 %q 格式不正确", name)
		}
		for _, c := range l {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return fmt.Errorf("ECH 公开域名 %q 只能包含小写字母、数字、连字符和点", name)
			}
		}
	}
	return nil
}

// echOf 返回监听器的 ECH 设置，未设置时为零值。
func (l *Listener) echOf() ECHSettings {
	if l.ECH == nil {
		return ECHSettings{}
	}
	return *l.ECH
}

// prepareECH 在保存监听器时整理 ECH 设置：密钥只由服务端维护（沿用 old 的密钥，忽略提交的值），
// 开启后缺密钥或公开域名变化时生成新密钥并保留上一把，关闭时丢弃全部密钥。
// 请求中没有 ech 字段时整体沿用 old 的设置。结果总是新的 ECHSettings 值，不与 old 共用指针。
func prepareECH(old *Listener, l *Listener) error {
	var oldKeys []ECHKey
	if old != nil && old.ECH != nil {
		oldKeys = old.ECH.Keys
	}
	if l.ECH == nil {
		if old == nil || old.ECH == nil {
			return nil
		}
		l.ECH = &ECHSettings{Enable: old.ECH.Enable, PublicName: old.ECH.PublicName}
	}
	e := ECHSettings{Enable: l.ECH.Enable, PublicName: strings.ToLower(strings.TrimSpace(l.ECH.PublicName))}
	keys := append([]ECHKey(nil), oldKeys...)
	if l.ECH.fresh {
		keys = nil
	}
	l.ECH = &e
	// 关闭 HTTPS 时 ECH 随之关闭并丢弃密钥：界面上关掉 HTTPS 后 ECH 区域隐藏，不应因此无法保存
	if !l.TLS {
		e.Enable = false
	}
	if !e.Enable {
		return nil
	}
	if err := validateECHPublicName(e.PublicName); err != nil {
		return err
	}
	if len(keys) == 0 || keys[0].PublicName != e.PublicName {
		k, err := newECHKey(e.PublicName, keys)
		if err != nil {
			return err
		}
		keys = append([]ECHKey{k}, keys...)
	}
	if len(keys) > echMaxKeys {
		keys = keys[:echMaxKeys]
	}
	e.Keys = keys
	return nil
}

// rotateECH 生成新的当前密钥，原当前密钥降为旧密钥继续接受解密，更早的旧密钥丢弃。
func rotateECH(l *Listener) error {
	cur := l.echOf()
	if !cur.Enable || len(cur.Keys) == 0 {
		return errors.New("该监听器未开启 ECH")
	}
	k, err := newECHKey(cur.PublicName, cur.Keys)
	if err != nil {
		return err
	}
	keys := append([]ECHKey{k}, cur.Keys...)
	if len(keys) > echMaxKeys {
		keys = keys[:echMaxKeys]
	}
	cur.Keys = keys
	l.ECH = &cur
	return nil
}

// maskECH 返回不含私钥、带当前 ECHConfigList 的副本，供接口输出。
func maskECH(l Listener) Listener {
	e := l.echOf()
	if len(e.Keys) > 0 {
		keys := make([]ECHKey, len(e.Keys))
		for i, k := range e.Keys {
			k.PrivateKey = ""
			keys[i] = k
		}
		e.Keys = keys
	}
	e.ConfigList = e.configListB64()
	l.ECH = &e
	return l
}

// setECH 更新运行中监听器使用的 ECH 密钥，握手时即时生效，不需要重启监听。
func (l *listenerRunner) setECH(e ECHSettings) {
	keys, err := e.tlsKeys()
	if err != nil {
		l.log.Errorf("ECH 密钥无效，已停用: %v", err)
		keys = []tls.EncryptedClientHelloKey{}
	}
	l.echKeys.Store(&keys)
}

// echKeysFor 供 tls.Config.GetEncryptedClientHelloKeys 使用，必须返回非 nil 切片。
func (l *listenerRunner) echKeysFor(*tls.ClientHelloInfo) ([]tls.EncryptedClientHelloKey, error) {
	if p := l.echKeys.Load(); p != nil {
		return *p, nil
	}
	return []tls.EncryptedClientHelloKey{}, nil
}

// handleECHRotate 轮换指定监听器的 ECH 密钥：新密钥立即生效，旧密钥继续接受解密，
// 管理员随后把新的 ECHConfigList 更新到 HTTPS 记录即可。
func (m *Module) handleECHRotate(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	l := m.findListenerLocked(r.PathValue("key"))
	if l == nil {
		httpx.Error(w, http.StatusNotFound, "监听不存在")
		return
	}
	prev := l.ECH
	if err := rotateECH(l); err != nil {
		httpx.Error(w, http.StatusBadRequest, "%v", err)
		return
	}
	// 先确认新密钥可用再保存，失败时不返回新的配置列表，免得管理员发布一个服务端并未使用的配置
	keys, err := l.echOf().tlsKeys()
	if err != nil {
		l.ECH = prev
		httpx.Error(w, http.StatusInternalServerError, "%v", err)
		return
	}
	if err := m.saveLocked(); err != nil {
		l.ECH = prev
		httpx.Error(w, http.StatusInternalServerError, "保存失败: %v", err)
		return
	}
	// 运行中的监听只替换握手用的 ECH 密钥，不重建站点表：站点配置无法编译时整表重载会失败，新密钥就不会生效。
	// 批量修改期间按批量修改的规则暂缓生效，结束时随监听一起重载
	if r, ok := m.runners[l.Key]; ok && !applyhold.Active() {
		r.echKeys.Store(&keys)
	} else {
		m.restartLocked(l.Key)
	}
	httpx.OK(w, m.viewLocked(l))
}
