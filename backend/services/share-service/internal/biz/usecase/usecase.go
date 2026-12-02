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
	IncBalance(ctx context.Context, userID int64, amount int64, bizType string, bizID int64) error
}

type ShareUseCase interface {
	CreateShareRecord(ctx context.Context, record *entity.ShareRecord) error
	GetShareRecord(ctx context.Context, token string) (*entity.ShareRecord, error)
	CalculateCommission(ctx context.Context, orderID, payerUserID, amount int64) error
	ReverseCommission(ctx context.Context, orderID int64) error
	ProcessOrderPaid(ctx context.Context, eventID string, orderID, payerUserID, amount int64) error
	ProcessOrderCancelled(ctx context.Context, eventID string, orderID int64) error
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
func (uc *shareUseCase) ProcessOrderPaid(ctx context.Context, eventID string, orderID, payerUserID, amount int64) error {
	return uc.processEvent(ctx, eventID, func() error {
		return uc.CalculateCommission(ctx, orderID, payerUserID, amount)
	})
}

func (uc *shareUseCase) ProcessOrderCancelled(ctx context.Context, eventID string, orderID int64) error {
	return uc.processEvent(ctx, eventID, func() error {
		return uc.ReverseCommission(ctx, orderID)
	})
}

func (uc *shareUseCase) processEvent(ctx context.Context, eventID string, process func() error) error {
	if eventID == "" {
		return process()
	}
	const consumerName = "share-service"
	processed, err := uc.commissionRepo.IsEventProcessed(ctx, consumerName, eventID)
	if err != nil {
		return err
	}
	if processed {
		return nil
	}
	if err := process(); err != nil {
		return err
	}
	return uc.commissionRepo.MarkEventProcessed(ctx, consumerName, eventID)
}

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
		list, err := uc.distClient.GetAncestors(ctx, payerUserID)
		if err != nil {
			return err
		}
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
		if uc.walletClient != nil {
			bizType := fmt.Sprintf("commission_earned_l%d", cfg.Level)
			if err := uc.walletClient.IncBalance(ctx, beneficiary, commission, bizType, orderID); err != nil {
				return err
			}
		}
		if err := uc.commissionRepo.CreateLog(ctx, l); err != nil {
			return err
		}
	}
	return nil
}

// ReverseCommission 幂等扣回已结算佣金，再把分佣流水标记为 reversed。
func (uc *shareUseCase) ReverseCommission(ctx context.Context, orderID int64) error {
	if orderID == 0 {
		return errs.BadRequest("order id is required")
	}
	logs, err := uc.commissionRepo.ListSettledByOrder(ctx, orderID)
	if err != nil {
		return err
	}
	for _, log := range logs {
		if uc.walletClient != nil {
			bizType := fmt.Sprintf("commission_reversed_l%d", log.Level)
			if err := uc.walletClient.IncBalance(ctx, log.BeneficiaryUserID, -log.Amount, bizType, orderID); err != nil {
				return err
			}
		}
		if err := uc.commissionRepo.MarkReversed(ctx, log.ID); err != nil {
			return err
		}
	}
	return nil
}
