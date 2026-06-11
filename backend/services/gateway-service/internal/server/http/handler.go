// Package http 实现 gateway-service 的 HTTP server（基于 Kratos http 路由）。
//
// 阶段 3 批次 5：与 gRPC handler 共享同一 GatewayUseCase，token 从 header 拿。
package http

import (
	"context"

	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	v1 "share-shop/services/gateway-service/api/proto/v1"
	"share-shop/services/gateway-service/internal/biz/usecase"
)

// GatewayServiceHTTPHandler 实现 v1.GatewayServiceHTTPServer 接口。
type GatewayServiceHTTPHandler struct {
	uc usecase.GatewayUseCase
}

func NewHTTPHandler(uc usecase.GatewayUseCase) *GatewayServiceHTTPHandler {
	return &GatewayServiceHTTPHandler{uc: uc}
}

func NewRegisterRoutes(handler *GatewayServiceHTTPHandler) func(*kratoshttp.Server) {
	return func(srv *kratoshttp.Server) {
		if srv == nil {
			return
		}
		v1.RegisterGatewayServiceHTTPServer(srv, handler)
	}
}

func (h *GatewayServiceHTTPHandler) Route(ctx context.Context, req *v1.RouteRequest) (*v1.RouteReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	token := req.GetHeaders()["authorization"]
	statusCode, body, err := h.uc.ForwardRequest(ctx, req.GetPath(), req.GetMethod(), req.GetBody(), token)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &v1.RouteReply{Status: int32(statusCode), Body: body}
	for k, v := range req.GetHeaders() {
		reply.Headers[k] = v
	}
	return reply, nil
}
