package persistence

import (
	"context"

	"gorm.io/gorm"

	"share-shop/pkg/db"
	"share-shop/services/product-service/internal/biz/entity"
)

// merchantPO 描述 merchants 表。
type merchantPO struct {
	ID        int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Name      string `gorm:"column:name;size:128"`
	Type      string `gorm:"column:type;size:32"`
	Status    string `gorm:"column:status;size:16;default:active"`
	CreatedAt int64  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt int64  `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt int64  `gorm:"column:deleted_at;default:0"`
}

func (merchantPO) TableName() string { return "merchants" }

func (p *merchantPO) toEntity() *entity.Merchant {
	return &entity.Merchant{
		ID:        p.ID,
		Name:      p.Name,
		Type:      p.Type,
		Status:    p.Status,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
		DeletedAt: p.DeletedAt,
	}
}

// MerchantRepo 实现 biz/repository.MerchantRepository。
type MerchantRepo struct {
	db      *gorm.DB
	queries map[string]string
}

// NewMerchantRepo 构造 MerchantRepo。
func NewMerchantRepo(p *db.ServicePersistence) *MerchantRepo {
	return &MerchantRepo{db: p.DB, queries: p.Queries}
}

// GetByID 按 id 查商家。
func (r *MerchantRepo) GetByID(ctx context.Context, id int64) (*entity.Merchant, error) {
	if id == 0 {
		return nil, nil
	}
	q, ok := r.queries["merchant.get_by_id"]
	if !ok {
		return nil, nil
	}
	var po merchantPO
	if err := r.db.WithContext(ctx).Raw(q, id).Scan(&po).Error; err != nil {
		return nil, err
	}
	if po.ID == 0 {
		return nil, nil
	}
	return po.toEntity(), nil
}
