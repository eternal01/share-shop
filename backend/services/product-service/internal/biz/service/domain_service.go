package service

import (
	"errors"

	"share-shop/services/product-service/internal/biz/entity"
)

type ProductValidator struct{}

func NewProductValidator() *ProductValidator {
	return &ProductValidator{}
}

func (v *ProductValidator) ValidateProduct(product *entity.Product) error {
	if product == nil || product.ID == 0 {
		return errors.New("invalid product")
	}
	return nil
}
