//go:build wireinject
// +build wireinject

package main

import (
	"time"

	"github.com/go-kratos/kratos/v2"
	"github.com/google/wire"

	"share-shop/pkg/auth"
	"share-shop/pkg/bootstrap"
	"share-shop/pkg/db"
	pkgredis "share-shop/pkg/redis"
	"share-shop/services/gateway-service/internal/biz/repository"
	"share-shop/services/gateway-service/internal/biz/usecase"
	"share-shop/services/gateway-service/internal/data/persistence"
	"share-shop/services/gateway-service/internal/infrastructure/forwarder"
	ratelimitinfra "share-shop/services/gateway-service/internal/infrastructure/redis"
	grpcsvc "share-shop/services/gateway-service/internal/server/grpc"
	httpx "share-shop/services/gateway-service/internal/server/http"
)

func initializeApp() (*kratos.App, error) {
	wire.Build(
		wire.Value("configs/config.yaml"),
		bootstrap.LoadServiceConfig,
		newDBConfig,
		db.NewServicePersistence,
		// 仓储 → usecase
		persistence.NewRouteRepo,
		wire.Bind(new(repository.RouteRepository), new(*persistence.RouteRepo)),
		// 阶段 3 批次 5：JWT manager + 限流器
		newJWTManager,
		newRedisClient,
		newRateLimiter,
		wire.Bind(new(usecase.RateLimiter), new(*ratelimitinfra.RedisRateLimiter)),
		// 阶段 3 批次 5：dev 模式 NoopForwarder；阶段 6 替换为真 grpc client 池
		forwarder.NewNoopForwarder,
		wire.Bind(new(usecase.Forwarder), new(*forwarder.NoopForwarder)),
		usecase.NewGatewayUseCase,
		// handler
		grpcsvc.NewGatewayServiceServer,
		grpcsvc.NewRegister,
		httpx.NewHTTPHandler,
		httpx.NewRegisterRoutes,
		bootstrap.NewServiceAccountVerifier,
		bootstrap.NewApp,
	)
	return nil, nil
}

// newDBConfig 把 bootstrap.ServiceConfig.Persistence 拆成 db.ServiceConfig。
func newDBConfig(cfg bootstrap.ServiceConfig) db.ServiceConfig {
	return cfg.Persistence
}

// newRedisClient 把 cfg.Redis 桥到 redis client（dev 模式 addr 空时返 nil）。
func newRedisClient(cfg bootstrap.ServiceConfig) *pkgredis.Client {
	if cfg.Redis.Addr == "" {
		return nil
	}
	c, _ := pkgredis.NewClient(pkgredis.Config{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	return c
}

// newJWTManager 从 cfg.JWT 桥到 *auth.Manager。
//
// dev 模式 secret 为空时返回 nil（usecase 内 nil-safe，跳过验签）。
func newJWTManager(cfg bootstrap.ServiceConfig) *auth.Manager {
	if cfg.JWT.Secret == "" {
		return nil
	}
	ttl, _ := time.ParseDuration(cfg.JWT.TTL)
	return auth.NewManagerFromParams(auth.Params{
		Secret: []byte(cfg.JWT.Secret),
		Issuer: cfg.JWT.Issuer,
		TTL:    ttl,
	})
}

// newRateLimiter 包装 Redis client 到 RedisRateLimiter。
func newRateLimiter(c *pkgredis.Client) *ratelimitinfra.RedisRateLimiter {
	return ratelimitinfra.NewRedisRateLimiter(c)
}
