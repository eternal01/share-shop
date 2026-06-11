package svcauth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

const testSecret = "0123456789abcdef-test-secret"

func newTestIssuer(t *testing.T) *Issuer {
	t.Helper()
	iss, err := NewIssuer("order-service", []byte(testSecret))
	if err != nil {
		t.Fatalf("NewIssuer: %v", err)
	}
	return iss
}

func newTestVerifier(allowlist ...string) *Verifier {
	return NewVerifier([]byte(testSecret), allowlist)
}

func TestNewIssuer_RejectsShortSecret(t *testing.T) {
	if _, err := NewIssuer("x", []byte("short")); err == nil {
		t.Fatal("expected error for short secret")
	}
	if _, err := NewIssuer("", []byte(testSecret)); err == nil {
		t.Fatal("expected error for empty principal")
	}
}

func TestIssueAndVerify_RoundTrip(t *testing.T) {
	iss := newTestIssuer(t)
	tok, err := iss.Issue()
	if err != nil {
		t.Fatal(err)
	}
	v := newTestVerifier()
	p, err := v.Verify(tok)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if p != "order-service" {
		t.Errorf("principal=%q", p)
	}
}

func TestIssue_CachesWithinTTL(t *testing.T) {
	iss := newTestIssuer(t)
	t1, _ := iss.Issue()
	t2, _ := iss.Issue()
	if t1 != t2 {
		t.Errorf("expected cached token, got different")
	}
}

func TestVerify_RejectsTamperedPrincipal(t *testing.T) {
	iss := newTestIssuer(t)
	tok, _ := iss.Issue()
	// 把 principal 段换成"user-service"（base64url("user-service")），
	// 期望 HMAC 验签失败。
	tampered := "dXNlci1zZXJ2aWNl" + "." + strings.Split(tok, ".")[1] + "." + strings.Split(tok, ".")[2]
	if _, err := newTestVerifier().Verify(tampered); !errors.Is(err, ErrTokenBadSig) {
		t.Errorf("expected ErrTokenBadSig, got %v", err)
	}
}

func TestVerify_RejectsExpired(t *testing.T) {
	iss := newTestIssuer(t)
	tok, _ := iss.Issue()
	v := newTestVerifier()
	v.SetClock(func() time.Time { return time.Now().Add(DefaultTTL + time.Minute) })
	if _, err := v.Verify(tok); !errors.Is(err, ErrTokenExpired) {
		t.Errorf("expected ErrTokenExpired, got %v", err)
	}
}

func TestVerify_RejectsWrongSecret(t *testing.T) {
	iss := newTestIssuer(t)
	tok, _ := iss.Issue()
	v := NewVerifier([]byte("0123456789abcdef-different-secret"), nil)
	if _, err := v.Verify(tok); !errors.Is(err, ErrTokenBadSig) {
		t.Errorf("expected ErrTokenBadSig, got %v", err)
	}
}

func TestVerify_Allowlist(t *testing.T) {
	iss := newTestIssuer(t)
	tok, _ := iss.Issue()
	v := newTestVerifier("user-service", "share-service") // 拒绝 order-service
	if _, err := v.Verify(tok); !errors.Is(err, ErrPrincipalDeny) {
		t.Errorf("expected ErrPrincipalDeny, got %v", err)
	}
}

func TestVerify_Malformed(t *testing.T) {
	v := newTestVerifier()
	for _, bad := range []string{"", "no-dots", "a.b", "a.b.c.d", "!!!.!!!.!!!"} {
		if _, err := v.Verify(bad); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}

func TestPrincipalFromContext(t *testing.T) {
	if _, ok := PrincipalFromContext(context.Background()); ok {
		t.Error("expected no principal in empty ctx")
	}
	ctx := WithPrincipal(context.Background(), "test-svc")
	p, ok := PrincipalFromContext(ctx)
	if !ok || p != "test-svc" {
		t.Errorf("got p=%q ok=%v", p, ok)
	}
}
