package repository

import (
	"context"

	"share-shop/services/marketing-service/internal/biz/entity"
)

type RecommendationRepository interface {
	ListHot(ctx context.Context, limit int) ([]*entity.Recommendation, error)
	UpdateScore(ctx context.Context, rec *entity.Recommendation) error
	// 阶段 3 批次 5 引入：按 product_id 自增 score（订单事件触发）
	IncScore(ctx context.Context, productID int64, delta int, reason string) error
	ApplyOrderPaid(ctx context.Context, eventID string, productIDs []int64) error
}
