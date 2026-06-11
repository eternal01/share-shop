package idempotency

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestFingerprint_SensitiveToRoute(t *testing.T) {
	body := []byte(`{"a":1}`)
	if Fingerprint("POST /orders", body) == Fingerprint("POST /pay", body) {
		t.Error("different route should produce different fingerprint")
	}
}

func TestFingerprint_SensitiveToBody(t *testing.T) {
	if Fingerprint("POST /orders", []byte(`{"a":1}`)) == Fingerprint("POST /orders", []byte(`{"a":2}`)) {
		t.Error("different body should produce different fingerprint")
	}
}

func TestDo_NoKey_AlwaysExecutes(t *testing.T) {
	m := New(NewMemStore(), 0)
	count := 0
	exec := func(ctx context.Context) ([]byte, int, error) {
		count++
		return []byte(`{"ok":true}`), 200, nil
	}
	for i := 0; i < 3; i++ {
		_, _, _ = m.Do(context.Background(), "", "POST /x", []byte("{}"), exec)
	}
	if count != 3 {
		t.Errorf("expected 3 exec, got %d", count)
	}
}

func TestDo_FirstCallStoresResult(t *testing.T) {
	m := New(NewMemStore(), 0)
	exec := func(ctx context.Context) ([]byte, int, error) {
		return []byte(`{"id":1}`), 201, nil
	}
	body, code, err := m.Do(context.Background(), "k1", "POST /x", []byte("{}"), exec)
	if err != nil {
		t.Fatal(err)
	}
	if code != 201 || string(body) != `{"id":1}` {
		t.Errorf("got code=%d body=%s", code, body)
	}
}

func TestDo_SecondCallReturnsCached(t *testing.T) {
	m := New(NewMemStore(), 0)
	count := 0
	exec := func(ctx context.Context) ([]byte, int, error) {
		count++
		return []byte(`{"id":1}`), 201, nil
	}
	m.Do(context.Background(), "k1", "POST /x", []byte("{}"), exec)
	m.Do(context.Background(), "k1", "POST /x", []byte("{}"), exec)
	if count != 1 {
		t.Errorf("expected 1 exec, got %d", count)
	}
}

func TestDo_InconsistentKeyErrors(t *testing.T) {
	m := New(NewMemStore(), 0)
	exec := func(ctx context.Context) ([]byte, int, error) {
		return []byte(`{}`), 200, nil
	}
	m.Do(context.Background(), "k1", "POST /x", []byte(`{"a":1}`), exec)
	_, _, err := m.Do(context.Background(), "k1", "POST /x", []byte(`{"a":2}`), exec)
	if !errors.Is(err, ErrInconsistentKey) {
		t.Errorf("expected ErrInconsistentKey, got %v", err)
	}
}

func TestDo_ExecErrorReleasesInflight(t *testing.T) {
	m := New(NewMemStore(), 0)
	count := 0
	exec := func(ctx context.Context) ([]byte, int, error) {
		count++
		return nil, 500, errors.New("boom")
	}
	_, _, _ = m.Do(context.Background(), "k1", "POST /x", []byte("{}"), exec)
	// 第二次应该能重新跑（in-flight 被释放）
	_, _, _ = m.Do(context.Background(), "k1", "POST /x", []byte("{}"), exec)
	if count != 2 {
		t.Errorf("expected 2 exec (error should not block retry), got %d", count)
	}
}

func TestDo_ConcurrentSameKey_OnlyOneExec(t *testing.T) {
	m := New(NewMemStore(), 0)
	var count int32
	exec := func(ctx context.Context) ([]byte, int, error) {
		atomic.AddInt32(&count, 1)
		time.Sleep(50 * time.Millisecond) // 模拟慢处理
		return []byte(`{"id":1}`), 200, nil
	}
	const N = 5
	done := make(chan struct{}, N)
	for i := 0; i < N; i++ {
		go func() {
			m.Do(context.Background(), "k1", "POST /x", []byte("{}"), exec)
			done <- struct{}{}
		}()
	}
	for i := 0; i < N; i++ {
		<-done
	}
	if got := atomic.LoadInt32(&count); got != 1 {
		t.Errorf("expected exactly 1 exec under concurrent same-key, got %d", got)
	}
}
