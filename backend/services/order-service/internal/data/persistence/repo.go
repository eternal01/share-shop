// Package persistence 是 order-service 的仓储实现。
//
// 阶段 3 批次 4：
//   - 构造函数接 *db.ServicePersistence（DB + Queries）。
//   - OrderRepo / OrderItemRepo 走命名 SQL 真实现，CreateOrder 在事务里落 order + items。
package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"

	"share-shop/pkg/db"
	pkgmq "share-shop/pkg/mq"
	"share-shop/services/order-service/internal/biz/entity"
	"share-shop/services/order-service/internal/biz/repository"
)

// orderPO 描述 orders 表。
type orderPO struct {
	ID             int64          `gorm:"column:id;primaryKey;autoIncrement"`
	UserID         int64          `gorm:"column:user_id;index;uniqueIndex:uk_order_idempotency,priority:1"`
	IdempotencyKey sql.NullString `gorm:"column:idempotency_key;uniqueIndex:uk_order_idempotency,priority:2"`
	RequestHash    string         `gorm:"column:request_hash"`
	ReservationID  string         `gorm:"column:reservation_id"`
	Status         string         `gorm:"column:status;size:16;default:created"`
	TotalAmount    int64          `gorm:"column:total_amount"`
	PayAmount      int64          `gorm:"column:pay_amount"`
	ShareToken     string         `gorm:"column:share_token;size:64;index"`
	PaymentMethod  string         `gorm:"column:payment_method;size:32"`
	EventPublished bool           `gorm:"column:event_published;default:false"`
	CreatedAt      int64          `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt      int64          `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt      int64          `gorm:"column:deleted_at;default:0"`
}

func (orderPO) TableName() string { return "orders" }

func (p *orderPO) toEntity() *entity.Order {
	return &entity.Order{
		ID:             p.ID,
		UserID:         p.UserID,
		IdempotencyKey: p.IdempotencyKey.String,
		RequestHash:    p.RequestHash,
		ReservationID:  p.ReservationID,
		Status:         p.Status,
		TotalAmount:    p.TotalAmount,
		PayAmount:      p.PayAmount,
		ShareToken:     p.ShareToken,
		PaymentMethod:  p.PaymentMethod,
		EventPublished: p.EventPublished,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
		DeletedAt:      p.DeletedAt,
	}
}

// OrderRepo 实现 biz/repository.OrderRepository。
type OrderRepo struct {
	db      *gorm.DB
	queries map[string]string
}

// NewOrderRepo 构造 OrderRepo。
func NewOrderRepo(p *db.ServicePersistence) *OrderRepo {
	return &OrderRepo{db: p.DB, queries: p.Queries}
}

// Create 写入一条 order 并回填 ID。
func (r *OrderRepo) Create(ctx context.Context, o *entity.Order) (int64, error) {
	if o == nil {
		return 0, nil
	}
	if o.CreatedAt == 0 {
		o.CreatedAt = time.Now().Unix()
	}
	o.UpdatedAt = time.Now().Unix()
	if o.Status == "" {
		o.Status = "created"
	}
	po := &orderPO{
		UserID:         o.UserID,
		IdempotencyKey: nullableString(o.IdempotencyKey),
		RequestHash:    o.RequestHash,
		ReservationID:  o.ReservationID,
		Status:         o.Status,
		TotalAmount:    o.TotalAmount,
		PayAmount:      o.PayAmount,
		ShareToken:     o.ShareToken,
		PaymentMethod:  o.PaymentMethod,
		EventPublished: o.EventPublished,
		CreatedAt:      o.CreatedAt,
		UpdatedAt:      o.UpdatedAt,
	}
	if err := r.db.WithContext(ctx).Create(po).Error; err != nil {
		return 0, err
	}
	o.ID = po.ID
	return po.ID, nil
}

// CreateWithItems 在同一事务中写入订单和全部明细，并回填订单及明细 ID。
func (r *OrderRepo) CreateWithItems(ctx context.Context, o *entity.Order, items []*entity.OrderItem) error {
	if o == nil {
		return nil
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		po := &orderPO{
			UserID:         o.UserID,
			IdempotencyKey: nullableString(o.IdempotencyKey),
			RequestHash:    o.RequestHash,
			ReservationID:  o.ReservationID,
			Status:         o.Status,
			TotalAmount:    o.TotalAmount,
			PayAmount:      o.PayAmount,
			ShareToken:     o.ShareToken,
			PaymentMethod:  o.PaymentMethod,
			EventPublished: o.EventPublished,
			CreatedAt:      o.CreatedAt,
			UpdatedAt:      o.UpdatedAt,
		}
		if err := tx.Create(po).Error; err != nil {
			return err
		}
		o.ID = po.ID
		for _, item := range items {
			item.OrderID = po.ID
			if item.CreatedAt == 0 {
				item.CreatedAt = o.CreatedAt
			}
			item.UpdatedAt = o.UpdatedAt
			itemPO := &orderItemPO{
				OrderID:            item.OrderID,
				ProductID:          item.ProductID,
				Quantity:           item.Quantity,
				UnitPrice:          item.UnitPrice,
				StockReservationID: item.StockReservationID,
				CreatedAt:          item.CreatedAt,
				UpdatedAt:          item.UpdatedAt,
			}
			if err := tx.Create(itemPO).Error; err != nil {
				return err
			}
			item.ID = itemPO.ID
		}
		return nil
	})
}

func nullableString(value string) sql.NullString {
	if value == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: value, Valid: true}
}

// FindByIdempotencyKey 获取已完成的订单幂等结果。
func (r *OrderRepo) FindByIdempotencyKey(ctx context.Context, userID int64, key string) (*entity.Order, error) {
	if userID == 0 || key == "" {
		return nil, nil
	}
	var po orderPO
	err := r.db.WithContext(ctx).Where("user_id = ? AND idempotency_key = ?", userID, key).Take(&po).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return po.toEntity(), nil
}

// CreateWithItemsIdempotent 对唯一冲突进行重读；同一请求返回原订单，不同请求拒绝复用 key。
func (r *OrderRepo) CreateWithItemsIdempotent(ctx context.Context, o *entity.Order, items []*entity.OrderItem) (bool, error) {
	if err := r.CreateWithItems(ctx, o, items); err == nil {
		return true, nil
	} else {
		if o == nil || o.IdempotencyKey == "" {
			return false, err
		}
		existing, lookupErr := r.FindByIdempotencyKey(ctx, o.UserID, o.IdempotencyKey)
		if lookupErr != nil {
			return false, lookupErr
		}
		if existing == nil {
			return false, err
		}
		if existing.RequestHash != o.RequestHash {
			return false, repository.ErrIdempotencyConflict
		}
		*o = *existing
		return false, nil
	}
}

// TransitionWithOutbox 原子更新订单状态并写入待发布事件。
func (r *OrderRepo) TransitionWithOutbox(ctx context.Context, orderID int64, expectedStatus, nextStatus string, msg pkgmq.Message) error {
	headers, err := json.Marshal(msg.Headers)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updated := tx.Exec(
			"UPDATE orders SET status = ?, updated_at = UNIX_TIMESTAMP() WHERE id = ? AND status = ?",
			nextStatus, orderID, expectedStatus,
		)
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return errors.New("order status changed concurrently")
		}
		const insert = `INSERT INTO event_outbox
			(aggregate_type, aggregate_id, event_id, topic, message_key, payload, headers, status, attempts, next_attempt_at, created_at, updated_at)
			VALUES ('order', ?, ?, ?, ?, ?, ?, 'pending', 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP(), UNIX_TIMESTAMP())`
		return tx.Exec(insert, orderID, string(msg.Key), msg.Topic, msg.Key, msg.Value, headers).Error
	})
}

// GetByID 按 id 查 order。
func (r *OrderRepo) GetByID(ctx context.Context, id int64) (*entity.Order, error) {
	if id == 0 {
		return nil, nil
	}
	q, ok := r.queries["order.get_by_id"]
	if !ok {
		return nil, nil
	}
	var po orderPO
	if err := r.db.WithContext(ctx).Raw(q, id).Scan(&po).Error; err != nil {
		return nil, err
	}
	if po.ID == 0 {
		return nil, nil
	}
	return po.toEntity(), nil
}

// UpdateStatus 修改状态。
func (r *OrderRepo) UpdateStatus(ctx context.Context, id int64, status string) error {
	if id == 0 || status == "" {
		return nil
	}
	q, ok := r.queries["order.update_status"]
	if !ok {
		return nil
	}
	return r.db.WithContext(ctx).Exec(q, status, time.Now().Unix(), id).Error
}

// UpdateEventPublished 标记事件已发布。
func (r *OrderRepo) UpdateEventPublished(ctx context.Context, id int64, published bool) error {
	if id == 0 {
		return nil
	}
	const q = "UPDATE orders SET event_published = ?, updated_at = UNIX_TIMESTAMP() WHERE id = ?"
	v := 0
	if published {
		v = 1
	}
	return r.db.WithContext(ctx).Exec(q, v, id).Error
}

// ListByUserID 按 user_id 列订单。
func (r *OrderRepo) ListByUserID(ctx context.Context, userID int64, offset, limit int) ([]*entity.Order, error) {
	if userID == 0 {
		return nil, nil
	}
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	q, ok := r.queries["order.list_by_user_id"]
	if !ok {
		return nil, nil
	}
	var pos []orderPO
	if err := r.db.WithContext(ctx).Raw(q, userID, limit, offset).Scan(&pos).Error; err != nil {
		return nil, err
	}
	out := make([]*entity.Order, 0, len(pos))
	for i := range pos {
		out = append(out, pos[i].toEntity())
	}
	return out, nil
}
