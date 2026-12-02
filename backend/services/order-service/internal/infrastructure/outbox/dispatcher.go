package outbox

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"

	"share-shop/pkg/mq"
	"share-shop/services/order-service/internal/biz/entity"
)

// Store 是 dispatcher 所需的持久化接口。
type Store interface {
	ClaimPending(ctx context.Context, limit int, claimToken string, lease time.Duration) ([]*entity.OutboxEvent, error)
	MarkPublished(ctx context.Context, id, aggregateID int64, claimToken string) error
	MarkFailed(ctx context.Context, id int64, claimToken, cause string, maxAttempts int) error
}

const maxPublishAttempts = 8

type Dispatcher struct {
	store         Store
	producer      mq.Producer
	interval      time.Duration
	leaseDuration time.Duration
}

func NewDispatcher(store Store, producer mq.Producer) *Dispatcher {
	return &Dispatcher{store: store, producer: producer, interval: time.Second, leaseDuration: 2 * time.Minute}
}

func (d *Dispatcher) Start(ctx context.Context) error {
	if d == nil || d.store == nil || d.producer == nil {
		<-ctx.Done()
		return nil
	}
	ticker := time.NewTicker(d.interval)
	defer ticker.Stop()
	for {
		if err := d.dispatchBatch(ctx); err != nil && ctx.Err() == nil {
			log.Printf("[outbox] dispatch batch: %v", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (d *Dispatcher) dispatchBatch(ctx context.Context) error {
	claimToken := uuid.NewString()
	events, err := d.store.ClaimPending(ctx, 100, claimToken, d.leaseDuration)
	if err != nil {
		return err
	}
	for _, event := range events {
		message := mq.Message{Topic: event.Topic, Key: event.Key, Value: event.Payload, Headers: event.Headers}
		if err := d.producer.Send(ctx, message); err != nil {
			attempt := event.Attempts + 1
			if markErr := d.store.MarkFailed(ctx, event.ID, claimToken, err.Error(), maxPublishAttempts); markErr != nil {
				return markErr
			}
			if attempt >= maxPublishAttempts {
				log.Printf("[outbox] event %d moved to dead after %d attempts: %v", event.ID, attempt, err)
			} else {
				log.Printf("[outbox] event %d publish attempt %d failed; scheduled retry: %v", event.ID, attempt, err)
			}
			continue
		}
		if err := d.store.MarkPublished(ctx, event.ID, event.AggregateID, claimToken); err != nil {
			return err
		}
	}
	return nil
}
