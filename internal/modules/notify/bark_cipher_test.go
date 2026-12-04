package notify

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wangwanjie/gately/internal/config"
	"github.com/wangwanjie/gately/internal/logbuf"
	"github.com/wangwanjie/gately/internal/module"
)

// decryptBark 按 Bark 客户端的方式解密，作为 encryptBark 的独立对照。
func decryptBark(t *testing.T, mode, key, ciphertext, iv string) []byte {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		t.Fatalf("密文不是 Base64: %v", err)
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		t.Fatal(err)
	}
	unpad := func(b []byte) []byte {
		if len(b) == 0 || len(b)%aes.BlockSize != 0 {
			t.Fatalf("密文长度 %d 不是块大小的整数倍", len(b))
		}
		n := int(b[len(b)-1])
		if n < 1 || n > aes.BlockSize || n > len(b) {
			t.Fatalf("PKCS7 填充无效: %d", n)
		}
		return b[:len(b)-n]
	}
	switch mode {
	case BarkCipherGCM:
		if len(iv) != 12 {
			t.Fatalf("GCM 的 iv 应为 12 字符，实际 %q", iv)
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil {
			t.Fatal(err)
		}
		out, err := gcm.Open(nil, []byte(iv), raw, nil)
		if err != nil {
			t.Fatalf("GCM 解密失败: %v", err)
		}
		return out
	case BarkCipherCBC:
		if len(iv) != aes.BlockSize {
			t.Fatalf("CBC 的 iv 应为 16 字符，实际 %q", iv)
		}
		out := make([]byte, len(raw))
		cipher.NewCBCDecrypter(block, []byte(iv)).CryptBlocks(out, raw)
		return unpad(out)
	default:
		out := make([]byte, len(raw))
		for i := 0; i < len(raw); i += aes.BlockSize {
			block.Decrypt(out[i:i+aes.BlockSize], raw[i:i+aes.BlockSize])
		}
		return unpad(out)
	}
}

// 三种模式、三种密钥长度加密后都能被独立实现解开，IV 每次不同。
func TestEncryptBarkRoundTrip(t *testing.T) {
	plain := []byte(`{"title":"证书已续期","body":"example.com 有效期延长到 2027-03-01 😀","group":"Gately"}`)
	keys := map[string]string{
		"AES128": "0123456789abcdef",
		"AES192": "0123456789abcdef01234567",
		"AES256": "0123456789abcdef0123456789abcdef",
	}
	for _, mode := range []string{BarkCipherCBC, BarkCipherECB, BarkCipherGCM} {
		for name, key := range keys {
			ct, iv, err := encryptBark(mode, key, plain)
			if err != nil {
				t.Fatalf("%s %s: %v", mode, name, err)
			}
			if mode == BarkCipherECB && iv != "" {
				t.Fatalf("ECB 不应有 iv: %q", iv)
			}
			if got := decryptBark(t, mode, key, ct, iv); !bytes.Equal(got, plain) {
				t.Fatalf("%s %s 解密结果不符: %s", mode, name, got)
			}
			if mode != BarkCipherECB {
				ct2, iv2, _ := encryptBark(mode, key, plain)
				if iv == iv2 || ct == ct2 {
					t.Fatalf("%s %s 两次加密的 iv 与密文应不同", mode, name)
				}
			}
		}
	}
}

// 与 FIPS-197 附录 C.1 的 AES-128 标准向量对照：ECB 第一块密文必须一致。
func TestEncryptBarkKnownVector(t *testing.T) {
	key, _ := hex.DecodeString("000102030405060708090a0b0c0d0e0f")
	plain, _ := hex.DecodeString("00112233445566778899aabbccddeeff")
	ct, _, err := encryptBark(BarkCipherECB, string(key), plain)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := base64.StdEncoding.DecodeString(ct)
	if len(raw) != 32 || hex.EncodeToString(raw[:16]) != "69c4e0d86a7b0430d8cdb78070b4c55a" {
		t.Fatalf("ECB 结果与标准向量不符: %x", raw)
	}
	// 明文恰为一个块时 PKCS7 追加完整的一块填充
	if got := decryptBark(t, BarkCipherECB, string(key), ct, ""); !bytes.Equal(got, plain) {
		t.Fatalf("解密结果不符: %x", got)
	}
}

func TestValidateBarkCipher(t *testing.T) {
	cases := []struct {
		name      string
		mode, key string
		ok        bool
	}{
		{"不加密", "", "", true},
		{"关闭后残留密钥", "", "0123456789abcdef", false},
		{"CBC 128", "CBC", "0123456789abcdef", true},
		{"GCM 256", "GCM", strings.Repeat("k", 32), true},
		{"ECB 192", "ECB", strings.Repeat("k", 24), true},
		{"未知模式", "CTR", "0123456789abcdef", false},
		{"小写模式不接受", "cbc", "0123456789abcdef", false},
		{"缺密钥", "GCM", "", false},
		{"密钥 15 字节", "CBC", strings.Repeat("k", 15), false},
		{"密钥 20 字节", "CBC", strings.Repeat("k", 20), false},
		{"密钥 33 字节", "CBC", strings.Repeat("k", 33), false},
		// 按字节计算：5 个汉字是 15 字节，6 个是 18 字节，都不合法；4 个汉字加 4 个字母是 16 字节
		{"汉字密钥按字节计", "CBC", "密密密密abcd", true},
		{"汉字 6 个 18 字节", "CBC", "密密密密密密", false},
	}
	for _, c := range cases {
		if err := validateBarkCipher(c.mode, c.key); (err == nil) != c.ok {
			t.Errorf("%s: err=%v", c.name, err)
		}
	}
}

// 渠道校验：模式大小写规范化；非 Bark 渠道不保留加密设置。
func TestBarkChannelValidate(t *testing.T) {
	ch := Channel{Name: "b", Kind: KindBark, Secret: "devkey", CipherMode: " gcm ", CipherKey: "0123456789abcdef"}
	if err := ch.Validate(); err != nil || ch.CipherMode != "GCM" {
		t.Fatalf("模式应规范化为 GCM: %v %q", err, ch.CipherMode)
	}
	bad := Channel{Name: "b", Kind: KindBark, Secret: "devkey", CipherMode: "GCM", CipherKey: "short"}
	if err := bad.Validate(); err == nil {
		t.Fatal("密钥长度不对应被拒绝")
	}
	other := Channel{Name: "n", Kind: KindNtfy, Target: "t", CipherMode: "GCM", CipherKey: "0123456789abcdef"}
	if err := other.Validate(); err != nil || other.CipherMode != "" || other.CipherKey != "" {
		t.Fatalf("非 Bark 渠道应清除加密设置: %v %+v", err, other)
	}
}

// 启用加密后请求里只有 ciphertext 与 iv，标题、正文与分组不以明文出现；服务端能解出完整内容。
func TestBarkSendEncrypted(t *testing.T) {
	const key = "0123456789abcdef0123456789abcdef"
	for _, mode := range []string{BarkCipherCBC, BarkCipherECB, BarkCipherGCM} {
		var path string
		var raw []byte
		var body map[string]string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path = r.URL.Path
			raw, _ = io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &body)
			_, _ = w.Write([]byte(`{"code":200,"message":"success"}`))
		}))
		ch := Channel{Kind: KindBark, URL: srv.URL, Secret: "devkey", CipherMode: mode, CipherKey: key}
		err := send(context.Background(), ch, testMsg())
		srv.Close()
		if err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		if path != "/devkey" {
			t.Fatalf("%s: 路径应带设备 Key: %s", mode, path)
		}
		if strings.Contains(string(raw), "解析已更新") || strings.Contains(string(raw), "1.2.3.4") || strings.Contains(string(raw), "Gately") {
			t.Fatalf("%s: 请求体不应含明文: %s", mode, raw)
		}
		if _, hasIV := body["iv"]; hasIV != (mode != BarkCipherECB) {
			t.Fatalf("%s: iv 字段不符: %v", mode, body)
		}
		var got map[string]string
		if err := json.Unmarshal(decryptBark(t, mode, key, body["ciphertext"], body["iv"]), &got); err != nil {
			t.Fatalf("%s: 解密内容不是 JSON: %v", mode, err)
		}
		if got["title"] != testMsg().Title || !strings.Contains(got["body"], "1.2.3.4") || got["group"] != "Gately" {
			t.Fatalf("%s: 解密内容不符: %v", mode, got)
		}
	}
}

// 未启用加密时保持原有的明文请求。
func TestBarkSendPlain(t *testing.T) {
	var body map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &body)
		_, _ = w.Write([]byte(`{"code":200}`))
	}))
	defer srv.Close()
	if err := send(context.Background(), Channel{Kind: KindBark, URL: srv.URL, Secret: "k"}, testMsg()); err != nil {
		t.Fatal(err)
	}
	if body["title"] != testMsg().Title || body["group"] != "Gately" || body["ciphertext"] != "" {
		t.Fatalf("明文请求不符: %v", body)
	}
}

// 配置被手工改坏（密钥长度不对）时发送失败并给出原因，不会发出明文。
func TestBarkSendBadCipherNeverFallsBackToPlain(t *testing.T) {
	hit := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit = true }))
	defer srv.Close()
	ch := Channel{Kind: KindBark, URL: srv.URL, Secret: "k", CipherMode: "GCM", CipherKey: "short"}
	if err := send(context.Background(), ch, testMsg()); err == nil {
		t.Fatal("密钥无效应发送失败")
	}
	if hit {
		t.Fatal("加密失败时不应回落为明文发送")
	}
}

// 加密密钥与设备 Key 一样：列表只返回 hasCipherKey，查看明文接口返回；修改时留空保持原值，
// 关闭加密后清除密钥；复制沿用占位符、留空不带密钥。
func TestBarkCipherKeyAPI(t *testing.T) {
	st, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m := New()
	if err := m.Init(module.Env{Store: st, Logs: logbuf.New(100, log.New(io.Discard, "", 0))}); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	m.Routes(testRouter{mux})
	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w
	}
	const key = "0123456789abcdef"
	w := do("POST", "/channels", `{"name":"bark","kind":"bark","secret":"devkey","cipherMode":"GCM","cipherKey":"`+key+`"}`)
	if w.Code != 200 || strings.Contains(w.Body.String(), key) || strings.Contains(w.Body.String(), "devkey") {
		t.Fatalf("新增失败或响应含密钥: %d %s", w.Code, w.Body.String())
	}
	m.mu.Lock()
	id := m.cfg.Channels[0].Key
	m.mu.Unlock()

	w = do("GET", "/channels", "")
	if strings.Contains(w.Body.String(), key) || !strings.Contains(w.Body.String(), `"hasCipherKey":true`) || !strings.Contains(w.Body.String(), `"cipherMode":"GCM"`) {
		t.Fatalf("列表只应返回 hasCipherKey: %s", w.Body.String())
	}
	w = do("GET", "/channels/"+id+"/secrets", "")
	if !strings.Contains(w.Body.String(), `"cipherKey":"`+key+`"`) || !strings.Contains(w.Body.String(), `"secret":"devkey"`) {
		t.Fatalf("查看明文应返回加密密钥: %s", w.Body.String())
	}

	// 改模式、密钥留空：沿用原密钥
	if w = do("PUT", "/channels/"+id, `{"name":"bark","kind":"bark","secret":"","cipherMode":"CBC","cipherKey":""}`); w.Code != 200 {
		t.Fatalf("修改失败: %d %s", w.Code, w.Body.String())
	}
	m.mu.Lock()
	got := m.cfg.Channels[0]
	m.mu.Unlock()
	if got.CipherMode != "CBC" || got.CipherKey != key || got.Secret != "devkey" {
		t.Fatalf("留空应保持原密钥: %+v", got)
	}

	// 复制：占位符沿用模板的加密密钥；留空表示副本没有密钥，此时模式也要留空才合法
	if w = do("POST", "/channels/"+id+"/copy", `{"name":"copy1","kind":"bark","secret":"********","cipherMode":"GCM","cipherKey":"********"}`); w.Code != 200 || strings.Contains(w.Body.String(), key) {
		t.Fatalf("复制失败或响应含密钥: %d %s", w.Code, w.Body.String())
	}
	if w = do("POST", "/channels/"+id+"/copy", `{"name":"copy2","kind":"bark","secret":"********","cipherMode":"GCM","cipherKey":""}`); w.Code == 200 {
		t.Fatal("复制时留空密钥却保留加密模式应被拒绝")
	}
	m.mu.Lock()
	byName := map[string]Channel{}
	for _, c := range m.cfg.Channels {
		byName[c.Name] = c
	}
	m.mu.Unlock()
	if byName["copy1"].CipherKey != key || byName["copy1"].CipherMode != "GCM" {
		t.Fatalf("副本应沿用模板的加密密钥: %+v", byName["copy1"])
	}

	// 模式只有空白也算关闭加密：密钥不沿用，保存成功而不是报“已填写密钥但未选择模式”
	if w = do("PUT", "/channels/"+id, `{"name":"bark","kind":"bark","secret":"","cipherMode":" ","cipherKey":""}`); w.Code != 200 {
		t.Fatalf("空白模式应按关闭加密保存: %d %s", w.Code, w.Body.String())
	}
	m.mu.Lock()
	got = m.cfg.Channels[0]
	m.mu.Unlock()
	if got.CipherMode != "" || got.CipherKey != "" {
		t.Fatalf("空白模式应清除密钥: %+v", got)
	}
	// 重新开启加密以便下面验证关闭
	if w = do("PUT", "/channels/"+id, `{"name":"bark","kind":"bark","secret":"","cipherMode":"CBC","cipherKey":"`+key+`"}`); w.Code != 200 {
		t.Fatalf("重新开启加密失败: %d %s", w.Code, w.Body.String())
	}

	// 关闭加密：模式留空，密钥不再保留
	if w = do("PUT", "/channels/"+id, `{"name":"bark","kind":"bark","secret":"","cipherMode":"","cipherKey":""}`); w.Code != 200 {
		t.Fatalf("关闭加密失败: %d %s", w.Code, w.Body.String())
	}
	m.mu.Lock()
	got = m.cfg.Channels[0]
	m.mu.Unlock()
	if got.CipherMode != "" || got.CipherKey != "" || got.Secret != "devkey" {
		t.Fatalf("关闭加密后应清除密钥: %+v", got)
	}
	if w = do("GET", "/channels", ""); strings.Contains(w.Body.String(), `"cipherMode":"CBC"`) {
		t.Fatalf("关闭后列表仍显示加密模式: %s", w.Body.String())
	}
}

// 发送失败的错误信息里不会带出加密密钥。
func TestRedactSecretErrCipherKey(t *testing.T) {
	ch := Channel{Kind: KindBark, Secret: "devkey", CipherKey: "0123456789abcdef"}
	err := redactSecretErr(ch, io.ErrUnexpectedEOF)
	if err != io.ErrUnexpectedEOF {
		t.Fatalf("无密钥内容时应原样返回: %v", err)
	}
	out := redactSecretErr(ch, &testErr{"bad key 0123456789abcdef for devkey"})
	if strings.Contains(out.Error(), "0123456789abcdef") || strings.Contains(out.Error(), "devkey") {
		t.Fatalf("错误信息泄露了密钥: %v", out)
	}
	// 只有加密密钥、没有设备 Key 的配置也要脱敏
	only := redactSecretErr(Channel{CipherKey: "0123456789abcdef"}, &testErr{"x 0123456789abcdef"})
	if strings.Contains(only.Error(), "0123456789abcdef") {
		t.Fatalf("错误信息泄露了加密密钥: %v", only)
	}
}

type testErr struct{ s string }

func (e *testErr) Error() string { return e.s }
