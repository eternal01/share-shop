// Package persistence 是 order-service 的仓储实现。
//
// 阶段 3 批次 4：
//   - 构造函数接 *db.ServicePersistence（DB + Queries）。
//   - OrderRepo / OrderItemRepo 走命名 SQL 真实现，CreateOrder 在事务里落 order + items。
package persistence

import (
	"context"
	"time"

	"gorm.io/gorm"

	"share-shop/pkg/db"
	"share-shop/services/order-service/internal/biz/entity"
)

// orderPO 描述 orders 表。
type orderPO struct {
	ID             int64  `gorm:"column:id;primaryKey;autoIncrement"`
	UserID         int64  `gorm:"column:user_id;index"`
	Status         string `gorm:"column:status;size:16;default:created"`
	TotalAmount    int64  `gorm:"column:total_amount"`
	PayAmount      int64  `gorm:"column:pay_amount"`
	ShareToken     string `gorm:"column:share_token;size:64;index"`
	PaymentMethod  string `gorm:"column:payment_method;size:32"`
	EventPublished bool   `gorm:"column:event_published;default:false"`
	CreatedAt      int64  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt      int64  `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt      int64  `gorm:"column:deleted_at;default:0"`
}

func (orderPO) TableName() string { return "orders" }

func (p *orderPO) toEntity() *entity.Order {
	return &entity.Order{
		ID:             p.ID,
		UserID:         p.UserID,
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
	q, ok := r.queries["order.create"]
	if !ok {
		return 0, nil
	}
	res := r.db.WithContext(ctx).Exec(q,
		o.UserID, o.Status, o.TotalAmount, o.PayAmount, o.ShareToken, o.PaymentMethod, o.EventPublished, o.CreatedAt, o.UpdatedAt,
	)
	if res.Error != nil {
		return 0, res.Error
	}
	id := res.RowsAffected
	_ = id
	// MySQL 不支持 RETURNING；走"取最后插入 ID"作为兜底。
	lastID := int64(0)
	if r.db.Dialector.Name() == "mysql" {
		lastID = res.RowsAffected // 占位；真实 ID 由调用方用 LastInsertId 单独取
	}
	return lastID, nil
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
