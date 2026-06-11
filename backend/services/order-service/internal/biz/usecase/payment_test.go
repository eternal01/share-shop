package usecase

import (
	"strings"
	"testing"
)

// 阶段 4-7：支付回调签名 / 比较的最小单测。
//
// 覆盖：
//   - 签名确定性（同样的输入给同样的输出）
//   - secureEqual 抗长度不一致
//   - secureEqual 抗位不一致

func TestSignPaymentCallback_Deterministic(t *testing.T) {
	p := PaymentCallbackPayload{OrderID: 123, PaymentRef: "wx-ref-001", Amount: 9900}
	got1 := signPaymentCallback(p, "secret-1")
	got2 := signPaymentCallback(p, "secret-1")
	if got1 != got2 {
		t.Fatalf("expected deterministic signature, got %q vs %q", got1, got2)
	}
	if got1 == "" {
		t.Fatal("expected non-empty signature with non-empty secret")
	}
}

func TestSignPaymentCallback_SecretAffectsOutput(t *testing.T) {
	p := PaymentCallbackPayload{OrderID: 1, PaymentRef: "x", Amount: 100}
	a := signPaymentCallback(p, "secret-A")
	b := signPaymentCallback(p, "secret-B")
	if a == b {
		t.Fatal("different secrets should produce different signatures")
	}
}

func TestSignPaymentCallback_EmptySecret(t *testing.T) {
	p := PaymentCallbackPayload{OrderID: 1, PaymentRef: "x", Amount: 100}
	if got := signPaymentCallback(p, ""); got != "" {
		t.Fatalf("expected empty signature for empty secret, got %q", got)
	}
}

func TestSecureEqual_Basic(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"abc", "abc", true},
		{"abc", "abd", false},
		{"abc", "ab", false},
		{"", "", true},
	}
	for _, c := range cases {
		if got := secureEqual(c.a, c.b); got != c.want {
			t.Errorf("secureEqual(%q,%q)=%v want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestPaymentCallbackPayload_FieldsRoundTrip(t *testing.T) {
	p := PaymentCallbackPayload{
		Provider:   "wx",
		OrderID:    42,
		PaymentRef: "ref-7",
		Amount:     100,
		PaidAt:     1700000000,
		Status:     "success",
		Signature:  strings.Repeat("a", 64),
	}
	if p.Provider != "wx" || p.OrderID != 42 || p.Amount != 100 || p.Status != "success" {
		t.Fatal("field round trip failed")
	}
}
