package repository

import (
	"context"

	"share-shop/services/share-service/internal/biz/entity"
)

type ShareRepository interface {
	CreateShareRecord(ctx context.Context, record *entity.ShareRecord) error
	GetByToken(ctx context.Context, token string) (*entity.ShareRecord, error)
}

type CommissionRepository interface {
	GetActiveConfig(ctx context.Context) ([]*entity.CommissionConfig, error)
	CreateLog(ctx context.Context, log *entity.CommissionLog) error
	ListSettledByOrder(ctx context.Context, orderID int64) ([]*entity.CommissionLog, error)
	MarkReversed(ctx context.Context, id int64) error
	IsEventProcessed(ctx context.Context, consumerName, eventID string) (bool, error)
	MarkEventProcessed(ctx context.Context, consumerName, eventID string) error
}
