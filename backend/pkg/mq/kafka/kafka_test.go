package kafka

import (
	"context"
	"errors"
	"testing"
	"time"

	"share-shop/pkg/mq"
)

func TestProcessMessageRetriesHandlerBeforeCommittingLaterOffsets(t *testing.T) {
	handlerCalls := 0
	commitCalls := 0
	committed, err := processMessageWithRetry(context.Background(), mq.Message{Topic: "orders"}, func(context.Context, mq.Message) error {
		handlerCalls++
		if handlerCalls == 1 {
			return errors.New("temporary business failure")
		}
		return nil
	}, func() error {
		commitCalls++
		return nil
	}, func(context.Context, time.Duration) bool { return true })
	if err != nil || !committed {
		t.Fatalf("committed=%v err=%v", committed, err)
	}
	if handlerCalls != 2 || commitCalls != 1 {
		t.Fatalf("handler calls=%d commit calls=%d", handlerCalls, commitCalls)
	}
}

func TestProcessMessageStopsRetryingWhenContextIsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	commitCalls := 0
	committed, err := processMessageWithRetry(ctx, mq.Message{Topic: "orders"}, func(context.Context, mq.Message) error {
		cancel()
		return errors.New("handler failure")
	}, func() error {
		commitCalls++
		return nil
	}, waitContext)
	if committed || !errors.Is(err, context.Canceled) || commitCalls != 0 {
		t.Fatalf("committed=%v err=%v commitCalls=%d", committed, err, commitCalls)
	}
}

func TestProcessMessageRetriesCommitWithoutReprocessing(t *testing.T) {
	handlerCalls := 0
	commitCalls := 0
	committed, err := processMessageWithRetry(context.Background(), mq.Message{Topic: "orders"}, func(context.Context, mq.Message) error {
		handlerCalls++
		return nil
	}, func() error {
		commitCalls++
		if commitCalls == 1 {
			return errors.New("temporary broker failure")
		}
		return nil
	}, func(context.Context, time.Duration) bool { return true })
	if err != nil || !committed {
		t.Fatalf("committed=%v err=%v", committed, err)
	}
	if handlerCalls != 1 || commitCalls != 2 {
		t.Fatalf("handler calls=%d commit calls=%d", handlerCalls, commitCalls)
	}
}
