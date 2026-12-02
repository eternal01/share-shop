package outbox

import (
	"context"
	"errors"
	"testing"
	"time"

	"share-shop/pkg/mq"
	"share-shop/services/order-service/internal/biz/entity"
)

type fakeStore struct {
	events      []*entity.OutboxEvent
	published   []int64
	failed      []int64
	claimTokens []string
	maxAttempts []int
	markErr     error
}

func (s *fakeStore) ClaimPending(_ context.Context, _ int, token string, _ time.Duration) ([]*entity.OutboxEvent, error) {
	s.claimTokens = append(s.claimTokens, token)
	return s.events, nil
}
func (s *fakeStore) MarkPublished(_ context.Context, id, _ int64, token string) error {
	s.published = append(s.published, id)
	if token == "" {
		return errors.New("missing claim token")
	}
	return nil
}
func (s *fakeStore) MarkFailed(_ context.Context, id int64, token, _ string, maxAttempts int) error {
	s.failed = append(s.failed, id)
	s.maxAttempts = append(s.maxAttempts, maxAttempts)
	if token == "" {
		return errors.New("missing claim token")
	}
	return s.markErr
}

type fakeProducer struct {
	messages []mq.Message
	fail     bool
}

func (p *fakeProducer) Send(_ context.Context, msg mq.Message) error {
	if p.fail {
		return errors.New("broker unavailable")
	}
	p.messages = append(p.messages, msg)
	return nil
}
func (*fakeProducer) Close() error { return nil }

func TestDispatchBatchMarksPublishedAfterBrokerAck(t *testing.T) {
	store := &fakeStore{events: []*entity.OutboxEvent{{ID: 1, AggregateID: 42, Topic: "order.paid", Payload: []byte(`{}`)}}}
	producer := &fakeProducer{}
	d := NewDispatcher(store, producer)
	if err := d.dispatchBatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(producer.messages) != 1 || len(store.published) != 1 || len(store.failed) != 0 || len(store.claimTokens) != 1 || store.claimTokens[0] == "" {
		t.Fatalf("messages=%d published=%v failed=%v", len(producer.messages), store.published, store.failed)
	}
}

func TestDispatchBatchReturnsWhenFailureCannotBeRecorded(t *testing.T) {
	store := &fakeStore{
		events:  []*entity.OutboxEvent{{ID: 8, AggregateID: 42, Topic: "order.paid"}},
		markErr: errors.New("database unavailable"),
	}
	producer := &fakeProducer{fail: true}
	d := NewDispatcher(store, producer)
	if err := d.dispatchBatch(context.Background()); err == nil {
		t.Fatal("expected failure to record retry state")
	}
}

func TestDispatchBatchSchedulesRetryOnBrokerFailure(t *testing.T) {
	store := &fakeStore{events: []*entity.OutboxEvent{{ID: 7, AggregateID: 42, Topic: "order.paid"}}}
	producer := &fakeProducer{fail: true}
	d := NewDispatcher(store, producer)
	if err := d.dispatchBatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(store.failed) != 1 || store.failed[0] != 7 || len(store.published) != 0 || len(store.maxAttempts) != 1 || store.maxAttempts[0] != 8 {
		t.Fatalf("published=%v failed=%v", store.published, store.failed)
	}
}
