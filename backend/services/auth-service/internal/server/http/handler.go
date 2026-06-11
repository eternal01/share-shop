// Package http 实现 auth-service 的 HTTP server（基于 Kratos http 路由）。
//
// 阶段 3 批次 1 改造：注入 biz.AuthUseCase，把 WxLogin / Login / RefreshToken
// 三个 HTTP handler 从 Unimplemented 切换到 usecase 调用。
// 阶段 3 批次 2：handler 把 usecase 错误通过 grpc 包内的 ToGRPCCode 转成 gRPC code error，
// Kratos HTTP server 内部再用 codes.HTTPStatus 从 gRPC code 转 HTTP 状态码。
package http

import (
	"context"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"

	pkgerrs "share-shop/pkg/errs"
	v1 "share-shop/services/auth-service/api/proto/v1"
	"share-shop/services/auth-service/internal/biz/entity"
	"share-shop/services/auth-service/internal/biz/usecase"
)

// AuthServiceHTTPHandler 实现 v1.AuthServiceHTTPServer 接口。
type AuthServiceHTTPHandler struct {
	uc usecase.AuthUseCase
}

// NewHTTPHandler 构造 HTTP handler，注入 usecase。
func NewHTTPHandler(uc usecase.AuthUseCase) *AuthServiceHTTPHandler {
	return &AuthServiceHTTPHandler{uc: uc}
}

// NewRegisterRoutes 返回一个闭包，把 AuthServiceHTTPHandler 注册到 Kratos http server 上。
func NewRegisterRoutes(handler *AuthServiceHTTPHandler) func(*kratoshttp.Server) {
	return func(srv *kratoshttp.Server) {
		if srv == nil {
			return
		}
		v1.RegisterAuthServiceHTTPServer(srv, handler)
	}
}

// WxLogin HTTP 实现。
func (h *AuthServiceHTTPHandler) WxLogin(ctx context.Context, req *v1.WxLoginRequest) (*v1.AuthReply, error) {
	if req == nil || req.Code == "" {
		return nil, badRequest("code is required")
	}
	tok, err := h.uc.WXLogin(ctx, req.Code)
	if err != nil {
		return nil, toHTTPError(err)
	}
	return toAuthReplyHTTP(tok, "user"), nil
}

// Login HTTP 实现。
func (h *AuthServiceHTTPHandler) Login(ctx context.Context, req *v1.LoginRequest) (*v1.AuthReply, error) {
	if req == nil || req.Username == "" || req.Password == "" {
		return nil, badRequest("username and password are required")
	}
	tok, err := h.uc.Login(ctx, req.Username, req.Password)
	if err != nil {
		return nil, toHTTPError(err)
	}
	return toAuthReplyHTTP(tok, tok.Role), nil
}

// RefreshToken HTTP 实现。
func (h *AuthServiceHTTPHandler) RefreshToken(ctx context.Context, req *v1.RefreshRequest) (*v1.AuthReply, error) {
	if req == nil || req.RefreshToken == "" {
		return nil, badRequest("refresh_token is required")
	}
	tok, err := h.uc.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, toHTTPError(err)
	}
	return toAuthReplyHTTP(tok, tok.Role), nil
}

func toAuthReplyHTTP(tok *entity.AuthToken, role string) *v1.AuthReply {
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

func badRequest(msg string) error {
	return status.Error(codes.InvalidArgument, msg)
}

// toHTTPError 把 usecase 错误（含 *pkgerrs.Error）映射到 gRPC code，Kratos HTTP server 内部会再转 HTTP 状态码。
func toHTTPError(err error) error {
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
	case pkgerrs.ReasonUnauthorized, pkgerrs.ReasonTokenExpired, pkgerrs.ReasonInvalidPassword, pkgerrs.ReasonWxLoginFailed:
		return status.Error(codes.Unauthenticated, be.Message)
	case pkgerrs.ReasonForbidden:
		return status.Error(codes.PermissionDenied, be.Message)
	case pkgerrs.ReasonNotFound:
		return status.Error(codes.NotFound, be.Message)
	default:
		msg := be.Message
		if !strings.HasPrefix(msg, be.Reason) {
			msg = be.Reason + ": " + msg
		}
		return status.Error(codes.Internal, msg)
	}
}
