package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthz_Always200(t *testing.T) {
	h := NewHandler(time.Second)
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	h.Healthz(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("status=%d", rr.Code)
	}
	body := rr.Body.String()
	if !contains(body, `"status":"ok"`) {
		t.Errorf("body=%s", body)
	}
}

func TestReadyz_NoPingers(t *testing.T) {
	h := NewHandler(time.Second)
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	h.Readyz(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("status=%d want 200", rr.Code)
	}
}

func TestReadyz_AllOK(t *testing.T) {
	h := NewHandler(time.Second)
	h.Register(PingerFunc{N: "db", Fn: func(ctx context.Context) error { return nil }})
	h.Register(PingerFunc{N: "redis", Fn: func(ctx context.Context) error { return nil }})
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	h.Readyz(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("status=%d", rr.Code)
	}
	var resp map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp["status"] != "ok" {
		t.Errorf("status=%v", resp["status"])
	}
}

func TestReadyz_OneDown_Returns503(t *testing.T) {
	h := NewHandler(time.Second)
	h.Register(PingerFunc{N: "db", Fn: func(ctx context.Context) error { return nil }})
	h.Register(PingerFunc{N: "redis", Fn: func(ctx context.Context) error { return errors.New("conn refused") }})
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	h.Readyz(rr, req)
	if rr.Code != http.StatusServiceUnavailable {
		t.Errorf("status=%d want 503", rr.Code)
	}
	body := rr.Body.String()
	if !contains(body, `"status":"degraded"`) {
		t.Errorf("missing degraded: %s", body)
	}
	if !contains(body, `"name":"redis"`) {
		t.Errorf("missing redis row: %s", body)
	}
	if !contains(body, `"error":"conn refused"`) {
		t.Errorf("missing redis error: %s", body)
	}
}

func TestReadyz_Timeout_Cancels(t *testing.T) {
	h := NewHandler(50 * time.Millisecond)
	h.Register(PingerFunc{N: "slow", Fn: func(ctx context.Context) error {
		select {
		case <-time.After(5 * time.Second):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}})
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	start := time.Now()
	h.Readyz(rr, req)
	elapsed := time.Since(start)
	if elapsed > 500*time.Millisecond {
		t.Fatalf("expected quick return on timeout, took %v", elapsed)
	}
	if rr.Code != http.StatusServiceUnavailable {
		t.Errorf("status=%d", rr.Code)
	}
}

func TestNewHandler_DefaultTimeout(t *testing.T) {
	h := NewHandler(0)
	if h.timeout != 2*time.Second {
		t.Errorf("default timeout=%v want 2s", h.timeout)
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
