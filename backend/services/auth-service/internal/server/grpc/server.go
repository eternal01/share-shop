// Package grpc 实现 auth-service 的 gRPC server。
//
// 阶段 3 批次 1 改造（audit 4.1-2 / 4.3-12）：
//   - 注入 biz.AuthUseCase，把 WxLogin / Login / RefreshToken 三个 RPC
//     从"Unimplemented 兜底"切换到真实业务调用。
//
// 阶段 3 批次 2：
//   - handler 把 usecase 返回的 *errs.Error 映射到对应 gRPC code
//     （Unauthorized / Forbidden / NotFound / InvalidArgument 等）。
//   - AuthReply.RefreshToken / Role 字段从 entity.AuthToken 直接出。
package grpc

import (
	"context"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	kratosgrpc "github.com/go-kratos/kratos/v2/transport/grpc"

	pkgerrs "share-shop/pkg/errs"
	v1 "share-shop/services/auth-service/api/proto/v1"
	"share-shop/services/auth-service/internal/biz/entity"
	"share-shop/services/auth-service/internal/biz/usecase"
)

// AuthServiceServer 实现 v1.AuthServiceServer 接口。
type AuthServiceServer struct {
	v1.UnimplementedAuthServiceServer
	uc usecase.AuthUseCase
}

// NewAuthServiceServer 构造 gRPC server，注入 biz usecase。
func NewAuthServiceServer(uc usecase.AuthUseCase) *AuthServiceServer {
	return &AuthServiceServer{uc: uc}
}

// NewRegister 返回一个闭包，把 AuthServiceServer 注册到 Kratos gRPC server 上。
func NewRegister(server *AuthServiceServer) func(*kratosgrpc.Server) {
	return func(srv *kratosgrpc.Server) {
		if srv == nil || srv.Server == nil {
			return
		}
		v1.RegisterAuthServiceServer(srv.Server, server)
	}
}

// WxLogin 微信小程序登录：code → openid → 签发 token。
func (s *AuthServiceServer) WxLogin(ctx context.Context, req *v1.WxLoginRequest) (*v1.AuthReply, error) {
	if req == nil || req.Code == "" {
		return nil, status.Error(codes.InvalidArgument, "code is required")
	}
	tok, err := s.uc.WXLogin(ctx, req.Code)
	if err != nil {
		return nil, toGRPCCode(err)
	}
	return toAuthReply(tok, "user"), nil
}

// Login 管理员账号密码登录（bcrypt）。
func (s *AuthServiceServer) Login(ctx context.Context, req *v1.LoginRequest) (*v1.AuthReply, error) {
	if req == nil || req.Username == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "username and password are required")
	}
	tok, err := s.uc.Login(ctx, req.Username, req.Password)
	if err != nil {
		return nil, toGRPCCode(err)
	}
	return toAuthReply(tok, tok.Role), nil
}

// RefreshToken 走 usecase.RefreshToken（verify + Redis 轮换）。
func (s *AuthServiceServer) RefreshToken(ctx context.Context, req *v1.RefreshRequest) (*v1.AuthReply, error) {
	if req == nil || req.RefreshToken == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh_token is required")
	}
	tok, err := s.uc.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, toGRPCCode(err)
	}
	return toAuthReply(tok, tok.Role), nil
}

// toAuthReply 把 entity.AuthToken 翻译成 proto AuthReply。
func toAuthReply(tok *entity.AuthToken, role string) *v1.AuthReply {
	if tok == nil {
		return &v1.AuthReply{Role: role}
	}
	if role == "" {
		role = tok.Role
	}
	return &v1.AuthReply{
		Token:        tok.Token,
		RefreshToken: tok.RefreshToken,
		ExpiresIn:    tok.ExpiresAt,
		UserId:       tok.UserID,
		Role:         role,
	}
}

// toGRPCCode 把 *errs.Error / 普通 error 映射到 gRPC code。
//
// pkg/errs 的 Reason 常量对应到标准 gRPC code；
// 普通 error 兜底返 codes.Internal。
func toGRPCCode(err error) error {
	if err == nil {
		return nil
	}
	be, ok := err.(*pkgerrs.Error)
	if !ok {
		return status.Error(codes.Internal, err.Error())
	}
	switch be.Reason {
	case pkgerrs.ReasonBadRequest:
		return status.Error(codes.InvalidArgument, be.Message)
	case pkgerrs.ReasonUnauthorized, pkgerrs.ReasonTokenExpired, pkgerrs.ReasonInvalidPassword:
		return status.Error(codes.Unauthenticated, be.Message)
	case pkgerrs.ReasonForbidden:
		return status.Error(codes.PermissionDenied, be.Message)
	case pkgerrs.ReasonNotFound:
		return status.Error(codes.NotFound, be.Message)
	case pkgerrs.ReasonWxLoginFailed:
		return status.Error(codes.Unauthenticated, be.Message)
	default:
		msg := be.Message
		if !strings.HasPrefix(msg, be.Reason) {
			msg = be.Reason + ": " + msg
		}
		return status.Error(codes.Internal, msg)
	}
}
