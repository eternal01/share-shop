package audit

import (
	"context"
	"testing"
	"time"
)

func TestEmit_OK(t *testing.T) {
	w := NewMemWriter()
	r := New(w)
	r.Emit(context.Background(), Event{
		Actor:    "user:1",
		Action:   "product.on_sale",
		Resource: "product:42",
		Result:   ResultOK,
	})
	if got := len(w.Events()); got != 1 {
		t.Fatalf("events=%d", got)
	}
	e := w.Events()[0]
	if e.Actor != "user:1" || e.Action != "product.on_sale" || e.Resource != "product:42" {
		t.Errorf("event: %+v", e)
	}
	if e.At == 0 {
		t.Error("At not auto-filled")
	}
}

func TestEmit_AutoFillActor(t *testing.T) {
	w := NewMemWriter()
	r := New(w)
	r.Emit(context.Background(), Event{Action: "x", Resource: "y"})
	if w.Events()[0].Actor != "anonymous" {
		t.Errorf("actor=%q", w.Events()[0].Actor)
	}
}

func TestEmit_PanicsOnMissingFields(t *testing.T) {
	r := New(NewMemWriter())
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic for empty Action")
		}
	}()
	r.Emit(context.Background(), Event{Actor: "a", Resource: "r"})
}

func TestEmit_DefaultResult(t *testing.T) {
	w := NewMemWriter()
	r := New(w)
	r.Emit(context.Background(), Event{Action: "x", Resource: "y"})
	if w.Events()[0].Result != ResultOK {
		t.Errorf("result=%q", w.Events()[0].Result)
	}
}

func TestEmit_ClockInjection(t *testing.T) {
	w := NewMemWriter()
	r := New(w)
	r.SetClock(func() time.Time { return time.Unix(1700000000, 0) })
	r.Emit(context.Background(), Event{Action: "x", Resource: "y"})
	if w.Events()[0].At != 1700000000 {
		t.Errorf("At=%d", w.Events()[0].At)
	}
}
