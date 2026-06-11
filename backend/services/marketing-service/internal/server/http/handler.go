// Package http 实现 marketing-service 的 HTTP server（基于 Kratos http 路由）。
//
// 阶段 3 批次 1：注入 biz.MarketingUseCase，把 GetHotRecommendations 从 Unimplemented 切换到 usecase 调用。
package http

import (
	"context"

	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	v1 "share-shop/services/marketing-service/api/proto/v1"
	"share-shop/services/marketing-service/internal/biz/entity"
	"share-shop/services/marketing-service/internal/biz/usecase"
)

// MarketingServiceHTTPHandler 实现 v1.MarketingServiceHTTPServer 接口。
type MarketingServiceHTTPHandler struct {
	uc usecase.MarketingUseCase
}

// NewHTTPHandler 构造 HTTP handler，注入 usecase。
func NewHTTPHandler(uc usecase.MarketingUseCase) *MarketingServiceHTTPHandler {
	return &MarketingServiceHTTPHandler{uc: uc}
}

// NewRegisterRoutes 返回一个闭包，把 MarketingServiceHTTPHandler 注册到 Kratos http server 上。
func NewRegisterRoutes(handler *MarketingServiceHTTPHandler) func(*kratoshttp.Server) {
	return func(srv *kratoshttp.Server) {
		if srv == nil {
			return
		}
		v1.RegisterMarketingServiceHTTPServer(srv, handler)
	}
}

func (h *MarketingServiceHTTPHandler) GetHotRecommendations(ctx context.Context, req *v1.RecommendationRequest) (*v1.HotReply, error) {
	recs, err := h.uc.GetHotRecommendations(ctx, int(req.GetCount()))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &v1.HotReply{}
	for _, r := range recs {
		reply.Products = append(reply.Products, toRecommendationHTTP(r))
	}
	return reply, nil
}

func toRecommendationHTTP(r *entity.Recommendation) *v1.Recommendation {
	if r == nil {
		return &v1.Recommendation{}
	}
	return &v1.Recommendation{
		ProductId: r.ProductID,
		Score:     int64(r.Score),
		Reason:    r.Reason,
	}
}
