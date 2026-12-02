package events

import (
	"encoding/json"
	"testing"
	"time"
)

func TestWrap_RoundTrip(t *testing.T) {
	paid := OrderPaidPayload{
		OrderID:    42,
		UserID:     7,
		Amount:     9900,
		ProductIDs: []int64{10, 20},
		PaidAt:     time.Date(2026, 6, 11, 8, 0, 0, 0, time.UTC),
	}
	msg, err := Wrap(TopicOrderPaid, "evt-001", "order-service", paid)
	if err != nil {
		t.Fatal(err)
	}
	if msg.Topic != TopicOrderPaid {
		t.Errorf("topic=%q", msg.Topic)
	}
	if string(msg.Key) != "evt-001" {
		t.Errorf("key=%q", msg.Key)
	}

	got, err := Decode[OrderPaidPayload](msg.Value)
	if err != nil {
		t.Fatal(err)
	}
	if got.OrderID != 42 || got.UserID != 7 || got.Amount != 9900 {
		t.Errorf("payload mismatch: %+v", got)
	}
	if len(got.ProductIDs) != 2 || got.ProductIDs[0] != 10 || got.ProductIDs[1] != 20 {
		t.Errorf("product_ids mismatch: %v", got.ProductIDs)
	}
	if !got.PaidAt.Equal(paid.PaidAt) {
		t.Errorf("paid_at mismatch: got=%v want=%v", got.PaidAt, paid.PaidAt)
	}

	env, err := EnvelopeFrom(msg.Value)
	if err != nil {
		t.Fatal(err)
	}
	if env.EventID != "evt-001" {
		t.Errorf("event_id=%q", env.EventID)
	}
	if env.Source != "order-service" {
		t.Errorf("source=%q", env.Source)
	}
	if env.Topic != TopicOrderPaid {
		t.Errorf("topic=%q", env.Topic)
	}
}

func TestDecode_InvalidEnvelope(t *testing.T) {
	_, err := Decode[OrderPaidPayload]([]byte("not-json"))
	if err == nil {
		t.Fatal("expected error on invalid envelope")
	}
}

func TestDecode_InvalidPayloadType(t *testing.T) {
	// 写出合法 envelope，但 payload 字段是字符串，目标是 struct → 应错。
	raw := []byte(`{"event_id":"x","occurred_at":"2026-01-01T00:00:00Z","source":"s","topic":"t","payload":"oops"}`)
	_, err := Decode[OrderPaidPayload](raw)
	if err == nil {
		t.Fatal("expected error on payload type mismatch")
	}
}

func TestEnvelope_HasAllFields(t *testing.T) {
	env := EventEnvelope{
		EventID:    "id",
		OccurredAt: time.Unix(1700000000, 0).UTC(),
		Source:     "svc",
		Topic:      TopicCommissionEarned,
		Payload:    json.RawMessage(`{}`),
	}
	out, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{`"event_id":"id"`, `"source":"svc"`, `"topic":"commission.earned"`} {
		if !contains(string(out), k) {
			t.Errorf("missing field %s in %s", k, string(out))
		}
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
