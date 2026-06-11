package service

import (
	"errors"

	"share-shop/services/order-service/internal/biz/entity"
)

type OrderValidator struct{}

func NewOrderValidator() *OrderValidator {
	return &OrderValidator{}
}

func (v *OrderValidator) ValidateItem(item *entity.OrderItem) error {
	if item == nil || item.ProductID == 0 || item.Quantity <= 0 {
		return errors.New("invalid order item")
	}
	return nil
}
