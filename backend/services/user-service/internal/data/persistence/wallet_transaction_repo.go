package persistence

import (
	"context"

	"gorm.io/gorm"

	"share-shop/pkg/db"
	"share-shop/services/user-service/internal/biz/entity"
)

// walletTransactionPO 描述 wallet_transactions 表。
type walletTransactionPO struct {
	ID        int64  `gorm:"column:id;primaryKey;autoIncrement"`
	UserID    int64  `gorm:"column:user_id;index"`
	Amount    int64  `gorm:"column:amount"`
	Type      string `gorm:"column:type;size:16"`
	BizType   string `gorm:"column:biz_type;size:32;index"`
	BizID     int64  `gorm:"column:biz_id;index"`
	Currency  string `gorm:"column:currency;size:8;default:CNY"`
	Remark    string `gorm:"column:remark;size:255"`
	CreatedAt int64  `gorm:"column:created_at;autoCreateTime"`
}

func (walletTransactionPO) TableName() string { return "wallet_transactions" }

// WalletTransactionRepo 实现 biz/repository.WalletTransactionRepository。
type WalletTransactionRepo struct {
	db *gorm.DB
}

// NewWalletTransactionRepo 构造 WalletTransactionRepo。
func NewWalletTransactionRepo(p *db.ServicePersistence) *WalletTransactionRepo {
	return &WalletTransactionRepo{db: p.DB}
}

// Create 写一条钱包流水。
func (r *WalletTransactionRepo) Create(ctx context.Context, t *entity.WalletTransaction) error {
	if t == nil {
		return nil
	}
	const q = "INSERT INTO wallet_transactions (user_id, amount, type, biz_type, biz_id, currency, remark, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)"
	return r.db.WithContext(ctx).Exec(q, t.UserID, t.Amount, t.Type, t.BizType, t.BizID, t.Currency, t.Remark, t.CreatedAt).Error
}
