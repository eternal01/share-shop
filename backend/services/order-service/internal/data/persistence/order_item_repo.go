package persistence

import (
	"context"
	"time"

	"gorm.io/gorm"

	"share-shop/pkg/db"
	"share-shop/services/order-service/internal/biz/entity"
)

// orderItemPO 描述 order_items 表。
type orderItemPO struct {
	ID                 int64  `gorm:"column:id;primaryKey;autoIncrement"`
	OrderID            int64  `gorm:"column:order_id;index"`
	ProductID          int64  `gorm:"column:product_id;index"`
	Quantity           int    `gorm:"column:quantity"`
	UnitPrice          int64  `gorm:"column:unit_price"`
	StockReservationID string `gorm:"column:stock_reservation_id"`
	CreatedAt          int64  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt          int64  `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt          int64  `gorm:"column:deleted_at;default:0"`
}

func (orderItemPO) TableName() string { return "order_items" }

func (p *orderItemPO) toEntity() *entity.OrderItem {
	return &entity.OrderItem{
		ID:                 p.ID,
		OrderID:            p.OrderID,
		ProductID:          p.ProductID,
		Quantity:           p.Quantity,
		UnitPrice:          p.UnitPrice,
		StockReservationID: p.StockReservationID,
		CreatedAt:          p.CreatedAt,
		UpdatedAt:          p.UpdatedAt,
		DeletedAt:          p.DeletedAt,
	}
}

// OrderItemRepo 实现 biz/repository.OrderItemRepository。
type OrderItemRepo struct {
	db      *gorm.DB
	queries map[string]string
}

// NewOrderItemRepo 构造 OrderItemRepo。
func NewOrderItemRepo(p *db.ServicePersistence) *OrderItemRepo {
	return &OrderItemRepo{db: p.DB, queries: p.Queries}
}

// Create 写入一条 OrderItem。
func (r *OrderItemRepo) Create(ctx context.Context, it *entity.OrderItem) error {
	if it == nil || it.OrderID == 0 {
		return nil
	}
	if it.CreatedAt == 0 {
		it.CreatedAt = time.Now().Unix()
	}
	it.UpdatedAt = time.Now().Unix()
	q, ok := r.queries["order_item.create"]
	if !ok {
		return nil
	}
	return r.db.WithContext(ctx).Exec(q, it.OrderID, it.ProductID, it.Quantity, it.UnitPrice, it.StockReservationID, it.CreatedAt, it.UpdatedAt).Error
}

// ListByOrderID 按 order_id 列出 items。
func (r *OrderItemRepo) ListByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderItem, error) {
	if orderID == 0 {
		return nil, nil
	}
	q, ok := r.queries["order_item.list_by_order_id"]
	if !ok {
		return nil, nil
	}
	var pos []orderItemPO
	if err := r.db.WithContext(ctx).Raw(q, orderID).Scan(&pos).Error; err != nil {
		return nil, err
	}
	out := make([]*entity.OrderItem, 0, len(pos))
	for i := range pos {
		out = append(out, pos[i].toEntity())
	}
	return out, nil
}
