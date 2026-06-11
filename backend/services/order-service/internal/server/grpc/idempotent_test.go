package grpc

import (
	"context"
	"sync/atomic"
	"testing"

	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"

	"share-shop/pkg/idempotency"
	v1 "share-shop/services/order-service/api/proto/v1"
)

// fakeExec 返回构造好的 reply + 计数，模拟 handler 业务。
type fakeExec struct {
	calls int32
	out   proto.Message
	err   error
}

func (f *fakeExec) run(ctx context.Context) (proto.Message, error) {
	atomic.AddInt32(&f.calls, 1)
	return f.out, f.err
}

func newServerWithIdem() (*OrderServiceServer, *fakeExec) {
	exec := &fakeExec{out: &v1.OrderReply{Id: 42, Status: "created"}}
	return NewOrderServiceServerWithIdem(nil, idempotency.New(idempotency.NewMemStore(), 0)), exec
}

func ctxWithKey(key string) context.Context {
	if key == "" {
		return context.Background()
	}
	md := metadata.Pairs("idempotency-key", key)
	return metadata.NewIncomingContext(context.Background(), md)
}

func TestWrapperIdempotent_NoKeyAlwaysExecutes(t *testing.T) {
	s, exec := newServerWithIdem()
	reply := &v1.OrderReply{}
	for i := 0; i < 3; i++ {
		if err := s.wrapperIdempotent(ctxWithKey(""), "POST /x", &v1.CreateOrderRequest{}, reply, exec.run); err != nil {
			t.Fatal(err)
		}
	}
	if exec.calls != 3 {
		t.Errorf("expected 3 exec, got %d", exec.calls)
	}
}

func TestWrapperIdempotent_FirstExecThenCached(t *testing.T) {
	s, exec := newServerWithIdem()
	reply := &v1.OrderReply{}
	if err := s.wrapperIdempotent(ctxWithKey("k1"), "POST /x", &v1.CreateOrderRequest{UserId: 1}, reply, exec.run); err != nil {
		t.Fatal(err)
	}
	if reply.GetId() != 42 {
		t.Errorf("first call id=%d", reply.GetId())
	}
	// 第二次：应走缓存（不调 exec），但 reply 会被反序列化覆盖
	reply2 := &v1.OrderReply{}
	if err := s.wrapperIdempotent(ctxWithKey("k1"), "POST /x", &v1.CreateOrderRequest{UserId: 1}, reply2, exec.run); err != nil {
		t.Fatal(err)
	}
	if reply2.GetId() != 42 {
		t.Errorf("cached call id=%d", reply2.GetId())
	}
	if exec.calls != 1 {
		t.Errorf("expected 1 exec (cached), got %d", exec.calls)
	}
}

func TestWrapperIdempotent_InconsistentKeyErrors(t *testing.T) {
	s, exec := newServerWithIdem()
	reply := &v1.OrderReply{}
	_ = s.wrapperIdempotent(ctxWithKey("k1"), "POST /x", &v1.CreateOrderRequest{UserId: 1}, reply, exec.run)

	reply2 := &v1.OrderReply{}
	err := s.wrapperIdempotent(ctxWithKey("k1"), "POST /x", &v1.CreateOrderRequest{UserId: 999}, reply2, exec.run)
	if err != idempotency.ErrInconsistentKey {
		t.Errorf("expected ErrInconsistentKey, got %v", err)
	}
}

func TestWrapperIdempotent_NilManagerFallsThrough(t *testing.T) {
	s := NewOrderServiceServer(nil) // idem = nil
	exec := &fakeExec{out: &v1.OrderReply{Id: 7}}
	reply := &v1.OrderReply{}
	if err := s.wrapperIdempotent(ctxWithKey("k1"), "POST /x", &v1.CreateOrderRequest{}, reply, exec.run); err != nil {
		t.Fatal(err)
	}
	if reply.GetId() != 7 {
		t.Errorf("id=%d", reply.GetId())
	}
	if exec.calls != 1 {
		t.Errorf("expected 1 exec, got %d", exec.calls)
	}
}
