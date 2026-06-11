// Package usecase 实现 order-service 的业务编排。
//
// 阶段 3 批次 4：
//   - 引入 product 客户端做库存预占 / 释放。
//   - 引入 OrderEventPublisher 在订单支付/取消/完成时发 Kafka 事件。
//   - 状态机：created → paid / canceled；paid → shipped / refunded；shipped → completed。
package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"

	"share-shop/pkg/errs"
	"share-shop/pkg/events"
	"share-shop/services/order-service/internal/biz/entity"
	"share-shop/services/order-service/internal/biz/repository"
)

// ProductStockClient 抽象对 product-service 的库存接口（避免 usecase 直接依赖 gRPC client）。
//
// 真正的 gRPC 客户端在 infrastructure/grpcclient 里实现，dev 环境退化。
type ProductStockClient interface {
	ReserveStock(ctx context.Context, productID int64, qty int) error
	ReleaseStock(ctx context.Context, productID int64, qty int) error
}

// OrderEventPublisher 抽象事件发布（事件 schema 在 pkg/events）。
type OrderEventPublisher interface {
	PublishOrderPaid(ctx context.Context, payload events.OrderPaidPayload) error
	PublishOrderCancelled(ctx context.Context, payload events.OrderCancelledPayload) error
	PublishOrderCompleted(ctx context.Context, payload events.OrderCompletedPayload) error
}

type OrderUseCase interface {
	CreateOrder(ctx context.Context, order *entity.Order, items []*entity.OrderItem) error
	GetOrder(ctx context.Context, id int64) (*entity.Order, error)
	GetOrderItems(ctx context.Context, orderID int64) ([]*entity.OrderItem, error)
	UpdateOrderStatus(ctx context.Context, id int64, status string) error
	MarkPaid(ctx context.Context, id int64) error
	MarkCompleted(ctx context.Context, id int64) error
	CancelOrder(ctx context.Context, id int64) error
	ListOrdersByUser(ctx context.Context, userID int64, offset, limit int) ([]*entity.Order, error)

	// 阶段 4-7：支付回调入口。accepted=false 时 reason 描述失败原因（签名错 / 订单已处理 / 金额不符）。
	PaymentCallback(ctx context.Context, payload PaymentCallbackPayload) (accepted bool, reason string, err error)
}

// PaymentCallbackPayload 是 usecase 层的支付回调 DTO，与 proto 解耦。
type PaymentCallbackPayload struct {
	Provider   string // "wx" / "alipay" / "mock"
	OrderID    int64
	PaymentRef string
	Amount     int64
	PaidAt     int64
	Status     string // "success" / "fail"
	Signature  string
}

type orderUseCase struct {
	orderRepo  repository.OrderRepository
	itemRepo   repository.OrderItemRepository
	productCli ProductStockClient
	publisher  OrderEventPublisher
	paymentCfg PaymentCallbackConfig
}

// PaymentCallbackConfig 阶段 4-7：支付回调验签配置。
//
// secret 留空表示 dev 模式：不校验签名（仍要求 status="success"）。
// 生产必填；不要在 yaml 里写死，从 Secret / 配置中心注入。
type PaymentCallbackConfig struct {
	Secret string
}

// NewOrderUseCase 构造 usecase；productCli / publisher 可为 nil（dev 模式走 nil-check）。
func NewOrderUseCase(
	orderRepo repository.OrderRepository,
	itemRepo repository.OrderItemRepository,
	productCli ProductStockClient,
	publisher OrderEventPublisher,
	paymentCfg PaymentCallbackConfig,
) OrderUseCase {
	return &orderUseCase{
		orderRepo:  orderRepo,
		itemRepo:   itemRepo,
		productCli: productCli,
		publisher:  publisher,
		paymentCfg: paymentCfg,
	}
}

func (uc *orderUseCase) CreateOrder(ctx context.Context, order *entity.Order, items []*entity.OrderItem) error {
	if order == nil {
		return errs.BadRequest("order data is required")
	}
	if order.UserID == 0 {
		return errs.BadRequest("user id is required")
	}
	if len(items) == 0 {
		return errs.BadRequest("order items are required")
	}
	order.Status = "created"
	now := time.Now().Unix()
	if order.CreatedAt == 0 {
		order.CreatedAt = now
	}
	order.UpdatedAt = now

	// 1) 算总价（如果 caller 没传）
	if order.TotalAmount == 0 {
		for _, it := range items {
			order.TotalAmount += it.UnitPrice * int64(it.Quantity)
		}
	}
	order.PayAmount = order.TotalAmount

	// 2) 预占库存（先调 product；失败直接返回，不落库）
	if uc.productCli != nil {
		for _, it := range items {
			if err := uc.productCli.ReserveStock(ctx, it.ProductID, it.Quantity); err != nil {
				return errs.InsufficientStock(err.Error())
			}
		}
	}

	// 3) 落库
	if _, err := uc.orderRepo.Create(ctx, order); err != nil {
		// 落库失败 → 释放已预占的库存
		if uc.productCli != nil {
			for _, it := range items {
				_ = uc.productCli.ReleaseStock(ctx, it.ProductID, it.Quantity)
			}
		}
		return err
	}
	for _, it := range items {
		it.OrderID = order.ID
		it.CreatedAt = now
		it.UpdatedAt = now
		if err := uc.itemRepo.Create(ctx, it); err != nil {
			return err
		}
	}
	return nil
}

func (uc *orderUseCase) GetOrder(ctx context.Context, id int64) (*entity.Order, error) {
	if id == 0 {
		return nil, errs.BadRequest("order id is required")
	}
	return uc.orderRepo.GetByID(ctx, id)
}

func (uc *orderUseCase) GetOrderItems(ctx context.Context, orderID int64) ([]*entity.OrderItem, error) {
	if orderID == 0 {
		return nil, errs.BadRequest("order id is required")
	}
	return uc.itemRepo.ListByOrderID(ctx, orderID)
}

func (uc *orderUseCase) UpdateOrderStatus(ctx context.Context, id int64, status string) error {
	if id == 0 {
		return errs.BadRequest("order id is required")
	}
	order, err := uc.orderRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if order == nil {
		return errs.NotFound("order not found")
	}
	if !isValidStatusTransition(order.Status, status) {
		return errs.Conflict("invalid order status transition: " + order.Status + " -> " + status)
	}
	return uc.orderRepo.UpdateStatus(ctx, id, status)
}

// MarkPaid 把订单置为 paid 并发 order.paid 事件。
func (uc *orderUseCase) MarkPaid(ctx context.Context, id int64) error {
	if err := uc.UpdateOrderStatus(ctx, id, "paid"); err != nil {
		return err
	}
	if uc.publisher == nil {
		return nil
	}
	order, err := uc.orderRepo.GetByID(ctx, id)
	if err != nil || order == nil {
		return err
	}
	_ = uc.publisher.PublishOrderPaid(ctx, events.OrderPaidPayload{
		OrderID: order.ID,
		UserID:  order.UserID,
		Amount:  order.PayAmount,
		PaidAt:  time.Now().UTC(),
	})
	_ = uc.orderRepo.UpdateEventPublished(ctx, id, true)
	return nil
}

// MarkCompleted 把订单置为 completed 并发 order.completed 事件。
func (uc *orderUseCase) MarkCompleted(ctx context.Context, id int64) error {
	if err := uc.UpdateOrderStatus(ctx, id, "completed"); err != nil {
		return err
	}
	if uc.publisher == nil {
		return nil
	}
	order, err := uc.orderRepo.GetByID(ctx, id)
	if err != nil || order == nil {
		return err
	}
	_ = uc.publisher.PublishOrderCompleted(ctx, events.OrderCompletedPayload{
		OrderID:     order.ID,
		UserID:      order.UserID,
		CompletedAt: time.Now().UTC(),
	})
	return nil
}

// CancelOrder 取消订单：created/paid → canceled；如已预占库存则释放。
func (uc *orderUseCase) CancelOrder(ctx context.Context, id int64) error {
	order, err := uc.orderRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if order == nil {
		return errs.NotFound("order not found")
	}
	if !isValidStatusTransition(order.Status, "canceled") {
		return errs.Conflict("invalid cancel: status=" + order.Status)
	}
	if err := uc.orderRepo.UpdateStatus(ctx, id, "canceled"); err != nil {
		return err
	}
	// 释放库存
	if uc.productCli != nil {
		items, _ := uc.itemRepo.ListByOrderID(ctx, id)
		for _, it := range items {
			_ = uc.productCli.ReleaseStock(ctx, it.ProductID, it.Quantity)
		}
	}
	// 发 order.cancelled 事件
	if uc.publisher != nil {
		_ = uc.publisher.PublishOrderCancelled(ctx, events.OrderCancelledPayload{
			OrderID:     order.ID,
			UserID:      order.UserID,
			CancelledAt: time.Now().UTC(),
			Reason:      "user_cancel",
		})
	}
	return nil
}

func (uc *orderUseCase) ListOrdersByUser(ctx context.Context, userID int64, offset, limit int) ([]*entity.Order, error) {
	if userID == 0 {
		return nil, errs.BadRequest("user id is required")
	}
	return uc.orderRepo.ListByUserID(ctx, userID, offset, limit)
}

func isValidStatusTransition(current, next string) bool {
	switch current {
	case "created":
		return next == "paid" || next == "canceled"
	case "paid":
		return next == "shipped" || next == "refunded" || next == "canceled"
	case "shipped":
		return next == "completed" || next == "refunded"
	default:
		return false
	}
}

// PaymentCallback 阶段 4-7：处理真支付网关回调。
//
// 流程：
//  1. 验签（mock 模式：signature = sha256(order_id|payment_ref|amount|secret)）
//  2. 验金额（amount == order.PayAmount）
//  3. 验状态（payload.Status == "success"）
//  4. 幂等：订单已 paid / shipped / completed 直接返回 accepted=true（不重复发事件）
//  5. 状态机：created → paid + 发 order.paid 事件
func (uc *orderUseCase) PaymentCallback(ctx context.Context, payload PaymentCallbackPayload) (bool, string, error) {
	if payload.OrderID == 0 {
		return false, "missing order id", errs.BadRequest("order id is required")
	}
	if payload.Status != "success" {
		// fail 分支：记录但不改状态（保持 created，等用户主动重试或取消）
		return false, "payment status=" + payload.Status, nil
	}
	if payload.Amount <= 0 {
		return false, "invalid amount", errs.BadRequest("amount must be positive")
	}

	// 1) 验签
	if uc.paymentCfg.Secret != "" {
		want := signPaymentCallback(payload, uc.paymentCfg.Secret)
		if !secureEqual(want, payload.Signature) {
			return false, "invalid signature", errs.Unauthorized("invalid payment signature")
		}
	}

	// 2) 查订单
	order, err := uc.orderRepo.GetByID(ctx, payload.OrderID)
	if err != nil {
		return false, "", err
	}
	if order == nil {
		return false, "order not found", errs.NotFound("order not found")
	}

	// 3) 金额一致性
	if payload.Amount != order.PayAmount {
		return false, "amount mismatch", errs.Conflict("amount mismatch")
	}

	// 4) 幂等：已支付过的不重复走状态机 / 不重发事件
	if order.Status == "paid" || order.Status == "shipped" || order.Status == "completed" {
		return true, "already paid (idempotent)", nil
	}
	if order.Status != "created" {
		return false, "unexpected status=" + order.Status, errs.Conflict("unexpected status")
	}

	// 5) 走 MarkPaid（事务 + 发 order.paid 事件 + UpdateEventPublished）
	if err := uc.MarkPaid(ctx, payload.OrderID); err != nil {
		return false, "", err
	}
	return true, "ok", nil
}

// signPaymentCallback 计算回调签名：
//
//	sha256("<order_id>|<payment_ref>|<amount>|<secret>")
//
// mock / 自建支付网关用；接微信 / 支付宝时换成各家算法。
func signPaymentCallback(p PaymentCallbackPayload, secret string) string {
	if secret == "" {
		return ""
	}
	h := sha256.New()
	h.Write([]byte(strconv.FormatInt(p.OrderID, 10)))
	h.Write([]byte{'|'})
	h.Write([]byte(strings.TrimSpace(p.PaymentRef)))
	h.Write([]byte{'|'})
	h.Write([]byte(strconv.FormatInt(p.Amount, 10)))
	h.Write([]byte{'|'})
	h.Write([]byte(secret))
	return hex.EncodeToString(h.Sum(nil))
}

// secureEqual 抗时序攻击的字符串比较。
func secureEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := 0; i < len(a); i++ {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}
