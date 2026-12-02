//go:build wireinject
// +build wireinject

package main

import (
	"time"

	"github.com/go-kratos/kratos/v2"
	"github.com/google/wire"

	pkgauth "share-shop/pkg/auth"
	"share-shop/pkg/bootstrap"
	"share-shop/pkg/db"
	pkgredis "share-shop/pkg/redis"
	"share-shop/pkg/svcauth"
	"share-shop/services/auth-service/internal/biz/repository"
	"share-shop/services/auth-service/internal/biz/usecase"
	"share-shop/services/auth-service/internal/data/cache"
	"share-shop/services/auth-service/internal/data/external"
	"share-shop/services/auth-service/internal/data/persistence"
	grpcclient "share-shop/services/auth-service/internal/infrastructure/grpcclient"
	grpcsvc "share-shop/services/auth-service/internal/server/grpc"
	httpx "share-shop/services/auth-service/internal/server/http"
)

func initializeApp() (*kratos.App, error) {
	wire.Build(
		wire.Value("configs/config.yaml"),
		bootstrap.LoadServiceConfig,
		newDBConfig,
		db.NewServicePersistence,
		// Redis / JWT / WX 配置 → 工厂
		newRedisConfig,
		pkgredis.NewClient,
		newJWTConfig,
		pkgauth.NewManagerFromParams,
		newWXConfig,
		external.NewWXClient,
		newCacheTTL,
		// 缓存 / 仓储（仓储接 *db.ServicePersistence，wire 内部 wire.FieldsOf 拆 DB + Queries）
		cache.NewAuthCache,
		persistence.NewAuthRepo,
		persistence.NewAdminRepo,
		wire.Bind(new(repository.AuthRepository), new(*persistence.AuthRepo)),
		wire.Bind(new(repository.AdminRepository), new(*persistence.AdminRepo)),
		// auth 登录时向 user-service 确保业务用户存在，再签发 JWT。
		newSvcAuthIssuer,
		newUserClient,
		wire.Bind(new(usecase.UserProvisioner), new(*grpcclient.UserClient)),
		// usecase
		usecase.NewAuthUseCase,
		// handler
		grpcsvc.NewAuthServiceServer,
		grpcsvc.NewRegister,
		httpx.NewHTTPHandler,
		httpx.NewRegisterRoutes,
		bootstrap.NewServiceAccountVerifier,
		bootstrap.NewApp,
	)
	return nil, nil
}

// newDBConfig 把 bootstrap.ServiceConfig.Persistence 拆成 db.ServiceConfig。
func newUserClient(cfg bootstrap.ServiceConfig, issuer *svcauth.Issuer) *grpcclient.UserClient {
	return grpcclient.NewUserClient(cfg.Clients.User, issuer)
}

func newSvcAuthIssuer(cfg bootstrap.ServiceConfig) *svcauth.Issuer {
	sa := cfg.ServiceAccount
	if sa.Secret == "" || sa.Principal == "" {
		return nil
	}
	issuer, _ := svcauth.NewIssuer(sa.Principal, []byte(sa.Secret))
	return issuer
}

func newDBConfig(cfg bootstrap.ServiceConfig) db.ServiceConfig {
	return cfg.Persistence
}

// newRedisConfig 把 bootstrap.ServiceConfig.Redis 转成 pkg/redis.Config。
func newRedisConfig(cfg bootstrap.ServiceConfig) pkgredis.Config {
	return pkgredis.Config{
		Addr: cfg.Redis.Addr,
		DB:   cfg.Redis.DB,
	}
}

// newJWTConfig 把 bootstrap.ServiceConfig.JWT 转成 pkg/auth.Params（wire 单一返回值）。
//
// 解析 ttl 失败时降级 24h，避免 wire 阶段 panic；运行期靠 ServiceConfig 校验。
func newJWTConfig(cfg bootstrap.ServiceConfig) pkgauth.Params {
	ttl := 24 * time.Hour
	if cfg.JWT.TTL != "" {
		if d, err := time.ParseDuration(cfg.JWT.TTL); err == nil {
			ttl = d
		}
	}
	return pkgauth.Params{
		Secret: []byte(cfg.JWT.Secret),
		Issuer: cfg.JWT.Issuer,
		TTL:    ttl,
	}
}

// newWXConfig 把 bootstrap.ServiceConfig.WX 转成 external.WXConfig。
func newWXConfig(cfg bootstrap.ServiceConfig) external.WXConfig {
	return external.WXConfig{
		AppID:     cfg.WX.AppID,
		AppSecret: cfg.WX.AppSecret,
		Endpoint:  cfg.WX.Endpoint,
	}
}

// newCacheTTL 把 bootstrap.ServiceConfig.JWT.TTL 解析为 time.Duration 给 cache.NewAuthCache。
func newCacheTTL(cfg bootstrap.ServiceConfig) time.Duration {
	if cfg.JWT.TTL == "" {
		return time.Hour
	}
	if d, err := time.ParseDuration(cfg.JWT.TTL); err == nil {
		return d
	}
	return time.Hour
}
