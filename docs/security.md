# 安全说明

跨多层（网关 / 服务间 / 数据）落地的安全策略，**dev 与 prod 行为有意区分**。本文档是规范，**实际生效代码** 是 `backend/pkg/{svcauth,idempotency,audit,cryptox}` 及 bootstrap 配置。

## 总览

| 层 | 防护 | dev 模式 | prod 模式 |
| --- | --- | --- | --- |
| API 网关 | JWT 鉴权 + RBAC | dev secret 留空 → **跳过签名校验**（不推荐上 prod） | HS256 + role claim + 路由级 RBAC |
| 服务间 gRPC | 服务账号 mTLS / HMAC | `service_account.secret=""` → **不签发不校验** | HMAC-SHA256 双向，TTL 5 min |
| 写操作幂等 | `Idempotency-Key` | 默认 TTL 24h | 同上，可调到 7d |
| 审计 | Actor + Action + Resource | `MemWriter`（仅日志） | Kafka → 审计中心 |
| 敏感字段 | AES-256-GCM | `cryptox.key=""` → **no-op**（明文落库） | 32-byte 随机 key，KMS 管理 |

dev 模式的"透明 no-op"是为了本地起服务不踩坑；**任何通往 prod 的部署都必须显式配置 secret/key**。

## 1. JWT 鉴权（用户层）

- 签发：[auth-service](../backend/services/auth-service) 的 `WxLogin` / `Login` / `RefreshToken`。
- 校验：每个服务 HTTP/gRPC server 启动时挂 `pkg/auth` 的中间件（dev 模式 `secret=""` → 跳过）。
- 角色：JWT claims 里带 `role`（`user` / `merchant` / `admin`）。
- 网关：解析 JWT → 注入到下游 gRPC metadata（`x-jwt-user-id`、`x-jwt-role`）。

## 2. 服务账号 mTLS / HMAC

服务间互调（order-service → share-service）必须带服务账号。详见 [backend-libraries.md#svcauth](backend-libraries.md#svcauth)。

- **dev 模式**：`config.yaml` 里 `service_account.secret=""` → `bootstrap.NewServiceAccountVerifier` 返回 `nil`；`svcauth.NewIssuer` 同样返 `nil`。所有调用走未加签的原始 metadata，行为与"未接入"一致。
- **prod 模式**：
  - 服务账号 secret 由配置中心（K8s Secret / Vault）注入，**不入 Git**。
  - 所有 client 用 `svcauthgrpc.UnaryClientInterceptor(issuer, ...)` 签发短期 token。
  - 所有 server 用 `svcauthgrpc.ServerMiddleware(verifier)` 校验 + 把 `principal` 注入 ctx。

> 长期方向：mTLS（spiffe/istio），HMAC 是过渡方案。

## 3. 写操作幂等

`Idempotency-Key` 头 + Redis NX 锁。详见 [backend-libraries.md#idempotency](backend-libraries.md#idempotency)。

- 接入点：`order-service.CreateOrder` 与 `order-service.PaymentCallback`。
- TTL：默认 24h。
- 冲突窗口：30s 内同 key 重入会阻塞等待首个完成；30s 后视为新请求。

> 网关层透传 `Idempotency-Key`（不在网关侧消费），让下游服务自行判定。

## 4. 审计日志

`pkg/audit.Recorder` 记录"谁在什么时间对什么资源做了什么"。详见 [backend-libraries.md#audit](backend-libraries.md#audit)。

- 接入点：`product-service.CreateProduct` / `UpdateProduct` / `DeleteProduct`（在阶段 7-3 接入）。
- 上下文：上游中间件把 `x-jwt-user-id` 解析成 `audit.WithActor(ctx, "user:42")`。
- dev 模式：`MemWriter`，事件打到日志。
- prod 模式：换成 `KafkaWriter` → 审计中心 / SIEM。

## 5. 敏感字段加密

`pkg/cryptox.Box` 提供 AES-256-GCM。详见 [backend-libraries.md#cryptox](backend-libraries.md#cryptox)。

- 接入点：`user-service.UserRepo`，对 `mobile` 字段透明加解密。
- dev 模式：`cryptox.key=""` → no-op，明文落库（仅 dev）。
- prod 模式：32-byte 随机 key 通过配置中心注入；CI 上 K8s Secret 挂载。

## 6. 密钥 / 凭据管理

### 不入 Git

- 任何 secret / token / private key。
- `backend/services/*/configs/config.yaml` 里的 `service_account.secret`、`cryptox.key`、`data.mysql.dsn` 里的密码、`auth.wx.app_secret`、`payment.callback_secret`。
- `deploy/k8s/01-configmap.yaml`：**已确认不含**任何 secret（CI 中可加 `grep -iE 'password|secret|token' 01-configmap.yaml` 校验）。
- `deploy/docker-compose.yml` 的 `MYSQL_ROOT_PASSWORD=password` **仅 dev**，并已在文件内加注释。

### 注入方式

- **本地 dev**：直接写 `config.yaml` 留空（或 dev 默认值）。`docker-compose.yml` 的 mysql root 密码是 `password`，只为本地。
- **CI / staging**：用 GitHub Actions Secret / GitLab CI Variable。
- **生产 K8s**：
  - JWT secret / 服务账号 secret / cryptox key → `Secret` 资源，Pod 用 `envFrom.secretRef` 挂载。
  - 数据库密码 / Kafka SASL → 同上。
  - 推荐对接 Vault / Sealed Secrets，由 operator 注入。

### 密钥轮转

- 服务账号 secret：滚动升级时建议双签（v1 + v2），观察 24h 后切到 v2。
- cryptox key：透明字段加密不支持原地轮转，需要 re-encrypt（写脚本跑全表）。建议：上线时一次性 re-encrypt 老数据，配置中心 key 编号 `v1`，轮转时切到 `v2`，re-encrypt，`v1` 退役。

## 7. RBAC

- 网关层按 JWT `role` 路由到不同 backend 集群（小程序 vs 管理端），同时对管理端路由做精细化 RBAC。
- 服务层暂未做 row-level 权限（业务模型简单）；未来在 `biz` 层加 `policy.Check(ctx, resource, action)`。

## 8. 限流

- 网关层（`gateway-service`）：按 `user_id` 滑窗（默认 100 QPS）+ 按 IP 漏斗。
- 暂未在 service 层做二次限流。

## 9. 输入校验

- Kratos HTTP 默认用 `httpx.Validate` 校验 proto 字段约束（`required` / `gt` / `len`）。
- 业务校验放 `biz/usecase` 层，失败用 `errs.Validation` 包装。

## 10. 审计 + 告警对接

审计事件最终落到 Kafka topic `audit.events`（prod）。告警侧建议：

- 同 actor 1 分钟内 5+ 次 `denied` → 触发告警
- 同 user 1 小时 100+ 次 `payment.callback` → 触发反欺诈审查
- 任何 service 的 `*_grpc.method` 5xx 率 > 1% → 触发 oncall

具体规则由部署方在 Prometheus / 审计中心配置；本仓库不内置。
