// Package grpc 实现 marketing-service 的 gRPC server。
//
// 阶段 3 批次 1：注入 biz.MarketingUseCase，把 GetHotRecommendations 从 Unimplemented 切换到 usecase 调用。
// 阶段 3 批次 5 补订阅 order.paid + Redis 缓存热点。
package grpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	kratosgrpc "github.com/go-kratos/kratos/v2/transport/grpc"

	v1 "share-shop/services/marketing-service/api/proto/v1"
	"share-shop/services/marketing-service/internal/biz/entity"
	"share-shop/services/marketing-service/internal/biz/usecase"
)

// MarketingServiceServer 实现 v1.MarketingServiceServer 接口。
type MarketingServiceServer struct {
	v1.UnimplementedMarketingServiceServer
	uc usecase.MarketingUseCase
}

// NewMarketingServiceServer 构造 gRPC server，注入 usecase。
func NewMarketingServiceServer(uc usecase.MarketingUseCase) *MarketingServiceServer {
	return &MarketingServiceServer{uc: uc}
}

// NewRegister 返回一个闭包，把 MarketingServiceServer 注册到 Kratos gRPC server 上。
func NewRegister(server *MarketingServiceServer) func(*kratosgrpc.Server) {
	return func(srv *kratosgrpc.Server) {
		if srv == nil || srv.Server == nil {
			return
		}
		v1.RegisterMarketingServiceServer(srv.Server, server)
	}
}

func (s *MarketingServiceServer) GetHotRecommendations(ctx context.Context, req *v1.RecommendationRequest) (*v1.HotReply, error) {
	recs, err := s.uc.GetHotRecommendations(ctx, int(req.GetCount()))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &v1.HotReply{}
	for _, r := range recs {
		reply.Products = append(reply.Products, toRecommendation(r))
	}
	return reply, nil
}

func toRecommendation(r *entity.Recommendation) *v1.Recommendation {
	if r == nil {
		return &v1.Recommendation{}
	}
	return &v1.Recommendation{
		ProductId: r.ProductID,
		// product_name 批次 5 跨服务调 product-service 拿
		Score:  int64(r.Score),
		Reason: r.Reason,
	}
}
