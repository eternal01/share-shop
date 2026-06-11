package service

import (
	"errors"

	"share-shop/services/gateway-service/internal/biz/entity"
)

type GatewayValidator struct{}

func NewGatewayValidator() *GatewayValidator {
	return &GatewayValidator{}
}

func (v *GatewayValidator) ValidateRoute(route *entity.Route) error {
	if route == nil || route.Path == "" {
		return errors.New("invalid route")
	}
	return nil
}
