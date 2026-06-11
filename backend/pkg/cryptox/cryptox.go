// Package cryptox 提供对称加密原语，阶段 7-4 用于落库敏感字段。
//
// 设计目标：
//   - 对称 AES-GCM（带 nonce），标准 12-byte nonce 每次随机，密文前缀带 nonce
//   - 32 字节 key（256-bit AES）— 业务方负责从 secret/config 注入；key 为空时
//     整个 Box 退化为"no-op"（dev/test 友好；prod 必须注入）
//   - 密文是 base64 字符串，可直接存 VARCHAR
//   - 任何错误都包装为 ErrCryptox，调用方用 errors.Is 区分
//
// 用法：
//
//	box := cryptox.New(cryptox.KeyFromString("base64-encoded-32-bytes"))
//	cipher, _ := box.Encrypt("13800001111")
//	plain, _ := box.Decrypt(cipher)
//
// 落库建议（user.mobile 字段示例）：
//   - 写：repo.Create → encrypt 后入库
//   - 读：repo.GetByID → decrypt 后吐给 biz 层
//   - 加索引的字段不加密（mobile 想 LIKE 模糊查就别加密；这里 mobile 加密
//     后既不索引也不模糊查，只在订单页显示脱敏中间四位）
package cryptox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

// ErrCryptox 包级错误；errors.Is(err, ErrCryptox) 判定是否本包错误。
var ErrCryptox = errors.New("cryptox: failure")

// ErrEmptyKey 表示配置里没注入 key，Box 处于 no-op 模式。
var ErrEmptyKey = errors.New("cryptox: empty key (no-op)")

// Box 是核心句柄；key 为空时 Encrypt/Decrypt 返回 ErrEmptyKey。
type Box struct {
	gcm cipher.AEAD
}

// New 构造 Box；key 长度必须 16/24/32（对应 AES-128/192/256）。
func New(key []byte) (*Box, error) {
	if len(key) == 0 {
		return &Box{}, nil // no-op mode
	}
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return nil, fmt.Errorf("%w: invalid key size %d (want 16/24/32)", ErrCryptox, len(key))
	}
	c, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCryptox, err)
	}
	g, err := cipher.NewGCM(c)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCryptox, err)
	}
	return &Box{gcm: g}, nil
}

// KeyFromString 接受 base64 或裸 hex，解析出 key；空串返回 nil（no-op）。
func KeyFromString(s string) []byte {
	if s == "" {
		return nil
	}
	// 先试 base64
	if k, err := base64.StdEncoding.DecodeString(s); err == nil && (len(k) == 16 || len(k) == 24 || len(k) == 32) {
		return k
	}
	// 再试 hex
	if k, err := decodeHex(s); err == nil && (len(k) == 16 || len(k) == 24 || len(k) == 32) {
		return k
	}
	// 兜底：把原文当 raw key
	if len(s) == 16 || len(s) == 24 || len(s) == 32 {
		return []byte(s)
	}
	return nil
}

func decodeHex(s string) ([]byte, error) {
	if len(s)%2 != 0 {
		return nil, errors.New("odd length")
	}
	out := make([]byte, len(s)/2)
	for i := 0; i < len(s); i += 2 {
		hi, ok := hexVal(s[i])
		if !ok {
			return nil, errors.New("bad hex")
		}
		lo, ok := hexVal(s[i+1])
		if !ok {
			return nil, errors.New("bad hex")
		}
		out[i/2] = hi<<4 | lo
	}
	return out, nil
}

func hexVal(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// Encrypt 加密 plaintext；返回 base64(nonce || ciphertext)。
//
// no-op 模式（无 key）下返回 ErrEmptyKey；调用方需要决定是否降级。
func (b *Box) Encrypt(plaintext string) (string, error) {
	if b == nil || b.gcm == nil {
		return "", ErrEmptyKey
	}
	nonce := make([]byte, b.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("%w: nonce: %v", ErrCryptox, err)
	}
	ct := b.gcm.Seal(nil, nonce, []byte(plaintext), nil)
	out := make([]byte, 0, len(nonce)+len(ct))
	out = append(out, nonce...)
	out = append(out, ct...)
	return base64.StdEncoding.EncodeToString(out), nil
}

// Decrypt 解密 base64(nonce || ciphertext)；解密失败（含认证失败）返 ErrCryptox。
func (b *Box) Decrypt(ciphertext string) (string, error) {
	if b == nil || b.gcm == nil {
		return "", ErrEmptyKey
	}
	raw, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("%w: b64: %v", ErrCryptox, err)
	}
	ns := b.gcm.NonceSize()
	if len(raw) < ns {
		return "", fmt.Errorf("%w: too short", ErrCryptox)
	}
	nonce, ct := raw[:ns], raw[ns:]
	pt, err := b.gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", fmt.Errorf("%w: open: %v", ErrCryptox, err)
	}
	return string(pt), nil
}

// EncryptOrNoop 加密失败或 no-op 时返回 plaintext（透明降级）。
//
// 用在"数据明文也能跑"的场景（比如 dev 库没配 key）。prod 应直接用 Encrypt。
func (b *Box) EncryptOrNoop(plaintext string) string {
	if b == nil || b.gcm == nil {
		return plaintext
	}
	out, err := b.Encrypt(plaintext)
	if err != nil {
		return plaintext
	}
	return out
}

// DecryptOrNoop 解密失败时返回 ciphertext（透明降级）。
//
// 用在"读出时已经可能是明文（dev）或旧数据（明文入库）"的场景。
func (b *Box) DecryptOrNoop(ciphertext string) string {
	if b == nil || b.gcm == nil {
		return ciphertext
	}
	out, err := b.Decrypt(ciphertext)
	if err != nil {
		return ciphertext
	}
	return out
}

// IsNoopMode 判定 Box 是否处于 no-op（key 未注入）。
func (b *Box) IsNoopMode() bool { return b == nil || b.gcm == nil }
