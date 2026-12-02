// Package persistence 是 marketing-service 的仓储实现。
//
// 阶段 3 批次 5：构造函数接 *db.ServicePersistence，走命名 SQL。
package persistence

import (
	"context"
	"time"

	"gorm.io/gorm"

	"share-shop/pkg/db"
	"share-shop/services/marketing-service/internal/biz/entity"
)

// recommendationPO 描述 recommendations 表。
type recommendationPO struct {
	ID        int64  `gorm:"column:id;primaryKey;autoIncrement"`
	ProductID int64  `gorm:"column:product_id;index"`
	Score     int    `gorm:"column:score;default:0;index"`
	Reason    string `gorm:"column:reason;size:128"`
	Type      string `gorm:"column:type;size:16;default:hot"`
	CreatedAt int64  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt int64  `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt int64  `gorm:"column:deleted_at;default:0"`
}

func (recommendationPO) TableName() string { return "recommendations" }

func (p *recommendationPO) toEntity() *entity.Recommendation {
	return &entity.Recommendation{
		ID:        p.ID,
		ProductID: p.ProductID,
		Score:     p.Score,
		Reason:    p.Reason,
		Type:      p.Type,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
		DeletedAt: p.DeletedAt,
	}
}

// RecommendationRepo 实现 biz/repository.RecommendationRepository。
type RecommendationRepo struct {
	db      *gorm.DB
	queries map[string]string
}

// NewRecommendationRepo 构造 RecommendationRepo。
func NewRecommendationRepo(p *db.ServicePersistence) *RecommendationRepo {
	return &RecommendationRepo{db: p.DB, queries: p.Queries}
}

// ListHot 拉热点推荐。
func (r *RecommendationRepo) ListHot(ctx context.Context, limit int) ([]*entity.Recommendation, error) {
	if limit <= 0 {
		limit = 10
	}
	q, ok := r.queries["recommendation.list_hot"]
	if !ok {
		return nil, nil
	}
	var pos []recommendationPO
	if err := r.db.WithContext(ctx).Raw(q, limit).Scan(&pos).Error; err != nil {
		return nil, err
	}
	out := make([]*entity.Recommendation, 0, len(pos))
	for i := range pos {
		out = append(out, pos[i].toEntity())
	}
	return out, nil
}

// UpdateScore 按 ID 改 score。
func (r *RecommendationRepo) UpdateScore(ctx context.Context, rec *entity.Recommendation) error {
	if rec == nil || rec.ID == 0 {
		return nil
	}
	q, ok := r.queries["recommendation.update_score"]
	if !ok {
		return nil
	}
	rec.UpdatedAt = time.Now().Unix()
	return r.db.WithContext(ctx).Exec(q, rec.Score, rec.UpdatedAt, rec.ID).Error
}

// IncScore 按 product_id 自增 score（订单事件触发）。
//
// upsert SQL 缺 product_id 自增场景时退化为先查后 update。
func (r *RecommendationRepo) IncScore(ctx context.Context, productID int64, delta int, reason string) error {
	if productID == 0 || delta == 0 {
		return nil
	}
	q, ok := r.queries["recommendation.upsert"]
	if !ok {
		return nil
	}
	now := time.Now().Unix()
	return r.db.WithContext(ctx).Exec(q, productID, delta, reason, "hot", now, now).Error
}

// ApplyOrderPaid 在同一事务中记录消费幂等键并更新全部商品热度。
func (r *RecommendationRepo) ApplyOrderPaid(ctx context.Context, eventID string, productIDs []int64) error {
	if eventID == "" || len(productIDs) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		claimed := tx.Exec(
			"INSERT IGNORE INTO processed_events (consumer_name, event_id, processed_at) VALUES ('marketing-service', ?, UNIX_TIMESTAMP())",
			eventID,
		)
		if claimed.Error != nil {
			return claimed.Error
		}
		if claimed.RowsAffected == 0 {
			return nil
		}
		now := time.Now().Unix()
		const upsert = `INSERT INTO recommendations (product_id, score, reason, type, created_at, updated_at)
			VALUES (?, 1, 'order_paid', 'hot', ?, ?)
			ON DUPLICATE KEY UPDATE score = score + 1, reason = 'order_paid', updated_at = VALUES(updated_at)`
		for _, productID := range productIDs {
			if productID == 0 {
				continue
			}
			if err := tx.Exec(upsert, productID, now, now).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
