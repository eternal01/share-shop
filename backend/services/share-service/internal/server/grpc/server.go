// Package grpc 实现 share-service 的 gRPC server。
//
// 阶段 3 批次 1：注入 biz.ShareUseCase，把 2 个 RPC 从 Unimplemented 切换到 usecase 调用。
// 阶段 3 批次 5 补 CalculateCommission 订阅 order.paid 事件真计算分佣。
package grpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	kratosgrpc "github.com/go-kratos/kratos/v2/transport/grpc"

	v1 "share-shop/services/share-service/api/proto/v1"
	"share-shop/services/share-service/internal/biz/entity"
	"share-shop/services/share-service/internal/biz/usecase"
)

// ShareServiceServer 实现 v1.ShareServiceServer 接口。
type ShareServiceServer struct {
	v1.UnimplementedShareServiceServer
	uc usecase.ShareUseCase
}

// NewShareServiceServer 构造 gRPC server，注入 usecase。
func NewShareServiceServer(uc usecase.ShareUseCase) *ShareServiceServer {
	return &ShareServiceServer{uc: uc}
}

// NewRegister 返回一个闭包，把 ShareServiceServer 注册到 Kratos gRPC server 上。
func NewRegister(server *ShareServiceServer) func(*kratosgrpc.Server) {
	return func(srv *kratosgrpc.Server) {
		if srv == nil || srv.Server == nil {
			return
		}
		v1.RegisterShareServiceServer(srv.Server, server)
	}
}

func (s *ShareServiceServer) CreateShare(ctx context.Context, req *v1.CreateShareRequest) (*v1.ShareReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	r := &entity.ShareRecord{
		ShareUserID: req.UserId,
		ProductID:   req.ProductId,
		Channel:     req.Channel,
	}
	if err := s.uc.CreateShareRecord(ctx, r); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return toShareReply(r), nil
}

func (s *ShareServiceServer) ResolveShare(ctx context.Context, req *v1.ResolveShareRequest) (*v1.ShareReply, error) {
	r, err := s.uc.GetShareRecord(ctx, req.GetShareToken())
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	return toShareReply(r), nil
}

func toShareReply(r *entity.ShareRecord) *v1.ShareReply {
	if r == nil {
		return &v1.ShareReply{}
	}
	return &v1.ShareReply{
		Id:         r.ID,
		UserId:     r.ShareUserID,
		ProductId:  r.ProductID,
		ShareToken: r.ShareToken,
		Channel:    r.Channel,
		ExpiresAt:  r.ExpiresAt,
		CreatedAt:  r.CreatedAt,
	}
}
