// Package http 实现 order-service 的 HTTP server（基于 Kratos http 路由）。
//
// 阶段 3 批次 4：与 gRPC handler 共享同一 OrderUseCase。
package http

import (
	"context"
	"strconv"
	"strings"

	"github.com/go-kratos/kratos/v2/transport"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	v1 "share-shop/services/order-service/api/proto/v1"
	"share-shop/services/order-service/internal/biz/entity"
	"share-shop/services/order-service/internal/biz/usecase"
)

// OrderServiceHTTPHandler 实现 v1.OrderServiceHTTPServer 接口。
type OrderServiceHTTPHandler struct {
	uc usecase.OrderUseCase
}

func NewHTTPHandler(uc usecase.OrderUseCase) *OrderServiceHTTPHandler {
	return &OrderServiceHTTPHandler{uc: uc}
}

func NewRegisterRoutes(handler *OrderServiceHTTPHandler) func(*kratoshttp.Server) {
	return func(srv *kratoshttp.Server) {
		if srv == nil {
			return
		}
		v1.RegisterOrderServiceHTTPServer(srv, handler)
	}
}

func (h *OrderServiceHTTPHandler) CreateOrder(ctx context.Context, req *v1.CreateOrderRequest) (*v1.OrderReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	identityID, role, ok := requestIdentity(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "gateway identity is required")
	}
	userID := req.UserId
	if role != "admin" {
		userID = identityID
	}
	idempotencyKey := ""
	if tr, ok := transport.FromServerContext(ctx); ok {
		idempotencyKey = tr.RequestHeader().Get("Idempotency-Key")
	}
	order := &entity.Order{
		UserID:         userID,
		IdempotencyKey: idempotencyKey,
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
	if err := h.uc.CreateOrder(ctx, order, items); err != nil {
		return nil, toHTTPError(err)
	}
	return toOrderReplyHTTP(order, items), nil
}

func (h *OrderServiceHTTPHandler) GetOrder(ctx context.Context, req *v1.GetOrderRequest) (*v1.OrderReply, error) {
	order, err := h.uc.GetOrder(ctx, req.GetId())
	if err != nil {
		return nil, toHTTPError(err)
	}
	if order == nil {
		return nil, status.Error(codes.NotFound, "order not found")
	}
	if err := authorizeOrderOwner(ctx, order); err != nil {
		return nil, err
	}
	items, _ := h.uc.GetOrderItems(ctx, order.ID)
	return toOrderReplyHTTP(order, items), nil
}

func (h *OrderServiceHTTPHandler) ListOrders(ctx context.Context, req *v1.ListOrdersRequest) (*v1.ListOrdersReply, error) {
	page := int(req.GetPage())
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * int(req.GetPageSize())
	identityID, role, ok := requestIdentity(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "gateway identity is required")
	}
	userID := req.GetUserId()
	if role != "admin" {
		userID = identityID
	}
	orders, err := h.uc.ListOrdersByUser(ctx, userID, offset, int(req.GetPageSize()))
	if err != nil {
		return nil, toHTTPError(err)
	}
	reply := &v1.ListOrdersReply{Total: int64(len(orders))}
	for _, o := range orders {
		reply.Orders = append(reply.Orders, toOrderReplyHTTP(o, nil))
	}
	return reply, nil
}

func (h *OrderServiceHTTPHandler) CancelOrder(ctx context.Context, req *v1.CancelOrderRequest) (*v1.OrderReply, error) {
	current, err := h.uc.GetOrder(ctx, req.GetId())
	if err != nil {
		return nil, toHTTPError(err)
	}
	if err := authorizeOrderOwner(ctx, current); err != nil {
		return nil, err
	}
	if err := h.uc.CancelOrder(ctx, req.GetId()); err != nil {
		return nil, toHTTPError(err)
	}
	order, err := h.uc.GetOrder(ctx, req.GetId())
	if err != nil {
		return nil, toHTTPError(err)
	}
	items, _ := h.uc.GetOrderItems(ctx, order.ID)
	return toOrderReplyHTTP(order, items), nil
}

// MarkPaid 阶段 4-7：与 gRPC handler 共享 usecase.MarkPaid。
func (h *OrderServiceHTTPHandler) MarkPaid(ctx context.Context, req *v1.MarkPaidRequest) (*v1.OrderReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	_, role, ok := requestIdentity(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "gateway identity is required")
	}
	if role != "admin" {
		return nil, status.Error(codes.PermissionDenied, "admin role required")
	}
	if err := h.uc.MarkPaid(ctx, req.GetId()); err != nil {
		return nil, toHTTPError(err)
	}
	order, err := h.uc.GetOrder(ctx, req.GetId())
	if err != nil {
		return nil, toHTTPError(err)
	}
	items, _ := h.uc.GetOrderItems(ctx, order.ID)
	return toOrderReplyHTTP(order, items), nil
}

// PaymentCallback 阶段 4-7：与 gRPC handler 共享 usecase.PaymentCallback。
func (h *OrderServiceHTTPHandler) PaymentCallback(ctx context.Context, req *v1.PaymentCallbackRequest) (*v1.PaymentCallbackReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	id, parseErr := strconv.ParseInt(strings.TrimSpace(req.GetOrderNo()), 10, 64)
	if parseErr != nil {
		return &v1.PaymentCallbackReply{Accepted: false, Reason: "invalid order_no"}, nil
	}
	accepted, reason, err := h.uc.PaymentCallback(ctx, usecase.PaymentCallbackPayload{
		Provider:   req.GetProvider(),
		OrderID:    id,
		PaymentRef: req.GetPaymentRef(),
		Amount:     req.GetAmount(),
		PaidAt:     req.GetPaidAt(),
		Status:     req.GetStatus(),
		Signature:  req.GetSignature(),
	})
	if err != nil && !accepted {
		return nil, toHTTPError(err)
	}
	return &v1.PaymentCallbackReply{Accepted: accepted, Reason: reason}, nil
}

func requestIdentity(ctx context.Context) (int64, string, bool) {
	tr, ok := transport.FromServerContext(ctx)
	if !ok {
		return 0, "", false
	}
	userID, err := strconv.ParseInt(tr.RequestHeader().Get("X-User-Id"), 10, 64)
	if err != nil || userID == 0 {
		return 0, "", false
	}
	return userID, tr.RequestHeader().Get("X-User-Role"), true
}

func authorizeOrderOwner(ctx context.Context, order *entity.Order) error {
	if order == nil {
		return status.Error(codes.NotFound, "order not found")
	}
	userID, role, ok := requestIdentity(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "gateway identity is required")
	}
	if role != "admin" && order.UserID != userID {
		return status.Error(codes.PermissionDenied, "order does not belong to current user")
	}
	return nil
}

func toOrderReplyHTTP(o *entity.Order, items []*entity.OrderItem) *v1.OrderReply {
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
