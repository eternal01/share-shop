// Package grpcclient 实现 share-service 对 user-service 的分销查询调用。
package grpcclient

import (
	"context"
	"errors"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"share-shop/pkg/svcauth"
	"share-shop/services/share-service/internal/biz/usecase"
	userv1 "share-shop/services/user-service/api/proto/v1"
)

// UserClient 暴露 share-service 所需的用户域能力。
type UserClient struct {
	client userv1.UserServiceClient
}

// NewUserClient 创建真实 gRPC 客户端；地址为空时保留开发环境降级模式。
func NewUserClient(addr string, issuer *svcauth.Issuer) *UserClient {
	if addr == "" {
		return &UserClient{}
	}
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if issuer != nil {
		opts = append(opts, grpc.WithUnaryInterceptor(svcauth.UnaryClientInterceptor(issuer)))
	}
	conn, err := grpc.Dial(addr, opts...)
	if err != nil {
		log.Printf("[user-client] dial %s: %v", addr, err)
		return &UserClient{}
	}
	return &UserClient{client: userv1.NewUserServiceClient(conn)}
}

// GetAncestors 查询距离付款用户最近的三级推荐人。
func (c *UserClient) GetAncestors(ctx context.Context, userID int64) ([]usecase.AncestorNode, error) {
	if userID == 0 {
		return nil, errors.New("user id is required")
	}
	if c == nil || c.client == nil {
		return nil, errors.New("user service client is not configured")
	}
	callCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	reply, err := c.client.GetDistribution(callCtx, &userv1.GetDistributionRequest{Id: userID})
	if err != nil {
		return nil, err
	}
	out := make([]usecase.AncestorNode, 0, len(reply.GetNodes()))
	for _, node := range reply.GetNodes() {
		if node.GetUserId() == 0 || node.GetLevel() < 1 || node.GetLevel() > 3 {
			continue
		}
		out = append(out, usecase.AncestorNode{UserID: node.GetUserId(), Level: int(node.GetLevel())})
	}
	return out, nil
}

// IncBalance 调用仅限内部 gRPC 的幂等钱包调整接口。
func (c *UserClient) IncBalance(ctx context.Context, userID, amount int64, bizType string, bizID int64) error {
	if c == nil || c.client == nil {
		return errors.New("user service client is not configured")
	}
	callCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_, err := c.client.AdjustWallet(callCtx, &userv1.AdjustWalletRequest{
		UserId:  userID,
		Amount:  amount,
		BizType: bizType,
		BizId:   bizID,
		Remark:  "distribution commission",
	})
	return err
}
