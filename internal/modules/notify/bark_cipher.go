package notify

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
)

// Bark 推送加密方式。与 Bark 客户端「推送加密」设置一一对应：算法由密钥长度决定
// （16/24/32 字节分别为 AES-128/192/256），填充固定为 PKCS7（GCM 无需填充）。
const (
	BarkCipherCBC = "CBC"
	BarkCipherECB = "ECB"
	BarkCipherGCM = "GCM"
)

// barkIVAlphabet 是随机 IV 使用的字符集：Bark 把 iv 字段按字符串的字节解释，取可打印字符避免编码歧义。
const barkIVAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// validateBarkCipher 校验加密设置：未启用（模式为空）时不允许残留密钥，启用时模式与密钥长度必须有效。
func validateBarkCipher(mode, key string) error {
	if mode == "" {
		if key != "" {
			return errors.New("Bark 已填写加密密钥但未选择加密模式")
		}
		return nil
	}
	switch mode {
	case BarkCipherCBC, BarkCipherECB, BarkCipherGCM:
	default:
		return fmt.Errorf("Bark 加密模式无效: %s，可选 CBC、ECB、GCM", mode)
	}
	switch len([]byte(key)) {
	case 16, 24, 32:
		return nil
	case 0:
		return errors.New("Bark 启用加密需要填写加密密钥")
	}
	return errors.New("Bark 加密密钥长度须为 16、24 或 32 个字节（对应 AES-128、AES-192、AES-256）")
}

// randomBarkIV 生成 n 个字符的随机 IV。
func randomBarkIV(n int) (string, error) {
	out := make([]byte, n)
	max := big.NewInt(int64(len(barkIVAlphabet)))
	for i := range out {
		v, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = barkIVAlphabet[v.Int64()]
	}
	return string(out), nil
}

// encryptBark 用 Bark 约定加密推送内容：返回 Base64 密文与 iv（ECB 没有 iv，返回空串）。
// 密钥按字符串的字节直接使用；GCM 的密文末尾带 16 字节认证标签，iv 为 12 字符，CBC 的 iv 为 16 字符。
func encryptBark(mode, key string, plain []byte) (ciphertext, iv string, err error) {
	if err := validateBarkCipher(mode, key); err != nil {
		return "", "", err
	}
	if mode == "" {
		return "", "", errors.New("Bark 未启用加密")
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", "", err
	}
	var out []byte
	switch mode {
	case BarkCipherGCM:
		if iv, err = randomBarkIV(12); err != nil {
			return "", "", err
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil {
			return "", "", err
		}
		out = gcm.Seal(nil, []byte(iv), plain, nil)
	case BarkCipherCBC:
		if iv, err = randomBarkIV(aes.BlockSize); err != nil {
			return "", "", err
		}
		padded := pkcs7Pad(plain, aes.BlockSize)
		out = make([]byte, len(padded))
		cipher.NewCBCEncrypter(block, []byte(iv)).CryptBlocks(out, padded)
	case BarkCipherECB:
		padded := pkcs7Pad(plain, aes.BlockSize)
		out = make([]byte, len(padded))
		for i := 0; i < len(padded); i += aes.BlockSize {
			block.Encrypt(out[i:i+aes.BlockSize], padded[i:i+aes.BlockSize])
		}
	}
	return base64.StdEncoding.EncodeToString(out), iv, nil
}

func pkcs7Pad(b []byte, size int) []byte {
	n := size - len(b)%size
	out := make([]byte, len(b)+n)
	copy(out, b)
	for i := len(b); i < len(out); i++ {
		out[i] = byte(n)
	}
	return out
}

// barkPayload 返回要发送的请求体：未启用加密时为明文字段，启用后整条内容加密，
// 请求里只有 ciphertext 与 iv，标题与正文不会以明文经过中转服务。
func barkPayload(ch Channel, msg Message) (map[string]any, error) {
	plain := map[string]any{
		"title": msg.Title,
		"body":  msg.Text,
		"group": "Gately",
	}
	if ch.CipherMode == "" {
		return plain, nil
	}
	data, err := json.Marshal(plain)
	if err != nil {
		return nil, err
	}
	ct, iv, err := encryptBark(ch.CipherMode, ch.CipherKey, data)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"ciphertext": ct}
	if iv != "" {
		out["iv"] = iv
	}
	return out, nil
}
