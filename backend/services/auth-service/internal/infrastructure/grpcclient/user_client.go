// Package grpcclient implements auth-service calls into user-service.
package grpcclient

import (
	"context"
	"errors"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"share-shop/pkg/svcauth"
	"share-shop/services/auth-service/internal/biz/entity"
	userv1 "share-shop/services/user-service/api/proto/v1"
)

type UserClient struct {
	client userv1.UserServiceClient
}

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
		return &UserClient{}
	}
	return &UserClient{client: userv1.NewUserServiceClient(conn)}
}

func (c *UserClient) EnsureUserByOpenID(ctx context.Context, openid string) (*entity.User, error) {
	if c == nil || c.client == nil {
		return nil, errors.New("user service client is not configured")
	}
	callCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	reply, err := c.client.EnsureUserByOpenID(callCtx, &userv1.EnsureUserByOpenIDRequest{Openid: openid})
	if err != nil {
		return nil, err
	}
	if reply.GetUserId() == 0 {
		return nil, errors.New("user service returned empty user id")
	}
	return &entity.User{ID: reply.GetUserId(), OpenID: openid, Status: reply.GetStatus()}, nil
}
