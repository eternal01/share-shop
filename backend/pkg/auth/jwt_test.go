package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestSign_Verify_RoundTrip(t *testing.T) {
	m := NewManager([]byte("test-secret"), "test-issuer", time.Hour)
	tok, exp, err := m.Sign(42, "user")
	if err != nil {
		t.Fatal(err)
	}
	if tok == "" {
		t.Fatal("empty token")
	}
	if exp.Before(time.Now()) {
		t.Fatal("exp must be in future")
	}
	claims, err := m.Verify(tok)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != 42 {
		t.Errorf("user_id=%d", claims.UserID)
	}
	if claims.Role != "user" {
		t.Errorf("role=%s", claims.Role)
	}
	if claims.Issuer != "test-issuer" {
		t.Errorf("issuer=%s", claims.Issuer)
	}
}

func TestVerify_Expired(t *testing.T) {
	// Verify 内部硬编码 30s leeway，等不到；直接手搓一个过期 token。
	secret := []byte("test-secret")
	m := NewManager(secret, "iss", time.Hour)
	past := time.Now().Add(-time.Hour)
	claims := Claims{
		UserID: 1,
		Role:   "user",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "iss",
			Subject:   "1",
			IssuedAt:  jwt.NewNumericDate(past),
			NotBefore: jwt.NewNumericDate(past),
			ExpiresAt: jwt.NewNumericDate(past),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	_, err = m.Verify(signed)
	if err == nil {
		t.Fatal("expected error on expired token")
	}
	if !strings.Contains(err.Error(), "expired") {
		t.Logf("got err (acceptable if mentions expired): %v", err)
	}
}

func TestVerify_BadSignature(t *testing.T) {
	a := NewManager([]byte("secret-A"), "iss", time.Hour)
	b := NewManager([]byte("secret-B"), "iss", time.Hour)
	tok, _, _ := a.Sign(1, "user")
	_, err := b.Verify(tok)
	if err == nil {
		t.Fatal("expected error on mismatched secret")
	}
}

func TestVerify_BadIssuer(t *testing.T) {
	a := NewManager([]byte("s"), "issuer-A", time.Hour)
	b := NewManager([]byte("s"), "issuer-B", time.Hour)
	tok, _, _ := a.Sign(1, "user")
	_, err := b.Verify(tok)
	if err == nil {
		t.Fatal("expected error on mismatched issuer")
	}
}

func TestVerify_MalformedToken(t *testing.T) {
	m := NewManager([]byte("s"), "iss", time.Hour)
	_, err := m.Verify("not-a-jwt")
	if err == nil {
		t.Fatal("expected error on malformed token")
	}
}

func TestVerify_AlgConfusion(t *testing.T) {
	// 用 "none" 算法签的 token 必须被拒（HMAC 强制）。
	claims := Claims{
		UserID: 1,
		Role:   "user",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "iss",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	signed, err := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager([]byte("s"), "iss", time.Hour)
	_, err = m.Verify(signed)
	if err == nil {
		t.Fatal("expected error on alg=none")
	}
}

func TestNewManager_DefaultTTL(t *testing.T) {
	m := NewManager([]byte("s"), "iss", 0)
	if m.ttl != time.Hour {
		t.Errorf("default ttl=%v want 1h", m.ttl)
	}
}
