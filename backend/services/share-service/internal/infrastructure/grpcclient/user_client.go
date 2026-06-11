// Package grpcclient 收拢 share-service 对 user-service 的 gRPC 调用（dev fallback）。
//
// 阶段 3 批次 5：只暴露 share 用到的两个能力：拿 ancestors、调 wallet 落账。
// 真正连 user-service 的 client 在阶段 6 接入；本批次走 dev 桩，确保链路不阻塞启动。
package grpcclient

import (
	"context"
	"log"

	"share-shop/services/share-service/internal/biz/usecase"
)

// UserClient 抽象对 user-service 的调用。
type UserClient struct {
	enabled bool
}

// NewUserClient 构造 UserClient（dev 模式 enabled=false，所有调用打日志返回零值）。
func NewUserClient(_ string) *UserClient {
	return &UserClient{enabled: false}
}

// GetAncestors 实现 usecase.DistributionClient（dev 模式返空切片）。
func (c *UserClient) GetAncestors(_ context.Context, userID int64) ([]usecase.AncestorNode, error) {
	if c.enabled {
		// 阶段 6: 调 user-service 真 gRPC GetDistribution
	}
	log.Printf("[dev-user-client] GetAncestors user_id=%d (no-op)", userID)
	return nil, nil
}

// IncBalance 实现 usecase.WalletClient（dev 模式 noop）。
func (c *UserClient) IncBalance(_ context.Context, userID, amount int64, bizType, bizID string) error {
	log.Printf("[dev-user-client] IncBalance user_id=%d amount=%d biz_type=%s biz_id=%s (no-op)", userID, amount, bizType, bizID)
	return nil
}
