package persistence

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"share-shop/pkg/db"
	"share-shop/services/user-service/internal/biz/entity"
)

// walletPO 描述 user_wallets 表。
type walletPO struct {
	ID        int64  `gorm:"column:id;primaryKey;autoIncrement"`
	UserID    int64  `gorm:"column:user_id;uniqueIndex"`
	Points    int64  `gorm:"column:points;default:0"`
	Balance   int64  `gorm:"column:balance;default:0"`
	Currency  string `gorm:"column:currency;size:8;default:CNY"`
	CreatedAt int64  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt int64  `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt int64  `gorm:"column:deleted_at;default:0"`
}

func (walletPO) TableName() string { return "user_wallets" }

func (p *walletPO) toEntity() *entity.UserWallet {
	return &entity.UserWallet{
		ID:        p.ID,
		UserID:    p.UserID,
		Points:    p.Points,
		Balance:   p.Balance,
		Currency:  p.Currency,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
		DeletedAt: p.DeletedAt,
	}
}

// WalletRepo 实现 biz/repository.WalletRepository。
type WalletRepo struct {
	db      *gorm.DB
	queries map[string]string
}

// NewWalletRepo 构造 WalletRepo。
func NewWalletRepo(p *db.ServicePersistence) *WalletRepo {
	return &WalletRepo{db: p.DB, queries: p.Queries}
}

// GetByUserID 按 user_id 查钱包。
func (r *WalletRepo) GetByUserID(ctx context.Context, userID int64) (*entity.UserWallet, error) {
	if userID == 0 {
		return nil, nil
	}
	q, ok := r.queries["wallet.get_by_user_id"]
	if !ok {
		return nil, nil
	}
	var po walletPO
	if err := r.db.WithContext(ctx).Raw(q, userID).Scan(&po).Error; err != nil {
		return nil, err
	}
	if po.ID == 0 {
		return nil, nil
	}
	return po.toEntity(), nil
}

// EnsureExists 拿不到钱包时建一条（points=0 / balance=0）。
func (r *WalletRepo) EnsureExists(ctx context.Context, userID int64) error {
	if userID == 0 {
		return nil
	}
	const q = "INSERT IGNORE INTO user_wallets (user_id, points, balance, currency, created_at, updated_at) VALUES (?, 0, 0, 'CNY', UNIX_TIMESTAMP(), UNIX_TIMESTAMP())"
	return r.db.WithContext(ctx).Exec(q, userID).Error
}

// IncBalance 在事务里累加余额（amount 可正可负，校验不出现负数）。
//
// 阶段 3 批次 3 简化版：单条 UPDATE + WHERE balance + amount >= 0。
// 如需更强的并发安全可换 SELECT ... FOR UPDATE。
// ApplyTransaction 原子写入钱包流水并修改余额。
// (user_id, biz_type, biz_id) 已处理过时直接成功返回，不重复变更余额。
func (r *WalletRepo) ApplyTransaction(ctx context.Context, userID, amount int64, bizType string, bizID int64, remark string) error {
	if userID == 0 || amount == 0 || bizType == "" || bizID == 0 {
		return errors.New("invalid wallet transaction")
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txType := "credit"
		if amount < 0 {
			txType = "debit"
		}
		const insert = `INSERT IGNORE INTO wallet_transactions
			(user_id, amount, type, biz_type, biz_id, currency, remark, created_at)
			VALUES (?, ?, ?, ?, ?, 'CNY', ?, UNIX_TIMESTAMP())`
		res := tx.Exec(insert, userID, amount, txType, bizType, bizID, remark)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}

		query := "UPDATE user_wallets SET balance = balance + ?, updated_at = UNIX_TIMESTAMP() WHERE user_id = ?"
		args := []interface{}{amount, userID}
		if amount < 0 {
			query += " AND balance + ? >= 0"
			args = append(args, amount)
		}
		updated := tx.Exec(query, args...)
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected == 0 {
			return fmt.Errorf("wallet not found or insufficient balance for user %d", userID)
		}
		return nil
	})
}

func (r *WalletRepo) IncBalance(ctx context.Context, userID int64, amount int64) error {
	if userID == 0 {
		return errors.New("user id is required")
	}
	if amount == 0 {
		return nil
	}
	if amount < 0 {
		const q = "UPDATE user_wallets SET balance = balance + ?, updated_at = UNIX_TIMESTAMP() WHERE user_id = ? AND balance + ? >= 0"
		res := r.db.WithContext(ctx).Exec(q, amount, userID, amount)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return fmt.Errorf("insufficient balance for user %d", userID)
		}
		return nil
	}
	const q = "UPDATE user_wallets SET balance = balance + ?, updated_at = UNIX_TIMESTAMP() WHERE user_id = ?"
	return r.db.WithContext(ctx).Exec(q, amount, userID).Error
}
