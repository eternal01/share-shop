// Package persistence 是 product-service 的仓储实现。
//
// 阶段 3 批次 4：
//   - 构造函数接 *db.ServicePersistence（DB + Queries）。
//   - ProductRepo 走命名 SQL 真实现 + 库存预占/释放（事务行锁）。
package persistence

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"share-shop/pkg/db"
	"share-shop/services/product-service/internal/biz/entity"
	"share-shop/services/product-service/internal/biz/repository"
)

// productPO 描述 products 表。
type productPO struct {
	ID          int64  `gorm:"column:id;primaryKey;autoIncrement"`
	MerchantID  int64  `gorm:"column:merchant_id;index"`
	Name        string `gorm:"column:name;size:128"`
	Category    string `gorm:"column:category;size:64"`
	SKU         string `gorm:"column:sku;size:64;uniqueIndex"`
	Price       int64  `gorm:"column:price"`
	Stock       int64  `gorm:"column:stock;default:0"`
	Status      string `gorm:"column:status;size:16;default:active"`
	Image       string `gorm:"column:image;size:512"`
	Description string `gorm:"column:description;size:1024"`
	CreatedAt   int64  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   int64  `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt   int64  `gorm:"column:deleted_at;default:0"`
}

func (productPO) TableName() string { return "products" }

func (p *productPO) toEntity() *entity.Product {
	return &entity.Product{
		ID:          p.ID,
		MerchantID:  p.MerchantID,
		Name:        p.Name,
		Category:    p.Category,
		SKU:         p.SKU,
		Price:       p.Price,
		Stock:       p.Stock,
		Status:      p.Status,
		Image:       p.Image,
		Description: p.Description,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
		DeletedAt:   p.DeletedAt,
	}
}

// ProductRepo 实现 biz/repository.ProductRepository。
type ProductRepo struct {
	db      *gorm.DB
	queries map[string]string
}

// NewProductRepo 构造 ProductRepo。
func NewProductRepo(p *db.ServicePersistence) *ProductRepo {
	return &ProductRepo{db: p.DB, queries: p.Queries}
}

func (r *ProductRepo) Create(ctx context.Context, p *entity.Product) error {
	if p == nil {
		return nil
	}
	po := &productPO{
		MerchantID:  p.MerchantID,
		Name:        p.Name,
		Category:    p.Category,
		SKU:         p.SKU,
		Price:       p.Price,
		Stock:       p.Stock,
		Status:      p.Status,
		Image:       p.Image,
		Description: p.Description,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
	if err := r.db.WithContext(ctx).Create(po).Error; err != nil {
		return err
	}
	p.ID = po.ID
	return nil
}

func (r *ProductRepo) Update(ctx context.Context, p *entity.Product) error {
	if p == nil || p.ID == 0 {
		return nil
	}
	q, ok := r.queries["product.update"]
	if !ok {
		return nil
	}
	return r.db.WithContext(ctx).Exec(q,
		p.MerchantID, p.Name, p.Category, p.SKU, p.Price, p.Stock, p.Status, p.Image, p.Description, p.UpdatedAt, p.ID,
	).Error
}

func (r *ProductRepo) GetByID(ctx context.Context, id int64) (*entity.Product, error) {
	if id == 0 {
		return nil, nil
	}
	q, ok := r.queries["product.get_by_id"]
	if !ok {
		return nil, nil
	}
	var po productPO
	if err := r.db.WithContext(ctx).Raw(q, id).Scan(&po).Error; err != nil {
		return nil, err
	}
	if po.ID == 0 {
		return nil, nil
	}
	return po.toEntity(), nil
}

func (r *ProductRepo) List(ctx context.Context, offset, limit int) ([]*entity.Product, error) {
	items, _, err := r.ListWithFilter(ctx, "", "active", offset, limit)
	return items, err
}

// ListWithFilter 阶段 4-4：keyword 模糊 name/sku/category + status 过滤 + created_at DESC + total。
//
// status="all" 时退化为不过滤 status；keyword="" 时退化为无 WHERE。
func (r *ProductRepo) ListWithFilter(ctx context.Context, keyword, status string, offset, limit int) ([]*entity.Product, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	status = strings.TrimSpace(status)
	if status == "" {
		status = "active"
	}
	keyword = strings.TrimSpace(keyword)

	listQ, ok := r.queries["product.list"]
	if !ok {
		return nil, 0, nil
	}
	var pos []productPO
	if err := r.db.WithContext(ctx).Raw(listQ, status, status, keyword, keyword, keyword, keyword, limit, offset).Scan(&pos).Error; err != nil {
		return nil, 0, err
	}
	out := make([]*entity.Product, 0, len(pos))
	for i := range pos {
		out = append(out, pos[i].toEntity())
	}

	countQ, ok := r.queries["product.count"]
	if !ok {
		return out, int64(len(out)), nil
	}
	var total int64
	if err := r.db.WithContext(ctx).Raw(countQ, status, status, keyword, keyword, keyword, keyword).Scan(&total).Error; err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// ReserveStock 在事务里行锁 + 乐观扣减。
//
// 库存不足返 err；否则扣减并返回新的剩余库存。
func (r *ProductRepo) ReserveStock(ctx context.Context, productID int64, qty int) (int64, error) {
	if productID == 0 || qty <= 0 {
		return 0, errors.New("invalid product id or qty")
	}
	var newStock int64
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 行锁
		var stock int64
		if err := tx.Raw("SELECT stock FROM products WHERE id = ? AND deleted_at = 0 FOR UPDATE", productID).Scan(&stock).Error; err != nil {
			return err
		}
		if stock < int64(qty) {
			return errors.New("insufficient stock")
		}
		newStock = stock - int64(qty)
		if err := tx.Exec("UPDATE products SET stock = ?, updated_at = UNIX_TIMESTAMP() WHERE id = ?", newStock, productID).Error; err != nil {
			return err
		}
		return nil
	})
	return newStock, err
}

// ReleaseStock 把库存加回去（取消订单时调）。
func (r *ProductRepo) ReleaseStock(ctx context.Context, productID int64, qty int) error {
	if productID == 0 || qty <= 0 {
		return nil
	}
	return r.db.WithContext(ctx).Exec(
		"UPDATE products SET stock = stock + ?, updated_at = UNIX_TIMESTAMP() WHERE id = ?",
		qty, productID,
	).Error
}

type stockReservationPO struct {
	ReservationID string `gorm:"column:reservation_id;primaryKey"`
	ProductID     int64  `gorm:"column:product_id"`
	Quantity      int    `gorm:"column:quantity"`
	Status        string `gorm:"column:status"`
}

func (stockReservationPO) TableName() string { return "stock_reservations" }

// ReserveStockWithID atomically records a reservation and decrements stock exactly once.
func (r *ProductRepo) ReserveStockWithID(ctx context.Context, productID int64, qty int, reservationID string) (int64, bool, error) {
	if productID == 0 || qty <= 0 || strings.TrimSpace(reservationID) == "" {
		return 0, false, errors.New("invalid stock reservation")
	}
	var remaining int64
	created := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(
			"INSERT IGNORE INTO stock_reservations (reservation_id, product_id, quantity, status, created_at, updated_at) VALUES (?, ?, ?, 'reserved', UNIX_TIMESTAMP(), UNIX_TIMESTAMP())",
			reservationID, productID, qty,
		)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			var existing stockReservationPO
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("reservation_id = ?", reservationID).Take(&existing).Error; err != nil {
				return err
			}
			if existing.ProductID != productID || existing.Quantity != qty {
				return repository.ErrStockReservationConflict
			}
			if existing.Status == "reserved" {
				var product productPO
				if err := tx.Select("stock").Where("id = ? AND deleted_at = 0", productID).Take(&product).Error; err != nil {
					return err
				}
				remaining = product.Stock
				return nil
			}
			if existing.Status != "released" {
				return repository.ErrStockReservationConflict
			}
			// A failed order persistence may have compensated this reservation. The
			// same idempotency key must be able to retry after that release.
			var product productPO
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND deleted_at = 0 AND status = 'active'", productID).Take(&product).Error; err != nil {
				return err
			}
			if product.Stock < int64(qty) {
				return errors.New("insufficient stock")
			}
			remaining = product.Stock - int64(qty)
			if err := tx.Exec("UPDATE products SET stock = ?, updated_at = UNIX_TIMESTAMP() WHERE id = ?", remaining, productID).Error; err != nil {
				return err
			}
			if err := tx.Model(&stockReservationPO{}).Where("reservation_id = ? AND status = 'released'", reservationID).Update("status", "reserved").Error; err != nil {
				return err
			}
			created = true
			return nil
		}
		created = true

		var product productPO
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND deleted_at = 0 AND status = 'active'", productID).Take(&product).Error; err != nil {
			return err
		}
		if product.Stock < int64(qty) {
			return errors.New("insufficient stock")
		}
		remaining = product.Stock - int64(qty)
		return tx.Exec("UPDATE products SET stock = ?, updated_at = UNIX_TIMESTAMP() WHERE id = ?", remaining, productID).Error
	})
	return remaining, created, err
}

// ReleaseStockWithID atomically returns stock at most once per reservation.
func (r *ProductRepo) ReleaseStockWithID(ctx context.Context, productID int64, qty int, reservationID string) error {
	if productID == 0 || qty <= 0 || strings.TrimSpace(reservationID) == "" {
		return errors.New("invalid stock reservation")
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var reservation stockReservationPO
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("reservation_id = ?", reservationID).Take(&reservation).Error; err != nil {
			return err
		}
		if reservation.ProductID != productID || reservation.Quantity != qty {
			return repository.ErrStockReservationConflict
		}
		if reservation.Status == "released" {
			return nil
		}
		if reservation.Status != "reserved" {
			return repository.ErrStockReservationConflict
		}
		if err := tx.Model(&stockReservationPO{}).Where("reservation_id = ? AND status = 'reserved'", reservationID).Updates(map[string]any{
			"status": "released", "updated_at": time.Now().Unix(),
		}).Error; err != nil {
			return err
		}
		updated := tx.Exec("UPDATE products SET stock = stock + ?, updated_at = UNIX_TIMESTAMP() WHERE id = ? AND deleted_at = 0", qty, productID)
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return errors.New("product not found while releasing stock")
		}
		return nil
	})
}
