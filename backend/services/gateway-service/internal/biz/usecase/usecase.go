// Package usecase 实现 gateway-service 的业务编排。
//
// 阶段 3 批次 5：
//   - JWT 验签（用 pkg/auth.Manager.Verify）。
//   - 路由表匹配。
//   - 简单限流（Redis 计数器：window=60s, max=120）。
//   - dev 模式：JWT secret 为空时跳过验签；Redis addr 为空时跳过限流。
package usecase

import (
	"context"
	"fmt"
	"time"

	"share-shop/pkg/auth"
	"share-shop/pkg/errs"
	"share-shop/services/gateway-service/internal/biz/entity"
	"share-shop/services/gateway-service/internal/biz/repository"
)

// Forwarder 抽象对下游 gRPC 服务的转发。
//
// 阶段 5 简化：nil-safe，业务侧拿不到 forwarder 时只返回 mocked 200。
type Forwarder interface {
	Forward(ctx context.Context, target string, body []byte) (int, []byte, error)
}

// RateLimiter 抽象对 Redis 计数器的限流接口。
type RateLimiter interface {
	Allow(ctx context.Context, key string, window time.Duration, max int) (bool, error)
}

type GatewayUseCase interface {
	ForwardRequest(ctx context.Context, path, method string, body []byte, token string) (int, []byte, error)
	GetRoute(ctx context.Context, path, method string) (*entity.Route, error)
}

type gatewayUseCase struct {
	routeRepo   repository.RouteRepository
	jwtMgr      *auth.Manager
	rateLimiter RateLimiter
	forwarder   Forwarder
}

// NewGatewayUseCase 构造 usecase。
func NewGatewayUseCase(
	routeRepo repository.RouteRepository,
	jwtMgr *auth.Manager,
	rateLimiter RateLimiter,
	forwarder Forwarder,
) GatewayUseCase {
	return &gatewayUseCase{
		routeRepo:   routeRepo,
		jwtMgr:      jwtMgr,
		rateLimiter: rateLimiter,
		forwarder:   forwarder,
	}
}

// ForwardRequest 全链路：限流 → JWT 验签 → 查路由 → 转发。
func (uc *gatewayUseCase) ForwardRequest(ctx context.Context, path, method string, body []byte, token string) (int, []byte, error) {
	if path == "" || method == "" {
		return 0, nil, errs.BadRequest("path and method are required")
	}

	// 1) 限流
	if uc.rateLimiter != nil {
		key := "gw:" + path
		if token != "" {
			key = "gw:token:" + token + ":" + path
		}
		ok, _ := uc.rateLimiter.Allow(ctx, key, time.Minute, 120)
		if !ok {
			return 429, []byte(`{"reason":"TooManyRequests"}`), errs.New("TooManyRequests", "rate limit exceeded")
		}
	}

	// 2) JWT 验签
	if uc.jwtMgr != nil && token != "" {
		if _, err := uc.jwtMgr.Verify(token); err != nil {
			return 401, []byte(`{"reason":"Unauthorized"}`), err
		}
	}

	// 3) 查路由
	route, err := uc.routeRepo.GetByPath(ctx, path, method)
	if err != nil {
		return 0, nil, err
	}
	if route == nil || !route.Enabled {
		return 404, []byte(`{"reason":"NotFound"}`), errs.NotFound("route not found or disabled")
	}

	// 4) 转发
	if uc.forwarder != nil {
		return uc.forwarder.Forward(ctx, route.Target, body)
	}
	return 200, []byte(fmt.Sprintf(`{"forwarded_to":"%s"}`, route.Target)), nil
}

func (uc *gatewayUseCase) GetRoute(ctx context.Context, path, method string) (*entity.Route, error) {
	if path == "" || method == "" {
		return nil, errs.BadRequest("path and method are required")
	}
	return uc.routeRepo.GetByPath(ctx, path, method)
}
