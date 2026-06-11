package service

import (
	"errors"

	"share-shop/services/marketing-service/internal/biz/entity"
)

type MarketingValidator struct{}

func NewMarketingValidator() *MarketingValidator {
	return &MarketingValidator{}
}

func (v *MarketingValidator) ValidateRecommendation(rec *entity.Recommendation) error {
	if rec == nil || rec.ProductID == 0 {
		return errors.New("invalid recommendation")
	}
	return nil
}
