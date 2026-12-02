// Package usecase 是 user-service 的业务逻辑层。
//
// 阶段 3 批次 3：
//   - CreateUser 走三级分销：parent_id / level / path 自动算。
//   - GetDistribution 走真数据。
//   - IncWallet / GetWallet 走事务（balance 累加 + 写 wallet_transactions 流水）。
//   - 错误码化（pkg/errs）。
package usecase

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	pkgerrs "share-shop/pkg/errs"
	"share-shop/services/user-service/internal/biz/entity"
	"share-shop/services/user-service/internal/biz/repository"
)

// UserUseCase 是 user-service 暴露给 handler 的业务接口。
type UserUseCase interface {
	CreateUser(ctx context.Context, user *entity.User) error
	EnsureUserByOpenID(ctx context.Context, openid string) (*entity.User, error)
	UpdateUser(ctx context.Context, user *entity.User) error
	DeleteUser(ctx context.Context, id int64) error
	GetUser(ctx context.Context, id int64) (*entity.User, error)
	ListUsers(ctx context.Context, offset, limit int) ([]*entity.User, error)
	// 阶段 4-4：keyword 模糊（nickname/mobile）+ created_at DESC + total。
	ListUsersWithFilter(ctx context.Context, keyword string, offset, limit int) ([]*entity.User, int64, error)
	GetDistribution(ctx context.Context, userID int64) ([]*entity.UserDistribution, error)

	// 钱包相关
	GetWallet(ctx context.Context, userID int64) (*entity.UserWallet, error)
	IncWallet(ctx context.Context, userID int64, amount int64, bizType string, bizID int64, remark string) error
}

// AtomicWalletRepository 由生产仓储实现，保证余额和流水原子写入，并按业务键幂等。
// AtomicUserCreator 在单个数据库事务内创建用户、分销路径和钱包。
type AtomicUserCreator interface {
	CreateUserGraph(ctx context.Context, user *entity.User, parentPath string) error
}

type AtomicWalletRepository interface {
	ApplyTransaction(ctx context.Context, userID, amount int64, bizType string, bizID int64, remark string) error
}

type userUseCase struct {
	userRepo     repository.UserRepository
	distRepo     repository.DistributionRepository
	walletRepo   repository.WalletRepository
	walletTxRepo repository.WalletTransactionRepository
}

// NewUserUseCase 构造 userUseCase。
func NewUserUseCase(
	userRepo repository.UserRepository,
	distRepo repository.DistributionRepository,
	walletRepo repository.WalletRepository,
	walletTxRepo repository.WalletTransactionRepository,
) UserUseCase {
	return &userUseCase{
		userRepo:     userRepo,
		distRepo:     distRepo,
		walletRepo:   walletRepo,
		walletTxRepo: walletTxRepo,
	}
}

// CreateUser 创建用户 + 自动维护三级分销节点 + 自动建钱包。
//
// 阶段 3 批次 3 流程：
//  1. 校验 parent_id（若非 0）→ 查 user_distributions 拿 parent 的 path + level
//  2. 算新用户 level = parent.level + 1（封顶 3）
//  3. 算新用户 path = parent.path + "/" + new_user_id（保存后回填）
//  4. 写 users + user_distributions + user_wallets
func (uc *userUseCase) CreateUser(ctx context.Context, u *entity.User) error {
	if u == nil {
		return pkgerrs.BadRequest("user data is required")
	}
	if strings.TrimSpace(u.OpenID) == "" {
		return pkgerrs.BadRequest("openid is required")
	}
	now := time.Now().Unix()
	u.Status = "active"
	if strings.TrimSpace(u.ReferralCode) == "" {
		u.ReferralCode = uuid.NewString()[:8]
	}
	if u.CreatedAt == 0 {
		u.CreatedAt = now
	}
	u.UpdatedAt = now

	// 三级分销：算 level / path
	parentPath := ""
	level := 0
	if u.ParentID > 0 {
		parentDist, err := uc.distRepo.GetByUserID(ctx, u.ParentID)
		if err != nil {
			return pkgerrs.Internal("find parent distribution: " + err.Error())
		}
		level = 1
		parentPath = strconv.FormatInt(u.ParentID, 10)
		if len(parentDist) > 0 {
			// 取 level 最大的祖先
			maxLevel := 0
			for _, d := range parentDist {
				if d.Level > maxLevel {
					maxLevel = d.Level
				}
				if d.Path != "" {
					parentPath = d.Path
				}
			}
			level = maxLevel + 1
		}
		if level > 3 {
			level = 3
		}
		u.Level = level
	}
	if creator, ok := uc.userRepo.(AtomicUserCreator); ok {
		if err := creator.CreateUserGraph(ctx, u, parentPath); err != nil {
			return pkgerrs.Internal("create user graph: " + err.Error())
		}
		return nil
	}

	// 兼容旧仓储及测试替身；生产仓储使用上面的原子写入。
	if u.ParentID > 0 {
		// 先写 user，拿到 ID 后回填 path
		if err := uc.userRepo.Create(ctx, u); err != nil {
			return pkgerrs.Internal("save user: " + err.Error())
		}
		newPath := parentPath + "/" + strconv.FormatInt(u.ID, 10)
		// 写分销节点
		dist := &entity.UserDistribution{
			UserID:     u.ID,
			ReferrerID: u.ParentID,
			Level:      level,
			Path:       newPath,
			CreatedAt:  now,
			UpdatedAt:  now,
		}
		if err := uc.distRepo.Create(ctx, dist); err != nil {
			return pkgerrs.Internal("save distribution: " + err.Error())
		}
	} else {
		if err := uc.userRepo.Create(ctx, u); err != nil {
			return pkgerrs.Internal("save user: " + err.Error())
		}
	}

	// 自动建钱包
	if err := uc.walletRepo.EnsureExists(ctx, u.ID); err != nil {
		// 钱包已存在（重复插入）忽略
		if !strings.Contains(err.Error(), "Duplicate") {
			return pkgerrs.Internal("ensure wallet: " + err.Error())
		}
	}
	return nil
}

// EnsureUserByOpenID 幂等确保微信用户存在；新用户及其分销路径、钱包由原子仓储创建。
func (uc *userUseCase) EnsureUserByOpenID(ctx context.Context, openid string) (*entity.User, error) {
	openid = strings.TrimSpace(openid)
	if openid == "" {
		return nil, pkgerrs.BadRequest("openid is required")
	}
	user, err := uc.userRepo.FindByOpenID(ctx, openid)
	if err != nil {
		return nil, pkgerrs.Internal("find user by openid: " + err.Error())
	}
	if user != nil {
		if user.DeletedAt != 0 {
			user.Status = "disabled"
			return user, nil
		}
		if user.Status != "active" {
			return user, nil
		}
		if err := uc.walletRepo.EnsureExists(ctx, user.ID); err != nil {
			return nil, pkgerrs.Internal("ensure existing user wallet: " + err.Error())
		}
		return user, nil
	}
	user = &entity.User{OpenID: openid, Status: "active"}
	if err := uc.CreateUser(ctx, user); err != nil {
		// 并发首次登录可能由另一个请求先创建唯一 openid；读取胜者记录实现幂等。
		created, findErr := uc.userRepo.FindByOpenID(ctx, openid)
		if findErr == nil && created != nil {
			return created, nil
		}
		return nil, err
	}
	return user, nil
}

func (uc *userUseCase) UpdateUser(ctx context.Context, u *entity.User) error {
	if u == nil || u.ID == 0 {
		return pkgerrs.BadRequest("invalid user payload")
	}
	u.UpdatedAt = time.Now().Unix()
	if err := uc.userRepo.Update(ctx, u); err != nil {
		return pkgerrs.Internal("update user: " + err.Error())
	}
	return nil
}

func (uc *userUseCase) DeleteUser(ctx context.Context, id int64) error {
	if id == 0 {
		return pkgerrs.BadRequest("user id is required")
	}
	return uc.userRepo.Delete(ctx, id)
}

func (uc *userUseCase) GetUser(ctx context.Context, id int64) (*entity.User, error) {
	if id == 0 {
		return nil, pkgerrs.BadRequest("user id is required")
	}
	return uc.userRepo.GetByID(ctx, id)
}

func (uc *userUseCase) ListUsers(ctx context.Context, offset, limit int) ([]*entity.User, error) {
	if limit <= 0 {
		limit = 20
	}
	return uc.userRepo.List(ctx, offset, limit)
}

// ListUsersWithFilter 阶段 4-4：keyword 模糊 + created_at DESC + total。
func (uc *userUseCase) ListUsersWithFilter(ctx context.Context, keyword string, offset, limit int) ([]*entity.User, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	return uc.userRepo.ListWithFilter(ctx, keyword, offset, limit)
}

func (uc *userUseCase) GetDistribution(ctx context.Context, userID int64) ([]*entity.UserDistribution, error) {
	if userID == 0 {
		return nil, pkgerrs.BadRequest("user id is required")
	}
	return uc.distRepo.GetAncestors(ctx, userID)
}

// GetWallet 查钱包，没记录返 NotFound 让调用方知道要建。
func (uc *userUseCase) GetWallet(ctx context.Context, userID int64) (*entity.UserWallet, error) {
	if userID == 0 {
		return nil, pkgerrs.BadRequest("user id is required")
	}
	w, err := uc.walletRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, pkgerrs.Internal("get wallet: " + err.Error())
	}
	if w == nil {
		return nil, pkgerrs.NotFound("wallet not found")
	}
	return w, nil
}

// IncWallet 在事务里累加余额 + 写一条流水。
//
// amount > 0 入账（credit），< 0 出账（debit）。
// 阶段 3 批次 3 简化版：仓库存余额 + 流水分两步，跨服务一致性靠批次 5 的事务消息兜底。
func (uc *userUseCase) IncWallet(ctx context.Context, userID int64, amount int64, bizType string, bizID int64, remark string) error {
	if userID == 0 {
		return pkgerrs.BadRequest("user id is required")
	}
	if amount == 0 {
		return nil
	}
	if atomicRepo, ok := uc.walletRepo.(AtomicWalletRepository); ok {
		if err := atomicRepo.ApplyTransaction(ctx, userID, amount, bizType, bizID, remark); err != nil {
			return pkgerrs.Internal("apply wallet transaction: " + err.Error())
		}
		return nil
	}

	// 兼容测试桩和旧仓储。
	if err := uc.walletRepo.IncBalance(ctx, userID, amount); err != nil {
		return pkgerrs.Internal("inc balance: " + err.Error())
	}
	ttype := "credit"
	if amount < 0 {
		ttype = "debit"
	}
	tx := &entity.WalletTransaction{
		UserID:    userID,
		Amount:    amount,
		Type:      ttype,
		BizType:   bizType,
		BizID:     bizID,
		Currency:  "CNY",
		Remark:    remark,
		CreatedAt: time.Now().Unix(),
	}
	if err := uc.walletTxRepo.Create(ctx, tx); err != nil {
		return pkgerrs.Internal("create wallet transaction: " + err.Error())
	}
	return nil
}
