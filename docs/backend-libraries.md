# 后端公共库（`backend/pkg/`）

所有微服务共享的 Go 库。新增公共能力时优先放这里，避免在服务内重复造轮子。

| 库 | 用途 | 备注 |
| --- | --- | --- |
| [bootstrap](#bootstrap) | 服务启动框架：conf/日志/DB/Redis/Kafka/可观测性/健康检查的 wire provider | 7 个服务统一入口 |
| [idgen](#idgen) | 雪花 ID 生成器 | 替代 UUID，可排序 |
| [db](#db) | GORM/MySQL 连接池封装 | 提供 `New(p *conf.Data_Mysql)` |
| [redis](#redis) | go-redis 客户端封装 | 同上 |
| [mq](#mq) | Kafka producer/consumer 封装 | sarama |
| [events](#events) | 业务事件定义（订单创建/支付/完成等） | 各服务共享 schema |
| [health](#health) | `/healthz` + `/readyz` handler | K8s probe 友好 |
| [observability](#observability) | Prometheus 指标 + 中间件 | 含 HTTP/gRPC middleware |
| [errs](#errs) | 统一错误构造器（`errs.UserNotFound` 等） | 前端能拿到稳定 `reason` 做 i18n |
| [sqlloader](#sqlloader) | 从 `embed.FS` 加载 `*.sql` 并按版本执行 | 启动期轻量级迁移 |
| [svcauth](#svcauth) | 服务账号 mTLS/HMAC 双向认证 | 阶段 7 |
| [idempotency](#idempotency) | 写操作幂等键（Redis NX + 30s 等待） | 阶段 7 |
| [audit](#audit) | 审计事件记录 + 上下文 actor 透传 | 阶段 7 |
| [cryptox](#cryptox) | 敏感字段 AES-256-GCM 加密 | 阶段 7 |
| [auth](#auth) | JWT 签发/校验（被 auth-service 用） | |

## bootstrap

服务启动框架。`bootstrap.New(...)` 返回一组 wire provider：conf、logger、tracer、metrics、DB、Redis、Kafka、健康检查。

```go
// cmd/main.go（每个服务都是同样的骨架）
func main() {
    app := bootstrap.New(bc, bc.Service)
    if err := app.Run(); err != nil { log.Fatal(err) }
}
```

新服务只需要在 `internal/server/grpc/server.go` 与 `http/server.go` 里写业务，并在 `cmd/wire.go` 里 `wire.NewSet(...)` 注入。

## idgen

雪花 ID（64-bit），单实例内单调递增、趋势有序。

```go
import "share-shop/pkg/idgen"

id, err := idgen.Next() // string, e.g. "1829384756394821376"
```

参数（workerId、epoch 等）通过 conf 注入；多实例部署时需保证 workerId 不冲突。

## db

```go
import (
    "share-shop/pkg/db"
    "share-shop/pkg/bootstrap"
)

func NewUserRepo(c *conf.Data, l log.Logger) (*persistence.UserRepo, func(), error) {
    gormDB, cleanup, err := db.New(c.Mysql, l)
    return persistence.NewUserRepo(gormDB), cleanup, err
}
```

内部用 GORM v1，自动 ping、自动 setMaxOpenConns。

## redis

```go
import "share-shop/pkg/redis"

rdb, cleanup, err := redis.New(c.Redis, l)
```

## mq

```go
import "share-shop/pkg/mq"

producer, cleanup, err := mq.NewProducer(c.Kafka.Brokers, l)
producer.Publish(ctx, "share.order.created", payload)
```

消费端用 `mq.NewConsumer` + `Handler` 接口。

## events

跨服务事件 schema（protobuf 或 JSON），各服务 producer/consumer 共用：

```go
import "share-shop/pkg/events"

evt := events.OrderPaidEvent{OrderId: id, UserId: uid, Amount: amt, PaidAt: ts}
producer.Publish(ctx, "order.paid", evt)
```

## health

```go
import "share-shop/pkg/health"

h := health.New(health.WithMySQL(gormDB), health.WithRedis(rdb), health.WithKafka(prod))
http.HandleFunc("/healthz", h.LivenessHandler)
http.HandleFunc("/readyz",  h.ReadinessHandler)
```

## observability

```go
import "share-shop/pkg/observability"

mw := observability.Metrics.Middleware("order-service")
grpcSrv := grpc.NewServer(grpc.UnaryInterceptor(mw))
httpSrv := http.NewServer(http.Middleware(mw))
```

`/metrics` 端点暴露 Prometheus 指标：QPS / 延迟分位 / 错误率 / DB pool。

## errs

```go
import "share-shop/pkg/errs"

return errs.UserNotFound(errs.WithMeta("user_id", id))
return errs.OrderAlreadyPaid(errs.WithMeta("order_id", id))
return errs.Internal(errs.WithCause(err))
```

错误码 → HTTP code 映射在 `errs.HTTPStatus()`，grpc code 映射在 `errs.GRPCStatus()`。前端拿到的是 `{ code, reason, message, metadata }` JSON。

## sqlloader

```go
import "share-shop/pkg/sqlloader"

loader := sqlloader.New(embedFS, sqlloader.WithLogger(l))
err := loader.Run(ctx, gormDB) // 跑 migrations/*.sql
```

`migrations/` 目录里写 `001_init.sql` / `002_add_user_mobile.sql` 这种命名。

## svcauth

服务账号 mTLS / HMAC 双向认证（阶段 7 引入）。**dev 模式 secret 留空 → 透明 no-op，不签发也不校验**。

### Token 格式

```
<base64url(principal)>.<base64url(exp)>.<base64url(hmac-sha256)>
```

3 段，HMAC-SHA256 签名。principal + exp 用 `.` 拼接作 message。

### 签发

```go
import "share-shop/pkg/svcauth"

issuer, err := svcauth.NewIssuer([]byte(secret))
tok, err := issuer.Issue(ctx, svcauth.Principal{
    Service: "gateway-service",
    Roles:   []string{"admin"},
    TTL:     5 * time.Minute,
})
// tok.Token  = "xxx.yyy.zzz"
// tok.ExpiresAt
```

### 校验（gRPC middleware）

```go
import svcauthgrpc "share-shop/pkg/svcauth/grpc"

verifier, _ := svcauth.NewVerifier([]byte(secret))
grpcSrv := grpc.NewServer(
    grpc.UnaryInterceptor(svcauthgrpc.ServerMiddleware(verifier)),
)
```

校验失败 → grpc status `Unauthenticated` + metadata。

### 客户端注入

```go
import svcauthgrpc "share-shop/pkg/svcauth/grpc"

conn, err := grpc.Dial(addr, grpc.WithUnaryInterceptor(
    svcauthgrpc.UnaryClientInterceptor(issuer, &svcauthgrpc.ClientOptions{
        Principal: svcauth.Principal{Service: "order-service"},
    }),
))
```

## idempotency

写操作幂等键（阶段 7 引入）。防止用户重复点击导致重复下单 / 重复回调。

### 用法

```go
import "share-shop/pkg/idempotency"

mgr := idempotency.NewManager(rdb, idempotency.WithTTL(24*time.Hour))
result, err := mgr.Do(ctx, "create_order:user:42:nonce-abc", func(ctx context.Context) (any, error) {
    return bizCreateOrder(ctx, req)
})
```

- 第一次 → 跑 fn，缓存结果到 Redis（key = `idem:<key>`）
- 30s 内同 key 重入 → 阻塞等待第一个完成，复用结果
- 30s 后 → 视为新请求重新跑

### HTTP 集成

`Idempotency-Key` header → 自动包装 handler：

```go
httpSrv := http.NewServer(http.Middleware(idempotency.HTTPMiddleware(mgr)))
```

订单服务 `CreateOrder` 与 `PaymentCallback` 都接了这个中间件。

## audit

审计事件（阶段 7 引入）。记录"谁在什么时间对什么资源做了什么"。

### Event 结构

```go
type Event struct {
    Actor    string                 // 来自 ctx actor
    Action   string                 // e.g. "product.create"
    Resource string                 // e.g. "product:42"
    At       time.Time
    Result   string                 // "ok" / "denied" / "error"
    Meta     map[string]any         // 任意业务元数据
}
```

### Recorder

```go
import "share-shop/pkg/audit"

rec := audit.NewRecorder(memWriter)   // memWriter in-memory
// 或：kafkaWriter / esWriter
```

### 业务埋点

```go
// 在 product-service 的 CreateProduct 内
rec.Emit(ctx, audit.Event{
    Action:   "product.create",
    Resource: fmt.Sprintf("product:%s", product.Id),
    Result:   "ok",
    Meta:     map[string]any{"merchant_id": product.MerchantId},
})
```

### 上下文 actor

```go
ctx = audit.WithActor(ctx, "user:42")
// 后续 Emit 时自动从 ctx 拿 Actor
```

dev 模式默认 `Writer = MemWriter`（仅打日志、不持久化）。prod 应换成 KafkaWriter 把事件送到审计中心。

## cryptox

敏感字段 AES-256-GCM 加密（阶段 7 引入）。**dev 模式 key 留空 → no-op**，加密前后等价；prod 必须在配置中心注入 32-byte 随机 key。

### Box

```go
import "share-shop/pkg/cryptox"

box, err := cryptox.NewBox(key32) // key32 []byte, len == 32
ct, err := box.Encrypt(plaintext) // base64 字符串
pt, err := box.Decrypt(ct)
```

实现细节：

- 算法：AES-256-GCM
- Nonce：每次加密随机 12 字节，前置拼接在密文前
- 输出：base64(nonce || ciphertext || tag)

### 透明加密（user.mobile）

```go
// services/user-service/internal/data/persistence/repo.go
repo := persistence.NewUserRepoWithCryptox(gormDB, box)
// Save / Get 自动 encrypt / decrypt mobile
```

业务代码不感知加密存在。
