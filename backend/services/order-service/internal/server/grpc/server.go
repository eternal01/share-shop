// Package grpc 实现 order-service 的 gRPC server。
//
// 阶段 3 批次 4：注入 biz.OrderUseCase，做状态机 + 跨服务调 product + 发 outbox 事件。
// 阶段 7-2：注入 *idempotency.Manager，对 CreateOrder / PaymentCallback 做幂等保护。
package grpc

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	kratosgrpc "github.com/go-kratos/kratos/v2/transport/grpc"

	"share-shop/pkg/idempotency"
	v1 "share-shop/services/order-service/api/proto/v1"
	"share-shop/services/order-service/internal/biz/entity"
	"share-shop/services/order-service/internal/biz/usecase"
)

// OrderServiceServer 实现 v1.OrderServiceServer 接口。
type OrderServiceServer struct {
	v1.UnimplementedOrderServiceServer
	uc   usecase.OrderUseCase
	idem *idempotency.Manager // 阶段 7-2；nil = 退化直跑
}

func NewOrderServiceServer(uc usecase.OrderUseCase) *OrderServiceServer {
	return &OrderServiceServer{uc: uc}
}

// NewOrderServiceServerWithIdem 阶段 7-2 入口：把 idempotency manager 注入。
func NewOrderServiceServerWithIdem(uc usecase.OrderUseCase, m *idempotency.Manager) *OrderServiceServer {
	return &OrderServiceServer{uc: uc, idem: m}
}

func NewRegister(server *OrderServiceServer) func(*kratosgrpc.Server) {
	return func(srv *kratosgrpc.Server) {
		if srv == nil || srv.Server == nil {
			return
		}
		v1.RegisterOrderServiceServer(srv.Server, server)
	}
}

func (s *OrderServiceServer) CreateOrder(ctx context.Context, req *v1.CreateOrderRequest) (*v1.OrderReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	reply := &v1.OrderReply{}
	err := s.wrapperIdempotent(ctx, "POST /api/v1/orders", req, reply, func(ctx context.Context) (proto.Message, error) {
		order := &entity.Order{
			UserID:         req.UserId,
			IdempotencyKey: idempotencyKeyFromCtx(ctx),
			TotalAmount:    req.TotalAmount,
			PayAmount:      req.PayAmount,
			ShareToken:     req.ShareToken,
		}
		items := make([]*entity.OrderItem, 0, len(req.Items))
		for _, it := range req.Items {
			items = append(items, &entity.OrderItem{
				ProductID: it.ProductId,
				Quantity:  int(it.Quantity),
				UnitPrice: it.UnitPrice,
			})
		}
		if err := s.uc.CreateOrder(ctx, order, items); err != nil {
			return nil, toGRPCErr(err)
		}
		return toOrderReply(order, items), nil
	})
	if err != nil {
		// ErrInconsistentKey → 业务方改 key
		if errors.Is(err, idempotency.ErrInconsistentKey) {
			return nil, status.Error(codes.FailedPrecondition, "idempotency-key reused with different request body")
		}
		if _, ok := status.FromError(err); ok {
			return nil, err // 已是 gRPC status
		}
		return nil, toGRPCErr(err)
	}
	return reply, nil
}

func (s *OrderServiceServer) GetOrder(ctx context.Context, req *v1.GetOrderRequest) (*v1.OrderReply, error) {
	order, err := s.uc.GetOrder(ctx, req.GetId())
	if err != nil {
		return nil, toGRPCErr(err)
	}
	if order == nil {
		return nil, status.Error(codes.NotFound, "order not found")
	}
	items, _ := s.uc.GetOrderItems(ctx, order.ID)
	return toOrderReply(order, items), nil
}

func (s *OrderServiceServer) ListOrders(ctx context.Context, req *v1.ListOrdersRequest) (*v1.ListOrdersReply, error) {
	page := int(req.GetPage())
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * int(req.GetPageSize())
	orders, err := s.uc.ListOrdersByUser(ctx, req.GetUserId(), offset, int(req.GetPageSize()))
	if err != nil {
		return nil, toGRPCErr(err)
	}
	reply := &v1.ListOrdersReply{Total: int64(len(orders))}
	for _, o := range orders {
		reply.Orders = append(reply.Orders, toOrderReply(o, nil))
	}
	return reply, nil
}

func (s *OrderServiceServer) CancelOrder(ctx context.Context, req *v1.CancelOrderRequest) (*v1.OrderReply, error) {
	if err := s.uc.CancelOrder(ctx, req.GetId()); err != nil {
		return nil, toGRPCErr(err)
	}
	order, err := s.uc.GetOrder(ctx, req.GetId())
	if err != nil {
		return nil, toGRPCErr(err)
	}
	items, _ := s.uc.GetOrderItems(ctx, order.ID)
	return toOrderReply(order, items), nil
}

// MarkPaid 阶段 4-7：服务端主动 mark paid（管理后台 / 内部 RPC）。
func (s *OrderServiceServer) MarkPaid(ctx context.Context, req *v1.MarkPaidRequest) (*v1.OrderReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if err := s.uc.MarkPaid(ctx, req.GetId()); err != nil {
		return nil, toGRPCErr(err)
	}
	order, err := s.uc.GetOrder(ctx, req.GetId())
	if err != nil {
		return nil, toGRPCErr(err)
	}
	items, _ := s.uc.GetOrderItems(ctx, order.ID)
	return toOrderReply(order, items), nil
}

// PaymentCallback 阶段 4-7：真支付网关回调。
//
// 阶段 7-2：加幂等 — 支付网关重试是常态，order_no + amount 同样的回调必须
// 永远只走一次 MarkPaid。
//
// 复用 usecase.PaymentCallback：验签 → 金额 → 状态 → MarkPaid（发 order.paid）。
func (s *OrderServiceServer) PaymentCallback(ctx context.Context, req *v1.PaymentCallbackRequest) (*v1.PaymentCallbackReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	reply := &v1.PaymentCallbackReply{}
	err := s.wrapperIdempotent(ctx, "POST /api/v1/orders/PaymentCallback", req, reply, func(ctx context.Context) (proto.Message, error) {
		id, parseErr := strconv.ParseInt(strings.TrimSpace(req.GetOrderNo()), 10, 64)
		if parseErr != nil {
			// 非法 order_no 不是 5xx，是业务 4xx
			return &v1.PaymentCallbackReply{Accepted: false, Reason: "invalid order_no"}, nil
		}
		accepted, reason, err := s.uc.PaymentCallback(ctx, usecase.PaymentCallbackPayload{
			Provider:   req.GetProvider(),
			OrderID:    id,
			PaymentRef: req.GetPaymentRef(),
			Amount:     req.GetAmount(),
			PaidAt:     req.GetPaidAt(),
			Status:     req.GetStatus(),
			Signature:  req.GetSignature(),
		})
		if err != nil && !accepted {
			return nil, toGRPCErr(err)
		}
		return &v1.PaymentCallbackReply{Accepted: accepted, Reason: reason}, nil
	})
	if err != nil {
		if errors.Is(err, idempotency.ErrInconsistentKey) {
			return nil, status.Error(codes.FailedPrecondition, "idempotency-key reused with different request body")
		}
		return nil, err
	}
	return reply, nil
}

func toOrderReply(o *entity.Order, items []*entity.OrderItem) *v1.OrderReply {
	if o == nil {
		return &v1.OrderReply{}
	}
	reply := &v1.OrderReply{
		Id:          o.ID,
		UserId:      o.UserID,
		Status:      o.Status,
		TotalAmount: o.TotalAmount,
		PayAmount:   o.PayAmount,
		ShareToken:  o.ShareToken,
		CreatedAt:   o.CreatedAt,
		UpdatedAt:   o.UpdatedAt,
	}
	for _, it := range items {
		reply.Items = append(reply.Items, &v1.OrderItem{
			ProductId: it.ProductID,
			Quantity:  int32(it.Quantity),
			UnitPrice: it.UnitPrice,
		})
	}
	return reply
}
