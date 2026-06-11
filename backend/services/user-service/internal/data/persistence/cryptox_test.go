package persistence

import (
	"strings"
	"testing"

	"share-shop/pkg/cryptox"
)

// 验证：写库时 mobile 被加密，读出时被解密（box 注入版本）。
func TestUserRepo_MobileRoundTrip(t *testing.T) {
	box, err := cryptox.New([]byte("01234567890123456789012345678901")) // 32 bytes
	if err != nil {
		t.Fatal(err)
	}

	repo := &UserRepo{box: box}
	const plain = "13800001111"
	ct := repo.encryptMobile(plain)
	// AES-GCM 每次随机 nonce，密文不重复；只能验证 round-trip
	if ct == plain {
		t.Fatalf("encrypt produced plaintext: %q", ct)
	}
	if got := repo.decryptMobile(ct); got != plain {
		t.Errorf("decrypt roundtrip: got %q want %q", got, plain)
	}
}

// 验证：nil box 时 mobile 透传（dev 友好）。
func TestUserRepo_NilBoxPassThrough(t *testing.T) {
	repo := &UserRepo{} // box = nil
	const plain = "13800001111"
	if got := repo.encryptMobile(plain); got != plain {
		t.Errorf("got %q", got)
	}
	if got := repo.decryptMobile(plain); got != plain {
		t.Errorf("got %q", got)
	}
}

// 验证：no-op box 也能落明文（cryptox key 为空场景）。
func TestUserRepo_NoopBoxPassThrough(t *testing.T) {
	b, _ := cryptox.New(nil) // no-op
	repo := &UserRepo{box: b}
	const plain = "13800001111"
	if got := repo.encryptMobile(plain); got != plain {
		t.Errorf("got %q", got)
	}
}

// 验证：解密密文时若遇到明文（老数据），DecryptOrNoop 应能容忍。
func TestUserRepo_DecryptLegacyPlaintext(t *testing.T) {
	box, _ := cryptox.New([]byte("01234567890123456789012345678901"))
	repo := &UserRepo{box: box}
	const legacyPlain = "13800001111"
	// 老数据是明文入库的（box 启用前的 row）→ 读出来应原样
	if got := repo.decryptMobile(legacyPlain); got != legacyPlain {
		t.Errorf("legacy plaintext passthrough failed: %q", got)
	}
}

// 验证：encrypt 的输出不是 plain（真正的加密发生）。
func TestUserRepo_EncryptNotEqualsPlain(t *testing.T) {
	box, _ := cryptox.New([]byte("01234567890123456789012345678901"))
	repo := &UserRepo{box: box}
	ct := repo.encryptMobile("13800001111")
	if !strings.HasPrefix(ct, "enc:") && ct == "13800001111" {
		// 不强制前缀；只要求不同
		t.Errorf("encrypt produced plaintext: %q", ct)
	}
}
