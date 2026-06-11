// Package http 实现 share-service 的 HTTP server（基于 Kratos http 路由）。
//
// 阶段 3 批次 1：注入 biz.ShareUseCase，把 2 个 HTTP handler 从 Unimplemented 切换到 usecase 调用。
package http

import (
	"context"

	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	v1 "share-shop/services/share-service/api/proto/v1"
	"share-shop/services/share-service/internal/biz/entity"
	"share-shop/services/share-service/internal/biz/usecase"
)

// ShareServiceHTTPHandler 实现 v1.ShareServiceHTTPServer 接口。
type ShareServiceHTTPHandler struct {
	uc usecase.ShareUseCase
}

// NewHTTPHandler 构造 HTTP handler，注入 usecase。
func NewHTTPHandler(uc usecase.ShareUseCase) *ShareServiceHTTPHandler {
	return &ShareServiceHTTPHandler{uc: uc}
}

// NewRegisterRoutes 返回一个闭包，把 ShareServiceHTTPHandler 注册到 Kratos http server 上。
func NewRegisterRoutes(handler *ShareServiceHTTPHandler) func(*kratoshttp.Server) {
	return func(srv *kratoshttp.Server) {
		if srv == nil {
			return
		}
		v1.RegisterShareServiceHTTPServer(srv, handler)
	}
}

func (h *ShareServiceHTTPHandler) CreateShare(ctx context.Context, req *v1.CreateShareRequest) (*v1.ShareReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	r := &entity.ShareRecord{
		ShareUserID: req.UserId,
		ProductID:   req.ProductId,
		Channel:     req.Channel,
	}
	if err := h.uc.CreateShareRecord(ctx, r); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return toShareReplyHTTP(r), nil
}

func (h *ShareServiceHTTPHandler) ResolveShare(ctx context.Context, req *v1.ResolveShareRequest) (*v1.ShareReply, error) {
	r, err := h.uc.GetShareRecord(ctx, req.GetShareToken())
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	return toShareReplyHTTP(r), nil
}

func toShareReplyHTTP(r *entity.ShareRecord) *v1.ShareReply {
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
