package cryptox

import (
	"errors"
	"testing"
)

func mustKey(t *testing.T) *Box {
	t.Helper()
	b, err := New([]byte("01234567890123456789012345678901")) // 32 bytes
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRoundTrip(t *testing.T) {
	b := mustKey(t)
	ct, err := b.Encrypt("13800001111")
	if err != nil {
		t.Fatal(err)
	}
	if ct == "13800001111" {
		t.Error("ciphertext equals plaintext")
	}
	pt, err := b.Decrypt(ct)
	if err != nil {
		t.Fatal(err)
	}
	if pt != "13800001111" {
		t.Errorf("plaintext=%q", pt)
	}
}

func TestNonceRandomness(t *testing.T) {
	b := mustKey(t)
	a, _ := b.Encrypt("hi")
	c, _ := b.Encrypt("hi")
	if a == c {
		t.Error("two encrypts of same plaintext produced identical ciphertext (nonce reused)")
	}
}

func TestDecrypt_Tampered(t *testing.T) {
	b := mustKey(t)
	ct, _ := b.Encrypt("hi")
	// flip last char
	bad := ct[:len(ct)-1] + flip(ct[len(ct)-1])
	_, err := b.Decrypt(bad)
	if err == nil {
		t.Fatal("expected auth failure")
	}
	if !errors.Is(err, ErrCryptox) {
		t.Errorf("not ErrCryptox: %v", err)
	}
}

func TestKeyFromString_AcceptsBase64(t *testing.T) {
	k := KeyFromString("MDEyMzQ1Njc4OTAxMjM0NTY3ODkwMTIzNDU2Nzg5MDE=") // 32 bytes base64
	if len(k) != 32 {
		t.Fatalf("got len=%d", len(k))
	}
}

func TestKeyFromString_Empty(t *testing.T) {
	if k := KeyFromString(""); k != nil {
		t.Errorf("empty must be nil, got len=%d", len(k))
	}
}

func TestNew_NoOpWhenEmptyKey(t *testing.T) {
	b, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !b.IsNoopMode() {
		t.Error("expected noop mode")
	}
	_, err = b.Encrypt("x")
	if !errors.Is(err, ErrEmptyKey) {
		t.Errorf("err=%v", err)
	}
}

func TestNew_RejectsBadKey(t *testing.T) {
	_, err := New([]byte("short"))
	if !errors.Is(err, ErrCryptox) {
		t.Errorf("err=%v", err)
	}
}

func TestEncryptOrNoop(t *testing.T) {
	b, _ := New(nil) // noop
	if got := b.EncryptOrNoop("plain"); got != "plain" {
		t.Errorf("noop encrypt should return plaintext, got %q", got)
	}

	real := mustKey(t)
	ct := real.EncryptOrNoop("plain")
	if ct == "plain" {
		t.Error("real encrypt should produce ciphertext")
	}
	if got := real.DecryptOrNoop(ct); got != "plain" {
		t.Errorf("decrypt roundtrip failed: %q", got)
	}
}

func TestDecryptOrNoop_PlaintextPassthrough(t *testing.T) {
	real := mustKey(t)
	// 老数据是明文入库的，DecryptOrNoop 应能容忍
	if got := real.DecryptOrNoop("13800001111"); got != "13800001111" {
		t.Errorf("plaintext passthrough failed: %q", got)
	}
}

func flip(b byte) string {
	const tab = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	for i := 0; i < len(tab); i++ {
		if tab[i] == b {
			return string(tab[(i+1)%len(tab)])
		}
	}
	return "A"
}
