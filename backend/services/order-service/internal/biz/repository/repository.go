package repository

import (
	"context"

	"share-shop/services/order-service/internal/biz/entity"
)

type OrderRepository interface {
	Create(ctx context.Context, order *entity.Order) (int64, error)
	GetByID(ctx context.Context, id int64) (*entity.Order, error)
	UpdateStatus(ctx context.Context, id int64, status string) error
	UpdateEventPublished(ctx context.Context, id int64, published bool) error
	ListByUserID(ctx context.Context, userID int64, offset, limit int) ([]*entity.Order, error)
}

type OrderItemRepository interface {
	Create(ctx context.Context, item *entity.OrderItem) error
	ListByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderItem, error)
}
