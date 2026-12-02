package repository

import (
	"context"

	"share-shop/services/user-service/internal/biz/entity"
)

type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	FindByOpenID(ctx context.Context, openid string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id int64) error
	GetByID(ctx context.Context, id int64) (*entity.User, error)
	List(ctx context.Context, offset, limit int) ([]*entity.User, error)
	// 阶段 4-4：list 支持 keyword（nickname / mobile 模糊）+ 返回总数；向后兼容的 List 走 keyword=""。
	ListWithFilter(ctx context.Context, keyword string, offset, limit int) ([]*entity.User, int64, error)
	// FindByReferralCode 阶段 3 批次 3 加：三级分销时通过推荐码反查 parent。
	FindByReferralCode(ctx context.Context, code string) (*entity.User, error)
}

type DistributionRepository interface {
	GetByUserID(ctx context.Context, userID int64) ([]*entity.UserDistribution, error)
	// GetAncestors 阶段 3 批次 3 加：返回某 user 的 1/2/3 级上 N 级祖先（用于分佣）。
	GetAncestors(ctx context.Context, userID int64) ([]*entity.UserDistribution, error)
	// Create 在事务里写一条分销节点。
	Create(ctx context.Context, d *entity.UserDistribution) error
}

type WalletRepository interface {
	GetByUserID(ctx context.Context, userID int64) (*entity.UserWallet, error)
	// EnsureExists 阶段 3 批次 3 加：拿不到钱包时建一条（points=0 / balance=0）。
	EnsureExists(ctx context.Context, userID int64) error
	// IncBalance 阶段 3 批次 3 加：在事务里累加余额（amount 可正可负，校验不出现负数）。
	IncBalance(ctx context.Context, userID int64, amount int64) error
}

// WalletTransactionRepository 阶段 3 批次 3 引入：钱包流水账。
type WalletTransactionRepository interface {
	Create(ctx context.Context, t *entity.WalletTransaction) error
}
