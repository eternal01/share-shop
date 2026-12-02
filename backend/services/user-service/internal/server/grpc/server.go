// Package grpc 实现 user-service 的 gRPC server。
//
// 阶段 3 批次 1：注入 biz.UserUseCase，把 6 个 RPC 从 Unimplemented 切换到 usecase 调用。
// 阶段 3 批次 3 补三级分销真业务 + 钱包事务。
package grpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	kratosgrpc "github.com/go-kratos/kratos/v2/transport/grpc"

	v1 "share-shop/services/user-service/api/proto/v1"
	"share-shop/services/user-service/internal/biz/entity"
	"share-shop/services/user-service/internal/biz/usecase"
)

// UserServiceServer 实现 v1.UserServiceServer 接口。
type UserServiceServer struct {
	v1.UnimplementedUserServiceServer
	uc usecase.UserUseCase
}

// NewUserServiceServer 构造 gRPC server，注入 usecase。
func NewUserServiceServer(uc usecase.UserUseCase) *UserServiceServer {
	return &UserServiceServer{uc: uc}
}

// NewRegister 返回一个闭包，把 UserServiceServer 注册到 Kratos gRPC server 上。
func NewRegister(server *UserServiceServer) func(*kratosgrpc.Server) {
	return func(srv *kratosgrpc.Server) {
		if srv == nil || srv.Server == nil {
			return
		}
		v1.RegisterUserServiceServer(srv.Server, server)
	}
}

// CreateUser 阶段 3 批次 1 透传 usecase.CreateUser；批次 3 补真业务。
func (s *UserServiceServer) CreateUser(ctx context.Context, req *v1.CreateUserRequest) (*v1.UserReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	u := &entity.User{
		OpenID:   req.Openid,
		Mobile:   req.Mobile,
		Nickname: req.Nickname,
		ParentID: req.ParentId,
	}
	if err := s.uc.CreateUser(ctx, u); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return toUserReply(u), nil
}

func (s *UserServiceServer) GetUser(ctx context.Context, req *v1.GetUserRequest) (*v1.UserReply, error) {
	u, err := s.uc.GetUser(ctx, req.GetId())
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	return toUserReply(u), nil
}

func (s *UserServiceServer) UpdateUser(ctx context.Context, req *v1.UpdateUserRequest) (*v1.UserReply, error) {
	u := &entity.User{
		ID:       req.GetId(),
		Mobile:   req.Mobile,
		Nickname: req.Nickname,
		ParentID: req.ParentId,
	}
	if err := s.uc.UpdateUser(ctx, u); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return toUserReply(u), nil
}

func (s *UserServiceServer) DeleteUser(ctx context.Context, req *v1.DeleteUserRequest) (*v1.DeleteReply, error) {
	if err := s.uc.DeleteUser(ctx, req.GetId()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &v1.DeleteReply{Success: true}, nil
}

func (s *UserServiceServer) ListUsers(ctx context.Context, req *v1.ListUsersRequest) (*v1.ListUsersReply, error) {
	page := int(req.GetPage())
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * int(req.GetPageSize())
	// 阶段 4-4：把 keyword 透传进 usecase，仓储层负责模糊匹配 + created_at DESC。
	users, total, err := s.uc.ListUsersWithFilter(ctx, req.GetKeyword(), offset, int(req.GetPageSize()))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &v1.ListUsersReply{Total: total}
	for _, u := range users {
		reply.Users = append(reply.Users, toUserReply(u))
	}
	return reply, nil
}

func (s *UserServiceServer) GetDistribution(ctx context.Context, req *v1.GetDistributionRequest) (*v1.DistributionReply, error) {
	ds, err := s.uc.GetDistribution(ctx, req.GetId())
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

func (s *UserServiceServer) EnsureUserByOpenID(ctx context.Context, req *v1.EnsureUserByOpenIDRequest) (*v1.EnsureUserByOpenIDReply, error) {
	if req == nil || req.GetOpenid() == "" {
		return nil, status.Error(codes.InvalidArgument, "openid is required")
	}
	user, err := s.uc.EnsureUserByOpenID(ctx, req.GetOpenid())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &v1.EnsureUserByOpenIDReply{UserId: user.ID, Status: user.Status}, nil
}

func (s *UserServiceServer) AdjustWallet(ctx context.Context, req *v1.AdjustWalletRequest) (*v1.WalletReply, error) {
	if req == nil || req.GetUserId() == 0 || req.GetAmount() == 0 || req.GetBizType() == "" || req.GetBizId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id, amount, biz_type and biz_id are required")
	}
	if err := s.uc.IncWallet(ctx, req.GetUserId(), req.GetAmount(), req.GetBizType(), req.GetBizId(), req.GetRemark()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	wallet, err := s.uc.GetWallet(ctx, req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &v1.WalletReply{UserId: wallet.UserID, Balance: wallet.Balance, Currency: wallet.Currency}, nil
}

// toUserReply entity.User → v1.UserReply。
func toUserReply(u *entity.User) *v1.UserReply {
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
