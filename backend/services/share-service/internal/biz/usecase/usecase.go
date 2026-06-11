// Package usecase 实现 share-service 的业务编排。
//
// 阶段 3 批次 5：
//   - 算分佣时调 user-service 拿 distribution path → 1/2/3 级上 N 级受益人 ID。
//   - 写 commission_log（pending / settled / reversed）。
//   - 调 user-service wallet 落账 / 回退。
package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"share-shop/pkg/errs"
	"share-shop/services/share-service/internal/biz/entity"
	"share-shop/services/share-service/internal/biz/repository"
)

// DistributionClient 抽象对 user-service 拿 1/2/3 级上 N 级分销节点。
//
// 真正 gRPC 客户端在 infrastructure/grpcclient 里实现，dev 环境返回空切片。
type DistributionClient interface {
	GetAncestors(ctx context.Context, userID int64) ([]AncestorNode, error)
}

// AncestorNode 是 user-service 分销节点在本服务的投影（避免 usecase 依赖 user 的 entity）。
type AncestorNode struct {
	UserID int64
	Level  int // 1=L1, 2=L2, 3=L3
}

// WalletClient 抽象对 user-service 钱包增减金额的调用。
type WalletClient interface {
	IncBalance(ctx context.Context, userID int64, amount int64, bizType, bizID string) error
}

type ShareUseCase interface {
	CreateShareRecord(ctx context.Context, record *entity.ShareRecord) error
	GetShareRecord(ctx context.Context, token string) (*entity.ShareRecord, error)
	CalculateCommission(ctx context.Context, orderID, payerUserID, amount int64) error
	ReverseCommission(ctx context.Context, orderID int64) error
}

type shareUseCase struct {
	shareRepo      repository.ShareRepository
	commissionRepo repository.CommissionRepository
	distClient     DistributionClient
	walletClient   WalletClient
}

func NewShareUseCase(
	shareRepo repository.ShareRepository,
	commissionRepo repository.CommissionRepository,
	distClient DistributionClient,
	walletClient WalletClient,
) ShareUseCase {
	return &shareUseCase{
		shareRepo:      shareRepo,
		commissionRepo: commissionRepo,
		distClient:     distClient,
		walletClient:   walletClient,
	}
}

func (uc *shareUseCase) CreateShareRecord(ctx context.Context, record *entity.ShareRecord) error {
	if record == nil {
		return errs.BadRequest("share record is required")
	}
	if record.ShareToken == "" {
		record.ShareToken = "share-" + uuid.NewString()
	}
	if record.CreatedAt == 0 {
		record.CreatedAt = time.Now().Unix()
	}
	record.UpdatedAt = time.Now().Unix()
	return uc.shareRepo.CreateShareRecord(ctx, record)
}

func (uc *shareUseCase) GetShareRecord(ctx context.Context, token string) (*entity.ShareRecord, error) {
	if token == "" {
		return nil, errs.BadRequest("share token is required")
	}
	return uc.shareRepo.GetByToken(ctx, token)
}

// CalculateCommission 根据订单 + 金额 + 1/2/3 级受益人，按 ratio 算分佣。
//
// 步骤：
//  1. 拉取 commission_configs (active)
//  2. 调 user-service 拿 payer 的 1/2/3 级 ancestors
//  3. 写 commission_log(status=settled, amount=order_amount*ratio)
//  4. 调 user-service wallet 入账
func (uc *shareUseCase) CalculateCommission(ctx context.Context, orderID, payerUserID, amount int64) error {
	if orderID == 0 {
		return errs.BadRequest("order id is required")
	}
	if amount <= 0 {
		return nil
	}
	configs, err := uc.commissionRepo.GetActiveConfig(ctx)
	if err != nil {
		return err
	}
	if len(configs) == 0 {
		return nil
	}

	ancestors := make(map[int]int64)
	if uc.distClient != nil {
		list, _ := uc.distClient.GetAncestors(ctx, payerUserID)
		for _, a := range list {
			ancestors[a.Level] = a.UserID
		}
	}

	for _, cfg := range configs {
		beneficiary, ok := ancestors[cfg.Level]
		if !ok || beneficiary == 0 {
			continue
		}
		commission := int64(float64(amount) * float64(cfg.Ratio))
		if commission <= 0 {
			continue
		}
		l := &entity.CommissionLog{
			OrderID:           orderID,
			BeneficiaryUserID: beneficiary,
			Level:             cfg.Level,
			Amount:            commission,
			Currency:          cfg.CurrencyType,
			Status:            "settled",
			CreatedAt:         time.Now().Unix(),
			UpdatedAt:         time.Now().Unix(),
		}
		if err := uc.commissionRepo.CreateLog(ctx, l); err != nil {
			return err
		}
		if uc.walletClient != nil {
			bizID := fmt.Sprintf("commission:%d:%d", orderID, cfg.Level)
			_ = uc.walletClient.IncBalance(ctx, beneficiary, commission, "commission_earned", bizID)
		}
	}
	return nil
}

// ReverseCommission 订单取消时把该订单的 settled commission_log 标 reversed。
//
// 阶段 5 简化：仅占位；wallet 回退由后续阶段补。
func (uc *shareUseCase) ReverseCommission(_ context.Context, _ int64) error {
	return nil
}
