package usecase

import (
	"context"
	"errors"
	"testing"

	"share-shop/services/share-service/internal/biz/entity"
)

type fakeCommissionRepository struct {
	processed map[string]bool
	configs   []*entity.CommissionConfig
	configErr error
	lookups   int
	marks     int
}

func (r *fakeCommissionRepository) GetActiveConfig(context.Context) ([]*entity.CommissionConfig, error) {
	r.lookups++
	return r.configs, r.configErr
}
func (*fakeCommissionRepository) CreateLog(context.Context, *entity.CommissionLog) error { return nil }
func (*fakeCommissionRepository) ListSettledByOrder(context.Context, int64) ([]*entity.CommissionLog, error) {
	return nil, nil
}
func (*fakeCommissionRepository) MarkReversed(context.Context, int64) error { return nil }
func (r *fakeCommissionRepository) IsEventProcessed(_ context.Context, _, eventID string) (bool, error) {
	return r.processed[eventID], nil
}
func (r *fakeCommissionRepository) MarkEventProcessed(_ context.Context, _, eventID string) error {
	if r.processed == nil {
		r.processed = make(map[string]bool)
	}
	r.processed[eventID] = true
	r.marks++
	return nil
}

func TestProcessOrderPaidDeduplicatesEventID(t *testing.T) {
	repo := &fakeCommissionRepository{}
	uc := NewShareUseCase(nil, repo, nil, nil)
	for i := 0; i < 2; i++ {
		if err := uc.ProcessOrderPaid(context.Background(), "event-123", 9, 4, 1000); err != nil {
			t.Fatal(err)
		}
	}
	if repo.lookups != 1 || repo.marks != 1 {
		t.Fatalf("duplicate event was reprocessed: lookups=%d marks=%d", repo.lookups, repo.marks)
	}
}

func TestProcessOrderPaidDoesNotMarkFailedEvent(t *testing.T) {
	repo := &fakeCommissionRepository{configErr: errors.New("temporary db error")}
	uc := NewShareUseCase(nil, repo, nil, nil)
	if err := uc.ProcessOrderPaid(context.Background(), "event-retry", 9, 4, 1000); err == nil {
		t.Fatal("expected processing error")
	}
	if repo.processed["event-retry"] || repo.marks != 0 {
		t.Fatal("failed event must remain eligible for redelivery")
	}
}
