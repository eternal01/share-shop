# 设计文档

## 领域驱动设计
后端微服务内部采用 Kratos 推荐的目录约定，结合 DDD 分层模式：
- `internal/biz`：业务领域模型、实体、领域服务、仓储接口、用例、DTO
- `internal/data`：数据访问、缓存、MQ、外部适配
- `internal/server`：HTTP/gRPC 服务器、路由、请求中间件

同时保留 DDD 概念表达：
- domain：实体、领域服务、仓储接口、领域事件
- application：应用服务、用例、DTO
- infrastructure：数据库、缓存、MQ、外部适配
- interfaces：HTTP/gRPC、网关接口、请求中间件

## 主要实体与数据库表设计
### 用户模块
- `user`
  - `id`, `openid`, `mobile`, `nickname`, `parent_id`, `level`, `referral_code`, `status`, `created_at`, `updated_at`, `deleted_at`
- `user_distribution`
  - `id`, `user_id`, `referrer_id`, `level`, `path`, `created_at`, `updated_at`, `deleted_at`
- `user_wallet`
  - `id`, `user_id`, `points`, `balance`, `currency_type`, `created_at`, `updated_at`, `deleted_at`

### 商品模块
- `product`
  - `id`, `merchant_id`, `name`, `category`, `sku`, `price`, `stock`, `status`, `image`, `description`, `created_at`, `updated_at`, `deleted_at`
- `merchant`
  - `id`, `name`, `type`, `status`, `created_at`, `updated_at`, `deleted_at`

### 订单模块
- `order`
  - `id`, `user_id`, `status`, `total_amount`, `pay_amount`, `share_token`, `payment_method`, `created_at`, `updated_at`, `deleted_at`
- `order_item`
  - `id`, `order_id`, `product_id`, `quantity`, `unit_price`, `created_at`, `updated_at`, `deleted_at`

### 分享与返佣
- `share_record`
  - `id`, `share_user_id`, `product_id`, `share_token`, `channel`, `expires_at`, `created_at`, `updated_at`, `deleted_at`
- `commission_config`
  - `id`, `level`, `ratio`, `currency_type`, `status`, `created_at`, `updated_at`, `deleted_at`
- `commission_log`
  - `id`, `order_id`, `beneficiary_user_id`, `level`, `amount`, `currency`, `status`, `created_at`, `updated_at`, `deleted_at`

### 推荐模块
- `recommendation`
  - `id`, `product_id`, `score`, `reason`, `type`, `created_at`, `updated_at`, `deleted_at`

## 认证与网关流程
### 小程序登录流程
1. 小程序调用 `wx.login` 获取临时 code。
2. 前端提交 `code` 到 `auth-service` 的 `/api/v1/auth/wx-login`。
3. `auth-service` 调用微信开放平台接口换取 `openid` 和 `session_key`。
4. 若新用户则创建用户记录，若已存在则更新用户资料。
5. `auth-service` 生成 JWT，并返回给前端。
6. 小程序后续请求通过 `Authorization: Bearer <token>` 访问网关。

### 管理端登录流程
1. 管理账号输入用户名/密码。
2. 前端提交 `POST /api/v1/auth/login`。
3. `auth-service` 验证账号密码并返回 JWT。
4. JWT 中包含角色信息与权限声明。

### gateway-service 责任
- 解析并验证 JWT
- 校验请求来源（小程序/管理端）与 RBAC 权限
- 转发请求到对应后端服务
- 统一错误处理、限流、监控与日志

### 服务间安全
- 内部服务通信可基于 mTLS 或服务账号认证
- 所有消息队列事件只携带必要业务上下文，不直接暴露敏感凭证

## 订单与事件驱动
- `order-service` 负责订单状态机，并发布订单生命周期事件
- `share-service` 订阅订单支付/完成事件进行返佣计算
- `marketing-service` 订阅订单事件更新热门推荐权重
