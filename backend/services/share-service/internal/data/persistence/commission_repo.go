package persistence

import (
	"context"
	"time"

	"gorm.io/gorm"

	"share-shop/pkg/db"
	"share-shop/services/share-service/internal/biz/entity"
)

// commissionConfigPO 描述 commission_configs 表。
type commissionConfigPO struct {
	ID           int64   `gorm:"column:id;primaryKey;autoIncrement"`
	Level        int     `gorm:"column:level;index"`
	Ratio        float32 `gorm:"column:ratio"`
	CurrencyType string  `gorm:"column:currency_type;size:8;default:CNY"`
	Status       string  `gorm:"column:status;size:16;default:active"`
	CreatedAt    int64   `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    int64   `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt    int64   `gorm:"column:deleted_at;default:0"`
}

func (commissionConfigPO) TableName() string { return "commission_configs" }

func (p *commissionConfigPO) toEntity() *entity.CommissionConfig {
	return &entity.CommissionConfig{
		ID:           p.ID,
		Level:        p.Level,
		Ratio:        p.Ratio,
		CurrencyType: p.CurrencyType,
		Status:       p.Status,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
		DeletedAt:    p.DeletedAt,
	}
}

// commissionLogPO 描述 commission_logs 表。
type commissionLogPO struct {
	ID                int64  `gorm:"column:id;primaryKey;autoIncrement"`
	OrderID           int64  `gorm:"column:order_id;index"`
	BeneficiaryUserID int64  `gorm:"column:beneficiary_user_id;index"`
	Level             int    `gorm:"column:level;index"`
	Amount            int64  `gorm:"column:amount"`
	Currency          string `gorm:"column:currency;size:8;default:CNY"`
	Status            string `gorm:"column:status;size:16;default:pending;index"`
	CreatedAt         int64  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt         int64  `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt         int64  `gorm:"column:deleted_at;default:0"`
}

func (commissionLogPO) TableName() string { return "commission_logs" }

func (p *commissionLogPO) toEntity() *entity.CommissionLog {
	return &entity.CommissionLog{
		ID:                p.ID,
		OrderID:           p.OrderID,
		BeneficiaryUserID: p.BeneficiaryUserID,
		Level:             p.Level,
		Amount:            p.Amount,
		Currency:          p.Currency,
		Status:            p.Status,
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
		DeletedAt:         p.DeletedAt,
	}
}

// CommissionRepo 实现 biz/repository.CommissionRepository。
type CommissionRepo struct {
	db      *gorm.DB
	queries map[string]string
}

// NewCommissionRepo 构造 CommissionRepo。
func NewCommissionRepo(p *db.ServicePersistence) *CommissionRepo {
	return &CommissionRepo{db: p.DB, queries: p.Queries}
}

// GetActiveConfig 拉取启用的分佣配置（按 level 升序）。
func (r *CommissionRepo) GetActiveConfig(ctx context.Context) ([]*entity.CommissionConfig, error) {
	q, ok := r.queries["commission_config.list_active"]
	if !ok {
		return nil, nil
	}
	var pos []commissionConfigPO
	if err := r.db.WithContext(ctx).Raw(q).Scan(&pos).Error; err != nil {
		return nil, err
	}
	out := make([]*entity.CommissionConfig, 0, len(pos))
	for i := range pos {
		out = append(out, pos[i].toEntity())
	}
	return out, nil
}

// CreateLog 写一条分佣流水。
func (r *CommissionRepo) CreateLog(ctx context.Context, l *entity.CommissionLog) error {
	if l == nil {
		return nil
	}
	if l.CreatedAt == 0 {
		l.CreatedAt = time.Now().Unix()
	}
	l.UpdatedAt = time.Now().Unix()
	q, ok := r.queries["commission_log.create"]
	if !ok {
		return nil
	}
	return r.db.WithContext(ctx).Exec(q,
		l.OrderID, l.BeneficiaryUserID, l.Level, l.Amount, l.Currency, l.Status, l.CreatedAt, l.UpdatedAt,
	).Error
}
