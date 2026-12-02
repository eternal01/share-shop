// Package http 实现 user-service 的 HTTP server（基于 Kratos http 路由）。
//
// 阶段 3 批次 1：注入 biz.UserUseCase，把 6 个 HTTP handler 从 Unimplemented 切换到 usecase 调用。
package http

import (
	"context"

	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	v1 "share-shop/services/user-service/api/proto/v1"
	"share-shop/services/user-service/internal/biz/entity"
	"share-shop/services/user-service/internal/biz/usecase"
)

// UserServiceHTTPHandler 实现 v1.UserServiceHTTPServer 接口。
type UserServiceHTTPHandler struct {
	uc usecase.UserUseCase
}

// NewHTTPHandler 构造 HTTP handler，注入 usecase。
func NewHTTPHandler(uc usecase.UserUseCase) *UserServiceHTTPHandler {
	return &UserServiceHTTPHandler{uc: uc}
}

// NewRegisterRoutes 返回一个闭包，把 UserServiceHTTPHandler 注册到 Kratos http server 上。
func NewRegisterRoutes(handler *UserServiceHTTPHandler) func(*kratoshttp.Server) {
	return func(srv *kratoshttp.Server) {
		if srv == nil {
			return
		}
		v1.RegisterUserServiceHTTPServer(srv, handler)
	}
}

func (h *UserServiceHTTPHandler) CreateUser(ctx context.Context, req *v1.CreateUserRequest) (*v1.UserReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	u := &entity.User{
		OpenID:   req.Openid,
		Mobile:   req.Mobile,
		Nickname: req.Nickname,
		ParentID: req.ParentId,
	}
	if err := h.uc.CreateUser(ctx, u); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return toUserReplyHTTP(u), nil
}

func (h *UserServiceHTTPHandler) GetUser(ctx context.Context, req *v1.GetUserRequest) (*v1.UserReply, error) {
	u, err := h.uc.GetUser(ctx, req.GetId())
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	return toUserReplyHTTP(u), nil
}

func (h *UserServiceHTTPHandler) UpdateUser(ctx context.Context, req *v1.UpdateUserRequest) (*v1.UserReply, error) {
	u := &entity.User{
		ID:       req.GetId(),
		Mobile:   req.Mobile,
		Nickname: req.Nickname,
		ParentID: req.ParentId,
	}
	if err := h.uc.UpdateUser(ctx, u); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return toUserReplyHTTP(u), nil
}

func (h *UserServiceHTTPHandler) DeleteUser(ctx context.Context, req *v1.DeleteUserRequest) (*v1.DeleteReply, error) {
	if err := h.uc.DeleteUser(ctx, req.GetId()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &v1.DeleteReply{Success: true}, nil
}

func (h *UserServiceHTTPHandler) ListUsers(ctx context.Context, req *v1.ListUsersRequest) (*v1.ListUsersReply, error) {
	page := int(req.GetPage())
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * int(req.GetPageSize())
	// 阶段 4-4：keyword 透传 + 用真实 total 替换 len()。
	users, total, err := h.uc.ListUsersWithFilter(ctx, req.GetKeyword(), offset, int(req.GetPageSize()))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &v1.ListUsersReply{Total: total}
	for _, u := range users {
		reply.Users = append(reply.Users, toUserReplyHTTP(u))
	}
	return reply, nil
}

func (h *UserServiceHTTPHandler) GetDistribution(ctx context.Context, req *v1.GetDistributionRequest) (*v1.DistributionReply, error) {
	ds, err := h.uc.GetDistribution(ctx, req.GetId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &v1.DistributionReply{UserId: req.GetId()}
	for _, d := range ds {
		reply.Nodes = append(reply.Nodes, &v1.DistributionNode{
			UserId: d.UserID,
			Level:  int32(d.Level),
		})
	}
	return reply, nil
}

func toUserReplyHTTP(u *entity.User) *v1.UserReply {
	if u == nil {
		return &v1.UserReply{}
	}
	return &v1.UserReply{
		Id:        u.ID,
		Openid:    u.OpenID,
		Mobile:    u.Mobile,
		Nickname:  u.Nickname,
		Level:     int32(u.Level),
		ParentId:  u.ParentID,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}
