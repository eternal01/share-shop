// Package persistence 是 share-service 的仓储实现。
//
// 阶段 3 批次 5：构造函数接 *db.ServicePersistence，走命名 SQL。
package persistence

import (
	"context"
	"time"

	"gorm.io/gorm"

	"share-shop/pkg/db"
	"share-shop/services/share-service/internal/biz/entity"
)

// shareRecordPO 描述 share_records 表。
type shareRecordPO struct {
	ID          int64  `gorm:"column:id;primaryKey;autoIncrement"`
	ShareUserID int64  `gorm:"column:share_user_id;index"`
	ProductID   int64  `gorm:"column:product_id;index"`
	ShareToken  string `gorm:"column:share_token;size:64;uniqueIndex"`
	Channel     string `gorm:"column:channel;size:32"`
	ExpiresAt   int64  `gorm:"column:expires_at;default:0"`
	CreatedAt   int64  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   int64  `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt   int64  `gorm:"column:deleted_at;default:0"`
}

func (shareRecordPO) TableName() string { return "share_records" }

func (p *shareRecordPO) toEntity() *entity.ShareRecord {
	return &entity.ShareRecord{
		ID:          p.ID,
		ShareUserID: p.ShareUserID,
		ProductID:   p.ProductID,
		ShareToken:  p.ShareToken,
		Channel:     p.Channel,
		ExpiresAt:   p.ExpiresAt,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
		DeletedAt:   p.DeletedAt,
	}
}

// ShareRepo 实现 biz/repository.ShareRepository。
type ShareRepo struct {
	db      *gorm.DB
	queries map[string]string
}

// NewShareRepo 构造 ShareRepo。
func NewShareRepo(p *db.ServicePersistence) *ShareRepo {
	return &ShareRepo{db: p.DB, queries: p.Queries}
}

func (r *ShareRepo) CreateShareRecord(ctx context.Context, rec *entity.ShareRecord) error {
	if rec == nil {
		return nil
	}
	if rec.CreatedAt == 0 {
		rec.CreatedAt = time.Now().Unix()
	}
	rec.UpdatedAt = time.Now().Unix()
	po := &shareRecordPO{
		ShareUserID: rec.ShareUserID,
		ProductID:   rec.ProductID,
		ShareToken:  rec.ShareToken,
		Channel:     rec.Channel,
		ExpiresAt:   rec.ExpiresAt,
		CreatedAt:   rec.CreatedAt,
		UpdatedAt:   rec.UpdatedAt,
	}
	if err := r.db.WithContext(ctx).Create(po).Error; err != nil {
		return err
	}
	rec.ID = po.ID
	return nil
}

func (r *ShareRepo) GetByToken(ctx context.Context, token string) (*entity.ShareRecord, error) {
	if token == "" {
		return nil, nil
	}
	q, ok := r.queries["share_record.get_by_token"]
	if !ok {
		return nil, nil
	}
	var po shareRecordPO
	if err := r.db.WithContext(ctx).Raw(q, token).Scan(&po).Error; err != nil {
		return nil, err
	}
	if po.ID == 0 {
		return nil, nil
	}
	return po.toEntity(), nil
}
