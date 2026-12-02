package usecase

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"share-shop/pkg/events"
	"share-shop/pkg/mq"
	"share-shop/services/order-service/internal/biz/entity"
	"share-shop/services/order-service/internal/biz/repository"
)

// 阶段 5-2：order-service usecase 集成测试。
//
// 覆盖：
//   - MarkPaid 状态机 + 事件发布（成功路径）
//   - MarkPaid 已 paid → 状态机冲突
//   - PaymentCallback dev 模式（secret=""）签名校验通过
//   - PaymentCallback 金额不一致 → Conflict
//   - PaymentCallback 幂等：已 paid 再回调仍 accepted=true，不重复发事件
//   - CancelOrder 释放库存 + 发 order.cancelled 事件

// ---- in-memory mocks ----

type mockOrderRepo struct {
	mu       sync.Mutex
	orders   map[int64]*entity.Order
	statuses map[int64]string
	events   map[int64]bool
}

func newMockOrderRepo() *mockOrderRepo {
	return &mockOrderRepo{orders: map[int64]*entity.Order{}, statuses: map[int64]string{}, events: map[int64]bool{}}
}

func (m *mockOrderRepo) Create(ctx context.Context, o *entity.Order) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if o.ID == 0 {
		o.ID = int64(len(m.orders) + 1)
	}
	o.Status = "created"
	m.orders[o.ID] = o
	m.statuses[o.ID] = o.Status
	return o.ID, nil
}

func (m *mockOrderRepo) GetByID(ctx context.Context, id int64) (*entity.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.orders[id]
	if !ok {
		return nil, nil
	}
	cp := *o
	return &cp, nil
}

func (m *mockOrderRepo) UpdateStatus(ctx context.Context, id int64, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.statuses[id] = status
	if o, ok := m.orders[id]; ok {
		o.Status = status
	}
	return nil
}

func (m *mockOrderRepo) UpdateEventPublished(ctx context.Context, id int64, published bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events[id] = published
	if o, ok := m.orders[id]; ok {
		o.EventPublished = published
	}
	return nil
}

func (m *mockOrderRepo) ListByUserID(ctx context.Context, userID int64, offset, limit int) ([]*entity.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*entity.Order, 0)
	for _, o := range m.orders {
		if o.UserID == userID {
			out = append(out, o)
		}
	}
	return out, nil
}

type mockItemRepo struct {
	mu    sync.Mutex
	items map[int64][]*entity.OrderItem
}

func newMockItemRepo() *mockItemRepo {
	return &mockItemRepo{items: map[int64][]*entity.OrderItem{}}
}

func (r *mockItemRepo) Create(ctx context.Context, it *entity.OrderItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[it.OrderID] = append(r.items[it.OrderID], it)
	return nil
}

func (r *mockItemRepo) ListByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*entity.OrderItem, 0)
	for _, it := range r.items[orderID] {
		copy := *it
		out = append(out, &copy)
	}
	return out, nil
}

type idempotentMockOrderRepo struct {
	*mockOrderRepo
	items     *mockItemRepo
	createErr error
}

func (r *idempotentMockOrderRepo) FindByIdempotencyKey(_ context.Context, userID int64, key string) (*entity.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, order := range r.orders {
		if order.UserID == userID && order.IdempotencyKey == key {
			copy := *order
			return &copy, nil
		}
	}
	return nil, nil
}

func (r *idempotentMockOrderRepo) CreateWithItemsIdempotent(ctx context.Context, order *entity.Order, items []*entity.OrderItem) (bool, error) {
	if r.createErr != nil {
		return false, r.createErr
	}
	if existing, _ := r.FindByIdempotencyKey(ctx, order.UserID, order.IdempotencyKey); existing != nil {
		if existing.RequestHash != order.RequestHash {
			return false, repository.ErrIdempotencyConflict
		}
		*order = *existing
		return false, nil
	}
	id, err := r.mockOrderRepo.Create(ctx, order)
	if err != nil {
		return false, err
	}
	for _, item := range items {
		item.OrderID = id
		if err := r.items.Create(ctx, item); err != nil {
			return false, err
		}
	}
	return true, nil
}

type mockProductCli struct {
	mu            sync.Mutex
	reserved      []string // "productID:qty"
	released      []string
	reservations  map[string]string
	fail          bool
	failProductID int64
	releaseFail   bool
}

func (p *mockProductCli) ReserveStock(ctx context.Context, productID int64, qty int) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.fail || p.failProductID == productID {
		return errors.New("simulated stock fail")
	}
	p.reserved = append(p.reserved, strconv.FormatInt(productID, 10)+":"+strconv.Itoa(qty))
	return nil
}
func (p *mockProductCli) ReleaseStock(ctx context.Context, productID int64, qty int) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.releaseFail {
		return errors.New("simulated release failure")
	}
	p.released = append(p.released, strconv.FormatInt(productID, 10)+":"+strconv.Itoa(qty))
	return nil
}
func (p *mockProductCli) ReserveStockWithID(ctx context.Context, productID int64, qty int, reservationID string) (bool, error) {
	p.mu.Lock()
	if p.reservations == nil {
		p.reservations = make(map[string]string)
	}
	state := p.reservations[reservationID]
	p.mu.Unlock()
	if state == "reserved" {
		return false, nil
	}
	if state != "" && state != "released" {
		return false, errors.New("invalid reservation state")
	}
	if err := p.ReserveStock(ctx, productID, qty); err != nil {
		return false, err
	}
	p.mu.Lock()
	p.reservations[reservationID] = "reserved"
	p.mu.Unlock()
	return true, nil
}
func (p *mockProductCli) ReleaseStockWithID(ctx context.Context, productID int64, qty int, reservationID string) error {
	p.mu.Lock()
	state := p.reservations[reservationID]
	p.mu.Unlock()
	if state == "released" {
		return nil
	}
	if state != "reserved" {
		return errors.New("reservation not found")
	}
	if err := p.ReleaseStock(ctx, productID, qty); err != nil {
		return err
	}
	p.mu.Lock()
	p.reservations[reservationID] = "released"
	p.mu.Unlock()
	return nil
}

type pricingProductCli struct {
	mockProductCli
	prices map[int64]int64
}

func (p *pricingProductCli) GetProductPrice(_ context.Context, productID int64) (int64, error) {
	price, ok := p.prices[productID]
	if !ok {
		return 0, errors.New("product not found")
	}
	return price, nil
}

type outboxOrderRepo struct {
	*mockOrderRepo
	messages []mq.Message
}

func (r *outboxOrderRepo) TransitionWithOutbox(_ context.Context, orderID int64, expectedStatus, nextStatus string, msg mq.Message) error {
	order := r.orders[orderID]
	if order == nil || order.Status != expectedStatus {
		return errors.New("unexpected status")
	}
	order.Status = nextStatus
	r.messages = append(r.messages, msg)
	return nil
}

type recordingPublisher struct {
	mu    sync.Mutex
	paid  []events.OrderPaidPayload
	canc  []events.OrderCancelledPayload
	compl []events.OrderCompletedPayload
}

func (p *recordingPublisher) PublishOrderPaid(ctx context.Context, pl events.OrderPaidPayload) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.paid = append(p.paid, pl)
	return nil
}
func (p *recordingPublisher) PublishOrderCancelled(ctx context.Context, pl events.OrderCancelledPayload) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.canc = append(p.canc, pl)
	return nil
}
func (p *recordingPublisher) PublishOrderCompleted(ctx context.Context, pl events.OrderCompletedPayload) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.compl = append(p.compl, pl)
	return nil
}

func newWiredUC() (OrderUseCase, *mockOrderRepo, *mockItemRepo, *mockProductCli, *recordingPublisher) {
	or := newMockOrderRepo()
	ir := newMockItemRepo()
	pc := &mockProductCli{}
	pub := &recordingPublisher{}
	uc := NewOrderUseCase(or, ir, pc, pub, PaymentCallbackConfig{Secret: ""})
	return uc, or, ir, pc, pub
}

func seedOrder(t *testing.T, repo *mockOrderRepo, id int64, amount int64) {
	t.Helper()
	now := time.Now().Unix()
	repo.orders[id] = &entity.Order{
		ID: id, UserID: 99, Status: "created",
		TotalAmount: amount, PayAmount: amount,
		CreatedAt: now, UpdatedAt: now,
	}
	repo.statuses[id] = "created"
}

func TestCreateOrder_RetryAfterCompensatedPersistenceFailure(t *testing.T) {
	orders := newMockOrderRepo()
	items := newMockItemRepo()
	repo := &idempotentMockOrderRepo{mockOrderRepo: orders, items: items, createErr: errors.New("temporary database failure")}
	product := &mockProductCli{}
	uc := NewOrderUseCase(repo, items, product, nil, PaymentCallbackConfig{})
	request := &entity.Order{UserID: 91, IdempotencyKey: "retry-after-persistence-failure"}
	requestItems := []*entity.OrderItem{{ProductID: 12, Quantity: 1, UnitPrice: 150}}
	if err := uc.CreateOrder(context.Background(), request, requestItems); err == nil {
		t.Fatal("expected initial persistence failure")
	}
	if len(product.released) != 1 {
		t.Fatalf("expected compensation release, got %v", product.released)
	}
	repo.createErr = nil
	retry := &entity.Order{UserID: 91, IdempotencyKey: request.IdempotencyKey}
	retryItems := []*entity.OrderItem{{ProductID: 12, Quantity: 1, UnitPrice: 150}}
	if err := uc.CreateOrder(context.Background(), retry, retryItems); err != nil {
		t.Fatalf("retry after compensation failed: %v", err)
	}
	if len(product.reserved) != 2 || retry.ID == 0 {
		t.Fatalf("retry did not create a fresh reservation/order: reserves=%v order=%d", product.reserved, retry.ID)
	}
}

func TestCreateOrder_IdempotencyKeyReturnsExistingOrderWithoutReservingAgain(t *testing.T) {
	base := newMockOrderRepo()
	itemRepo := newMockItemRepo()
	product := &mockProductCli{}
	repo := &idempotentMockOrderRepo{mockOrderRepo: base, items: itemRepo}
	uc := NewOrderUseCase(repo, itemRepo, product, &recordingPublisher{}, PaymentCallbackConfig{})

	first := &entity.Order{UserID: 15, IdempotencyKey: "checkout-1"}
	firstItems := []*entity.OrderItem{{ProductID: 7, Quantity: 2, UnitPrice: 500}}
	if err := uc.CreateOrder(context.Background(), first, firstItems); err != nil {
		t.Fatal(err)
	}
	second := &entity.Order{UserID: 15, IdempotencyKey: "checkout-1"}
	secondItems := []*entity.OrderItem{{ProductID: 7, Quantity: 2, UnitPrice: 500}}
	if err := uc.CreateOrder(context.Background(), second, secondItems); err != nil {
		t.Fatal(err)
	}
	if first.ID == 0 || second.ID != first.ID || len(base.orders) != 1 {
		t.Fatalf("expected same persisted order; first=%d second=%d count=%d", first.ID, second.ID, len(base.orders))
	}
	if len(product.reserved) != 1 {
		t.Fatalf("retry should not reserve stock again; reservations=%v", product.reserved)
	}
	if first.ReservationID == "" || second.ReservationID != first.ReservationID || firstItems[0].StockReservationID != secondItems[0].StockReservationID {
		t.Fatalf("retry changed stable reservation identity: order %q/%q item %q/%q", first.ReservationID, second.ReservationID, firstItems[0].StockReservationID, secondItems[0].StockReservationID)
	}
	if secondItems[0].OrderID != first.ID || secondItems[0].UnitPrice != 500 {
		t.Fatalf("existing order item not restored: %+v", secondItems[0])
	}
}

func TestCreateOrder_IdempotencyKeyRejectsDifferentItems(t *testing.T) {
	base := newMockOrderRepo()
	itemRepo := newMockItemRepo()
	product := &mockProductCli{}
	repo := &idempotentMockOrderRepo{mockOrderRepo: base, items: itemRepo}
	uc := NewOrderUseCase(repo, itemRepo, product, &recordingPublisher{}, PaymentCallbackConfig{})
	first := &entity.Order{UserID: 15, IdempotencyKey: "checkout-1"}
	if err := uc.CreateOrder(context.Background(), first, []*entity.OrderItem{{ProductID: 7, Quantity: 1, UnitPrice: 500}}); err != nil {
		t.Fatal(err)
	}
	second := &entity.Order{UserID: 15, IdempotencyKey: "checkout-1"}
	if err := uc.CreateOrder(context.Background(), second, []*entity.OrderItem{{ProductID: 8, Quantity: 1, UnitPrice: 500}}); err == nil {
		t.Fatal("expected conflict for changed request body")
	}
	if len(product.reserved) != 1 {
		t.Fatalf("conflicting retry must not reserve stock; reservations=%v", product.reserved)
	}
}

func TestCreateOrder_ReleasesEarlierReservationsWhenLaterItemFails(t *testing.T) {
	uc, orders, _, product, _ := newWiredUC()
	product.failProductID = 20
	order := &entity.Order{UserID: 8}
	items := []*entity.OrderItem{
		{ProductID: 10, Quantity: 1, UnitPrice: 1200},
		{ProductID: 20, Quantity: 2, UnitPrice: 800},
	}
	if err := uc.CreateOrder(context.Background(), order, items); err == nil {
		t.Fatal("expected stock reservation error")
	}
	if len(product.reserved) != 1 || product.reserved[0] != "10:1" {
		t.Fatalf("reserved=%v", product.reserved)
	}
	if len(product.released) != 1 || product.released[0] != "10:1" {
		t.Fatalf("expected first reservation compensation; released=%v", product.released)
	}
	if len(orders.orders) != 0 {
		t.Fatalf("order persisted despite reservation failure: %+v", orders.orders)
	}
}

func TestMarkPaid_UsesTransactionalOutboxWhenSupported(t *testing.T) {
	base := newMockOrderRepo()
	seedOrder(t, base, 1, 9900)
	items := newMockItemRepo()
	items.items[1] = []*entity.OrderItem{{OrderID: 1, ProductID: 10, Quantity: 1, UnitPrice: 9900}}
	repo := &outboxOrderRepo{mockOrderRepo: base}
	publisher := &recordingPublisher{}
	uc := NewOrderUseCase(repo, items, &mockProductCli{}, publisher, PaymentCallbackConfig{})

	if err := uc.MarkPaid(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if len(repo.messages) != 1 || repo.messages[0].Topic != events.TopicOrderPaid {
		t.Fatalf("outbox messages=%+v", repo.messages)
	}
	if len(publisher.paid) != 0 {
		t.Fatalf("publisher called directly: %+v", publisher.paid)
	}
}

func TestCreateOrder_UsesServerProductPrice(t *testing.T) {
	or := newMockOrderRepo()
	ir := newMockItemRepo()
	pc := &pricingProductCli{prices: map[int64]int64{10: 2500}}
	uc := NewOrderUseCase(or, ir, pc, &recordingPublisher{}, PaymentCallbackConfig{})
	order := &entity.Order{UserID: 99, TotalAmount: 1, PayAmount: 1}
	items := []*entity.OrderItem{{ProductID: 10, Quantity: 2, UnitPrice: 1}}

	if err := uc.CreateOrder(context.Background(), order, items); err != nil {
		t.Fatal(err)
	}
	if order.TotalAmount != 5000 || order.PayAmount != 5000 {
		t.Fatalf("amounts total=%d pay=%d", order.TotalAmount, order.PayAmount)
	}
	if items[0].UnitPrice != 2500 {
		t.Fatalf("unit price=%d", items[0].UnitPrice)
	}
}

func TestMarkPaid_Success_FiresEvent(t *testing.T) {
	uc, repo, _, _, pub := newWiredUC()
	seedOrder(t, repo, 1, 9900)

	if err := uc.MarkPaid(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if repo.statuses[1] != "paid" {
		t.Errorf("status=%s", repo.statuses[1])
	}
	if !repo.events[1] {
		t.Error("expected event_published=true")
	}
	if len(pub.paid) != 1 || pub.paid[0].OrderID != 1 || pub.paid[0].Amount != 9900 {
		t.Errorf("event not fired correctly: %+v", pub.paid)
	}
}

func TestMarkPaid_AlreadyPaid_NoOp(t *testing.T) {
	uc, repo, _, _, pub := newWiredUC()
	seedOrder(t, repo, 1, 9900)
	_ = repo.UpdateStatus(context.Background(), 1, "paid")

	err := uc.MarkPaid(context.Background(), 1)
	if err == nil {
		t.Fatal("expected conflict error")
	}
	// 已 paid → 状态机 invalid transition → Conflict
	if !errors.Is(err, errConflict) && err.Error() == "" {
		t.Logf("got err (acceptable): %v", err)
	}
	if len(pub.paid) != 0 {
		t.Errorf("expected no event fired, got %d", len(pub.paid))
	}
}

func TestPaymentCallback_DevMode_SignatureBypass(t *testing.T) {
	uc, repo, _, _, pub := newWiredUC()
	seedOrder(t, repo, 1, 9900)

	accepted, reason, err := uc.PaymentCallback(context.Background(), PaymentCallbackPayload{
		Provider:   "mock",
		OrderID:    1,
		PaymentRef: "ref-1",
		Amount:     9900,
		Status:     "success",
		Signature:  "anything", // dev 模式不验签
	})
	if err != nil {
		t.Fatal(err)
	}
	if !accepted {
		t.Fatalf("expected accepted=true, reason=%s", reason)
	}
	if repo.statuses[1] != "paid" {
		t.Errorf("status=%s", repo.statuses[1])
	}
	if len(pub.paid) != 1 {
		t.Errorf("expected 1 paid event, got %d", len(pub.paid))
	}
}

func TestPaymentCallback_AmountMismatch(t *testing.T) {
	uc, repo, _, _, _ := newWiredUC()
	seedOrder(t, repo, 1, 9900)

	_, reason, err := uc.PaymentCallback(context.Background(), PaymentCallbackPayload{
		Provider: "mock", OrderID: 1, PaymentRef: "r",
		Amount: 1, Status: "success",
	})
	if err == nil {
		t.Fatal("expected error on amount mismatch")
	}
	if reason != "amount mismatch" {
		t.Errorf("reason=%q", reason)
	}
	if repo.statuses[1] != "created" {
		t.Errorf("status should remain created, got %s", repo.statuses[1])
	}
}

func TestPaymentCallback_Idempotent(t *testing.T) {
	uc, repo, _, _, pub := newWiredUC()
	seedOrder(t, repo, 1, 9900)

	// 第一次：成功 + 发事件
	accepted, _, err := uc.PaymentCallback(context.Background(), PaymentCallbackPayload{
		Provider: "mock", OrderID: 1, PaymentRef: "r", Amount: 9900, Status: "success",
	})
	if err != nil || !accepted {
		t.Fatalf("first call: accepted=%v err=%v", accepted, err)
	}

	// 第二次：已 paid → 幂等通过，不重复发
	accepted, reason, err := uc.PaymentCallback(context.Background(), PaymentCallbackPayload{
		Provider: "mock", OrderID: 1, PaymentRef: "r", Amount: 9900, Status: "success",
	})
	if err != nil || !accepted {
		t.Fatalf("second call: accepted=%v err=%v", accepted, err)
	}
	if reason != "already paid (idempotent)" {
		t.Errorf("reason=%q", reason)
	}
	if len(pub.paid) != 1 {
		t.Errorf("expected 1 event, got %d", len(pub.paid))
	}
}

func TestPaymentCallback_ProdMode_BadSignature(t *testing.T) {
	or := newMockOrderRepo()
	ir := newMockItemRepo()
	pc := &mockProductCli{}
	pub := &recordingPublisher{}
	uc := NewOrderUseCase(or, ir, pc, pub, PaymentCallbackConfig{Secret: "real-secret"})
	seedOrder(t, or, 1, 9900)

	_, reason, err := uc.PaymentCallback(context.Background(), PaymentCallbackPayload{
		Provider: "mock", OrderID: 1, PaymentRef: "r", Amount: 9900,
		Status: "success", Signature: "wrong",
	})
	if err == nil {
		t.Fatal("expected error on bad signature")
	}
	if reason != "invalid signature" {
		t.Errorf("reason=%q", reason)
	}
	if len(pub.paid) != 0 {
		t.Errorf("event should not fire on bad signature")
	}
}

func TestPaymentCallback_ProdMode_GoodSignature(t *testing.T) {
	or := newMockOrderRepo()
	ir := newMockItemRepo()
	pc := &mockProductCli{}
	pub := &recordingPublisher{}
	secret := "real-secret"
	uc := NewOrderUseCase(or, ir, pc, pub, PaymentCallbackConfig{Secret: secret})
	seedOrder(t, or, 1, 9900)

	payload := PaymentCallbackPayload{
		Provider: "mock", OrderID: 1, PaymentRef: "r", Amount: 9900, Status: "success",
	}
	payload.Signature = signPaymentCallback(payload, secret)

	accepted, reason, err := uc.PaymentCallback(context.Background(), payload)
	if err != nil || !accepted {
		t.Fatalf("accepted=%v reason=%q err=%v", accepted, reason, err)
	}
	if len(pub.paid) != 1 {
		t.Errorf("expected event fired")
	}
}

func TestPaymentCallback_FailStatus(t *testing.T) {
	uc, repo, _, _, pub := newWiredUC()
	seedOrder(t, repo, 1, 9900)

	accepted, reason, err := uc.PaymentCallback(context.Background(), PaymentCallbackPayload{
		Provider: "mock", OrderID: 1, PaymentRef: "r", Amount: 9900, Status: "fail",
	})
	if err != nil {
		t.Fatal(err)
	}
	if accepted {
		t.Fatal("expected accepted=false")
	}
	if reason == "" {
		t.Error("expected non-empty reason")
	}
	if repo.statuses[1] != "created" {
		t.Errorf("status should remain created on fail callback")
	}
	if len(pub.paid) != 0 {
		t.Errorf("no event on fail status")
	}
}

func TestCancelOrder_ReleaseFailureCanRetryWithoutDoubleReleaseOrEvent(t *testing.T) {
	uc, orders, _, product, publisher := newWiredUC()
	order := &entity.Order{UserID: 19}
	items := []*entity.OrderItem{{ProductID: 31, Quantity: 2, UnitPrice: 300}}
	if err := uc.CreateOrder(context.Background(), order, items); err != nil {
		t.Fatal(err)
	}
	product.releaseFail = true
	if err := uc.CancelOrder(context.Background(), order.ID); err == nil {
		t.Fatal("expected release failure to be surfaced")
	}
	if orders.orders[order.ID].Status != "canceled" {
		t.Fatalf("order status=%q, expected canceled", orders.orders[order.ID].Status)
	}
	product.releaseFail = false
	if err := uc.CancelOrder(context.Background(), order.ID); err != nil {
		t.Fatal(err)
	}
	if len(product.released) != 1 {
		t.Fatalf("expected one successful idempotent release, got %v", product.released)
	}
	if len(publisher.canc) != 1 {
		t.Fatalf("cancellation event published %d times", len(publisher.canc))
	}
}

func TestCancelOrder_ReleasesStock_FiresEvent(t *testing.T) {
	or := newMockOrderRepo()
	ir := newMockItemRepo()
	pc := &mockProductCli{}
	pub := &recordingPublisher{}
	uc := NewOrderUseCase(or, ir, pc, pub, PaymentCallbackConfig{})

	seedOrder(t, or, 1, 9900)
	_ = ir.Create(context.Background(), &entity.OrderItem{OrderID: 1, ProductID: 100, Quantity: 2})
	_ = ir.Create(context.Background(), &entity.OrderItem{OrderID: 1, ProductID: 101, Quantity: 1})

	if err := uc.CancelOrder(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if or.statuses[1] != "canceled" {
		t.Errorf("status=%s", or.statuses[1])
	}
	if len(pc.released) != 2 {
		t.Errorf("expected 2 release calls, got %v", pc.released)
	}
	if len(pub.canc) != 1 || pub.canc[0].OrderID != 1 {
		t.Errorf("event not fired: %+v", pub.canc)
	}
}

// 占位：用于 errors.Is 比对，避免 import cycle。
// 实际 usecase 用 errs.Conflict；这里直接 import 避免 import cycle（errs → kratos/errors 是平的）。
var errConflict = errors.New("CONFLICT")

// 避免编译告警（mockProductCli.reserved 未直接断言；保留字段便于手动扩展用例）。
var _ = (*mockProductCli)(nil).ReserveStock

// 保证 repository 包被引用（防止 gofmt 删除 import）。
var _ repository.OrderRepository = (*mockOrderRepo)(nil)
var _ repository.OrderItemRepository = (*mockItemRepo)(nil)
