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
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"share-shop/pkg/errs"
	"share-shop/pkg/events"
	pkgmq "share-shop/pkg/mq"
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

// ReservationStockClient supports retry-safe inventory operations.
type ReservationStockClient interface {
	ReserveStockWithID(ctx context.Context, productID int64, qty int, reservationID string) (created bool, err error)
	ReleaseStockWithID(ctx context.Context, productID int64, qty int, reservationID string) error
}

// ProductPriceClient 由真实 product-service 适配器实现，用于以服务端商品价格覆盖客户端报价。
type ProductPriceClient interface {
	GetProductPrice(ctx context.Context, productID int64) (int64, error)
}

// OrderEventPublisher 抽象事件发布（事件 schema 在 pkg/events）。
type OrderEventPublisher interface {
	PublishOrderPaid(ctx context.Context, payload events.OrderPaidPayload) error
	PublishOrderCancelled(ctx context.Context, payload events.OrderCancelledPayload) error
	PublishOrderCompleted(ctx context.Context, payload events.OrderCompletedPayload) error
}

// AtomicOrderCreator 由支持事务的持久化仓储实现，保证订单主表和明细要么全部写入、要么全部回滚。
// 内存仓储等旧实现未实现该接口时，CreateOrder 保持兼容并走逐条写入路径。
// IdempotentOrderCreator persists and resolves durable create-order keys.
type IdempotentOrderCreator interface {
	FindByIdempotencyKey(ctx context.Context, userID int64, key string) (*entity.Order, error)
	CreateWithItemsIdempotent(ctx context.Context, order *entity.Order, items []*entity.OrderItem) (created bool, err error)
}

type AtomicOrderCreator interface {
	CreateWithItems(ctx context.Context, order *entity.Order, items []*entity.OrderItem) error
}

// OrderOutboxWriter 在同一数据库事务中完成状态转换和 outbox 写入。
type OrderOutboxWriter interface {
	TransitionWithOutbox(ctx context.Context, orderID int64, expectedStatus, nextStatus string, msg pkgmq.Message) error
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
	for _, item := range items {
		if item == nil || item.ProductID == 0 || item.Quantity <= 0 {
			return errs.BadRequest("invalid order item")
		}
	}
	order.IdempotencyKey = strings.TrimSpace(order.IdempotencyKey)
	if len(order.IdempotencyKey) > 128 {
		return errs.BadRequest("idempotency key exceeds 128 characters")
	}
	if order.IdempotencyKey != "" {
		order.RequestHash = orderRequestHash(order.UserID, order.ShareToken, items)
		if repo, ok := uc.orderRepo.(IdempotentOrderCreator); ok {
			existing, err := repo.FindByIdempotencyKey(ctx, order.UserID, order.IdempotencyKey)
			if err != nil {
				return errs.Internal("lookup idempotent order: " + err.Error())
			}
			if existing != nil {
				if existing.RequestHash != order.RequestHash {
					return errs.Conflict("idempotency key reused with different order items")
				}
				*order = *existing
				return uc.restoreExistingItems(ctx, items, existing.ID)
			}
		}
	}
	if order.ReservationID == "" {
		if order.IdempotencyKey != "" {
			order.ReservationID = uuid.NewSHA1(uuid.NameSpaceURL, []byte(strconv.FormatInt(order.UserID, 10)+":"+order.IdempotencyKey)).String()
		} else {
			order.ReservationID = uuid.NewString()
		}
	}
	for i, item := range items {
		if item.StockReservationID == "" {
			item.StockReservationID = order.ReservationID + ":" + strconv.Itoa(i)
		}
	}
	order.Status = "created"
	now := time.Now().Unix()
	if order.CreatedAt == 0 {
		order.CreatedAt = now
	}
	order.UpdatedAt = now

	// 1) 始终以服务端价格重新计算订单金额，不能信任客户端传入的单价和总价。
	order.TotalAmount = 0
	priceClient, hasPriceClient := uc.productCli.(ProductPriceClient)
	for _, it := range items {
		if it == nil || it.ProductID == 0 || it.Quantity <= 0 {
			return errs.BadRequest("invalid order item")
		}
		if hasPriceClient {
			price, err := priceClient.GetProductPrice(ctx, it.ProductID)
			if err != nil {
				return err
			}
			if price <= 0 {
				return errs.BadRequest("product price must be positive")
			}
			it.UnitPrice = price
		}
		if it.UnitPrice <= 0 {
			return errs.BadRequest("unit price must be positive")
		}
		order.TotalAmount += it.UnitPrice * int64(it.Quantity)
	}
	order.PayAmount = order.TotalAmount

	// 2) 预占库存；只补偿本次新建的 reservation，避免释放并发重试共享的预占。
	newReservations := make([]*entity.OrderItem, 0, len(items))
	if uc.productCli != nil {
		for _, it := range items {
			if reservationClient, ok := uc.productCli.(ReservationStockClient); ok {
				created, err := reservationClient.ReserveStockWithID(ctx, it.ProductID, it.Quantity, it.StockReservationID)
				if err != nil {
					if compensationErr := uc.releaseReservedStock(ctx, newReservations); compensationErr != nil {
						return errs.Internal("stock reservation failed and compensation failed: " + compensationErr.Error())
					}
					return errs.InsufficientStock(err.Error())
				}
				if created {
					newReservations = append(newReservations, it)
				}
			} else {
				if err := uc.productCli.ReserveStock(ctx, it.ProductID, it.Quantity); err != nil {
					if compensationErr := uc.releaseReservedStock(ctx, newReservations); compensationErr != nil {
						return errs.Internal("stock reservation failed and compensation failed: " + compensationErr.Error())
					}
					return errs.InsufficientStock(err.Error())
				}
				newReservations = append(newReservations, it)
			}
		}
	}

	// 3) 落库。重复并发请求共享 reservation ID，失败方不能释放胜者使用的预占。
	if order.IdempotencyKey != "" {
		if creator, ok := uc.orderRepo.(IdempotentOrderCreator); ok {
			created, err := creator.CreateWithItemsIdempotent(ctx, order, items)
			if err != nil {
				if compensationErr := uc.releaseReservedStock(ctx, newReservations); compensationErr != nil {
					return errs.Internal("idempotent order persistence failed and stock compensation failed: " + compensationErr.Error())
				}
				if errors.Is(err, repository.ErrIdempotencyConflict) {
					return errs.Conflict("idempotency key reused with different order items")
				}
				return err
			}
			if !created {
				return uc.restoreExistingItems(ctx, items, order.ID)
			}
			return nil
		}
	}
	if creator, ok := uc.orderRepo.(AtomicOrderCreator); ok {
		if err := creator.CreateWithItems(ctx, order, items); err != nil {
			if compensationErr := uc.releaseReservedStock(ctx, newReservations); compensationErr != nil {
				return errs.Internal("order persistence failed and stock compensation failed: " + compensationErr.Error())
			}
			return err
		}
		return nil
	}

	// 兼容内存仓储和测试桩。
	if _, err := uc.orderRepo.Create(ctx, order); err != nil {
		if compensationErr := uc.releaseReservedStock(ctx, newReservations); compensationErr != nil {
			return errs.Internal("order persistence failed and stock compensation failed: " + compensationErr.Error())
		}
		return err
	}
	for _, it := range items {
		it.OrderID = order.ID
		it.CreatedAt = now
		it.UpdatedAt = now
		if err := uc.itemRepo.Create(ctx, it); err != nil {
			if compensationErr := uc.releaseReservedStock(ctx, newReservations); compensationErr != nil {
				return errs.Internal("order item persistence failed and stock compensation failed: " + compensationErr.Error())
			}
			return err
		}
	}
	return nil
}

func orderRequestHash(userID int64, shareToken string, items []*entity.OrderItem) string {
	type itemFingerprint struct {
		ProductID int64 `json:"product_id"`
		Quantity  int   `json:"quantity"`
	}
	body := struct {
		UserID     int64             `json:"user_id"`
		ShareToken string            `json:"share_token"`
		Items      []itemFingerprint `json:"items"`
	}{UserID: userID, ShareToken: shareToken, Items: make([]itemFingerprint, 0, len(items))}
	for _, item := range items {
		body.Items = append(body.Items, itemFingerprint{ProductID: item.ProductID, Quantity: item.Quantity})
	}
	encoded, _ := json.Marshal(body)
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:])
}

func (uc *orderUseCase) restoreExistingItems(ctx context.Context, targetItems []*entity.OrderItem, orderID int64) error {
	existingItems, err := uc.itemRepo.ListByOrderID(ctx, orderID)
	if err != nil {
		return errs.Internal("load existing order items: " + err.Error())
	}
	if len(existingItems) != len(targetItems) {
		return errs.Internal("existing idempotent order item count mismatch")
	}
	for i, existing := range existingItems {
		*targetItems[i] = *existing
	}
	return nil
}

func (uc *orderUseCase) releaseReservedStock(ctx context.Context, items []*entity.OrderItem) error {
	if uc.productCli == nil {
		return nil
	}
	var releaseErrors []error
	for _, it := range items {
		var err error
		if reservationClient, ok := uc.productCli.(ReservationStockClient); ok && it.StockReservationID != "" {
			err = reservationClient.ReleaseStockWithID(ctx, it.ProductID, it.Quantity, it.StockReservationID)
		} else {
			err = uc.productCli.ReleaseStock(ctx, it.ProductID, it.Quantity)
		}
		if err != nil {
			releaseErrors = append(releaseErrors, err)
		}
	}
	return errors.Join(releaseErrors...)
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

// MarkPaid 把订单置为 paid。生产仓储会在同一事务中写入 outbox，由后台 dispatcher 发布。
func (uc *orderUseCase) MarkPaid(ctx context.Context, id int64) error {
	order, err := uc.orderRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if order == nil {
		return errs.NotFound("order not found")
	}
	if !isValidStatusTransition(order.Status, "paid") {
		return errs.Conflict("invalid order status transition: " + order.Status + " -> paid")
	}
	if writer, ok := uc.orderRepo.(OrderOutboxWriter); ok {
		msg, err := uc.buildPaidMessage(ctx, order)
		if err != nil {
			return err
		}
		return writer.TransitionWithOutbox(ctx, id, order.Status, "paid", msg)
	}
	if err := uc.orderRepo.UpdateStatus(ctx, id, "paid"); err != nil {
		return err
	}
	order.Status = "paid"
	return uc.publishPaidEvent(ctx, order)
}

func (uc *orderUseCase) buildPaidMessage(ctx context.Context, order *entity.Order) (pkgmq.Message, error) {
	if order == nil {
		return pkgmq.Message{}, errs.BadRequest("order is required")
	}
	items, err := uc.itemRepo.ListByOrderID(ctx, order.ID)
	if err != nil {
		return pkgmq.Message{}, err
	}
	productIDs := make([]int64, 0, len(items))
	seenProducts := make(map[int64]struct{}, len(items))
	for _, item := range items {
		if item.ProductID == 0 {
			continue
		}
		if _, exists := seenProducts[item.ProductID]; exists {
			continue
		}
		seenProducts[item.ProductID] = struct{}{}
		productIDs = append(productIDs, item.ProductID)
	}
	payload := events.OrderPaidPayload{
		OrderID:    order.ID,
		UserID:     order.UserID,
		Amount:     order.PayAmount,
		ProductIDs: productIDs,
		PaidAt:     time.Now().UTC(),
	}
	return events.Wrap(events.TopicOrderPaid, uuid.NewString(), "order-service", payload)
}

func (uc *orderUseCase) publishPaidEvent(ctx context.Context, order *entity.Order) error {
	if uc.publisher == nil || order == nil {
		return nil
	}
	msg, err := uc.buildPaidMessage(ctx, order)
	if err != nil {
		return err
	}
	payload, err := events.Decode[events.OrderPaidPayload](msg.Value)
	if err != nil {
		return err
	}
	if err := uc.publisher.PublishOrderPaid(ctx, payload); err != nil {
		return err
	}
	return uc.orderRepo.UpdateEventPublished(ctx, order.ID, true)
}

// MarkCompleted 把订单置为 completed 并可靠发布 order.completed。
func (uc *orderUseCase) MarkCompleted(ctx context.Context, id int64) error {
	order, err := uc.orderRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if order == nil {
		return errs.NotFound("order not found")
	}
	if !isValidStatusTransition(order.Status, "completed") {
		return errs.Conflict("invalid order status transition: " + order.Status + " -> completed")
	}
	payload := events.OrderCompletedPayload{OrderID: order.ID, UserID: order.UserID, CompletedAt: time.Now().UTC()}
	if writer, ok := uc.orderRepo.(OrderOutboxWriter); ok {
		msg, err := events.Wrap(events.TopicOrderCompleted, uuid.NewString(), "order-service", payload)
		if err != nil {
			return err
		}
		return writer.TransitionWithOutbox(ctx, id, order.Status, "completed", msg)
	}
	if err := uc.orderRepo.UpdateStatus(ctx, id, "completed"); err != nil {
		return err
	}
	if uc.publisher != nil {
		return uc.publisher.PublishOrderCompleted(ctx, payload)
	}
	return nil
}

// CancelOrder 取消订单。新订单通过持久 reservation ID 释放库存，失败后重复调用安全重试。
func (uc *orderUseCase) CancelOrder(ctx context.Context, id int64) error {
	order, err := uc.orderRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if order == nil {
		return errs.NotFound("order not found")
	}
	alreadyCanceled := order.Status == "canceled"
	if !alreadyCanceled && !isValidStatusTransition(order.Status, "canceled") {
		return errs.Conflict("invalid cancel: status=" + order.Status)
	}
	items, err := uc.itemRepo.ListByOrderID(ctx, id)
	if err != nil {
		return errs.Internal("load order items for cancellation: " + err.Error())
	}
	if !alreadyCanceled {
		payload := events.OrderCancelledPayload{
			OrderID: order.ID, UserID: order.UserID, CancelledAt: time.Now().UTC(), Reason: "user_cancel",
		}
		if writer, ok := uc.orderRepo.(OrderOutboxWriter); ok {
			msg, err := events.Wrap(events.TopicOrderCancelled, uuid.NewString(), "order-service", payload)
			if err != nil {
				return err
			}
			if err := writer.TransitionWithOutbox(ctx, id, order.Status, "canceled", msg); err != nil {
				return err
			}
		} else if err := uc.orderRepo.UpdateStatus(ctx, id, "canceled"); err != nil {
			return err
		}
		if _, usesOutbox := uc.orderRepo.(OrderOutboxWriter); !usesOutbox && uc.publisher != nil {
			if err := uc.publisher.PublishOrderCancelled(ctx, payload); err != nil {
				return err
			}
		}
	}
	// 状态先原子进入 canceled：重复请求只重试幂等 reservation 释放，不重复发事件。
	var releaseErrors []error
	if uc.productCli != nil {
		reservationClient, supportsReservations := uc.productCli.(ReservationStockClient)
		for _, item := range items {
			if alreadyCanceled && (!supportsReservations || item.StockReservationID == "") {
				continue // 旧订单没有 reservation ledger，避免重复调用非幂等旧 RPC。
			}
			var releaseErr error
			if supportsReservations && item.StockReservationID != "" {
				releaseErr = reservationClient.ReleaseStockWithID(ctx, item.ProductID, item.Quantity, item.StockReservationID)
			} else {
				releaseErr = uc.productCli.ReleaseStock(ctx, item.ProductID, item.Quantity)
			}
			if releaseErr != nil {
				releaseErrors = append(releaseErrors, releaseErr)
			}
		}
	}
	if releaseErr := errors.Join(releaseErrors...); releaseErr != nil {
		return errs.Internal("order canceled but stock release is pending; retry cancellation: " + releaseErr.Error())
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
		if !order.EventPublished {
			if _, usesOutbox := uc.orderRepo.(OrderOutboxWriter); !usesOutbox {
				if err := uc.publishPaidEvent(ctx, order); err != nil {
					return false, "retry event publication", err
				}
			}
		}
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
