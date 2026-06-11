// Package grpc 实现 gateway-service 的 gRPC server。
//
// 阶段 3 批次 5：注入 JWT manager + rate limiter + forwarder。
package grpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	kratosgrpc "github.com/go-kratos/kratos/v2/transport/grpc"

	v1 "share-shop/services/gateway-service/api/proto/v1"
	"share-shop/services/gateway-service/internal/biz/usecase"
)

// GatewayServiceServer 实现 v1.GatewayServiceServer 接口。
type GatewayServiceServer struct {
	v1.UnimplementedGatewayServiceServer
	uc usecase.GatewayUseCase
}

func NewGatewayServiceServer(uc usecase.GatewayUseCase) *GatewayServiceServer {
	return &GatewayServiceServer{uc: uc}
}

func NewRegister(server *GatewayServiceServer) func(*kratosgrpc.Server) {
	return func(srv *kratosgrpc.Server) {
		if srv == nil || srv.Server == nil {
			return
		}
		v1.RegisterGatewayServiceServer(srv.Server, server)
	}
}

func (s *GatewayServiceServer) Route(ctx context.Context, req *v1.RouteRequest) (*v1.RouteReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	// token 从 header "authorization" 拿
	token := req.GetHeaders()["authorization"]
	statusCode, body, err := s.uc.ForwardRequest(ctx, req.GetPath(), req.GetMethod(), req.GetBody(), token)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &v1.RouteReply{Status: int32(statusCode), Body: body}
	for k, v := range req.GetHeaders() {
		reply.Headers[k] = v
	}
	return reply, nil
}
