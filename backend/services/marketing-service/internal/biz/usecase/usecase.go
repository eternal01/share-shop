// Package usecase 实现 marketing-service 的业务编排。
//
// 阶段 3 批次 5：
//   - GetHotRecommendations 走 Redis 缓存（key=marketing:hot:{limit}，TTL=60s）。
//   - OnOrderPaid(order) 触发 IncScore(productID, +1, "order_paid")。
package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"share-shop/pkg/errs"
	"share-shop/pkg/events"
	"share-shop/services/marketing-service/internal/biz/entity"
	"share-shop/services/marketing-service/internal/biz/repository"
)

// HotCache 抽象对 Redis 缓存的访问（dev 模式 client 为 nil，自动走 noop）。
type HotCache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	Del(ctx context.Context, key string) error
}

type MarketingUseCase interface {
	GetHotRecommendations(ctx context.Context, limit int) ([]*entity.Recommendation, error)
	UpdateRecommendationScore(ctx context.Context, rec *entity.Recommendation) error
	// 阶段 3 批次 5：消费 order.paid 事件
	OnOrderPaid(ctx context.Context, p events.OrderPaidPayload, productID int64) error
}

type marketingUseCase struct {
	recRepo  repository.RecommendationRepository
	hotCache HotCache
}

func NewMarketingUseCase(recRepo repository.RecommendationRepository, hotCache HotCache) MarketingUseCase {
	return &marketingUseCase{recRepo: recRepo, hotCache: hotCache}
}

func (uc *marketingUseCase) GetHotRecommendations(ctx context.Context, limit int) ([]*entity.Recommendation, error) {
	if limit <= 0 {
		limit = 10
	}
	// 1) 试 cache
	if uc.hotCache != nil {
		key := fmt.Sprintf("marketing:hot:%d", limit)
		if s, err := uc.hotCache.Get(ctx, key); err == nil && s != "" {
			var out []*entity.Recommendation
			if jerr := json.Unmarshal([]byte(s), &out); jerr == nil {
				return out, nil
			}
		}
	}
	// 2) 走 DB
	recs, err := uc.recRepo.ListHot(ctx, limit)
	if err != nil {
		return nil, err
	}
	// 3) 回填 cache
	if uc.hotCache != nil && len(recs) > 0 {
		key := fmt.Sprintf("marketing:hot:%d", limit)
		if b, jerr := json.Marshal(recs); jerr == nil {
			_ = uc.hotCache.Set(ctx, key, string(b), 60*time.Second)
		}
	}
	return recs, nil
}

func (uc *marketingUseCase) UpdateRecommendationScore(ctx context.Context, rec *entity.Recommendation) error {
	if rec == nil || rec.ID == 0 {
		return errs.BadRequest("invalid recommendation")
	}
	if rec.Score < 0 {
		return errs.BadRequest("recommendation score cannot be negative")
	}
	rec.UpdatedAt = time.Now().Unix()
	// 失效 cache
	if uc.hotCache != nil {
		_ = uc.hotCache.Del(ctx, "marketing:hot:10")
		_ = uc.hotCache.Del(ctx, "marketing:hot:20")
	}
	return uc.recRepo.UpdateScore(ctx, rec)
}

// OnOrderPaid 处理 order.paid 事件。
//
// 简化：productID 在事件中不带（events.OrderPaidPayload 没有 productID 字段），
// 因此本方法要求调用方传入 productID；阶段 5 后续可扩展事件 schema。
func (uc *marketingUseCase) OnOrderPaid(ctx context.Context, _ events.OrderPaidPayload, productID int64) error {
	if productID == 0 {
		return errs.BadRequest("product id is required")
	}
	if err := uc.recRepo.IncScore(ctx, productID, 1, "order_paid"); err != nil {
		return err
	}
	// 失效 cache
	if uc.hotCache != nil {
		_ = uc.hotCache.Del(ctx, "marketing:hot:10")
		_ = uc.hotCache.Del(ctx, "marketing:hot:20")
	}
	return nil
}
