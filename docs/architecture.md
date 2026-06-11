# 系统架构

## 总体架构

系统采用**前后端分离 + 微服务**架构：

- 前端：两个独立项目 —— `miniapp`（微信小程序）+ `admin`（管理后台）。
- 后端：7 个 Kratos v2 微服务，按业务域划分，统一通过 `gateway-service` 对外暴露。
- 基础设施：MySQL（持久化）+ Redis（缓存 / 幂等 / 限流）+ Kafka（异步事件）+ Prometheus（指标）。
- 可观测：每个服务自带 `/metrics` + `/healthz` + `/readyz`，OpenTelemetry trace 默认开。

## 拓扑图

```
                       ┌──────────────┐
                       │  微信小程序  │ (Taro + React)
                       └──────┬───────┘
                              │  HTTPS
                              ▼
┌──────────────┐        ┌──────────────┐        ┌────────────────┐
│  管理后台    │───────▶│  gateway-svc │◀───────│ 微信开放平台   │
│  (Vite+antd) │  HTTPS │   (Kratos)   │  内部  │  (wx.login)    │
└──────────────┘        └──────┬───────┘  mTLS  └────────────────┘
                              │  gRPC + HMAC svc-account
       ┌──────────┬───────────┼───────────┬──────────┬──────────┐
       ▼          ▼           ▼           ▼          ▼          ▼
   auth-svc   user-svc   product-svc   order-svc  share-svc  marketing-svc
       │          │           │           │          │          │
       └──────────┴─────┬─────┴─────┬─────┴──────────┘          │
                       ▼           ▼                            │
                    MySQL      Redis/Kafka ───── events ────────┘
```

## 后端微服务

| 服务 | 端口 HTTP/gRPC | 主要职责 |
| --- | --- | --- |
| `auth-service` | 8000 / 9000 | 微信授权、用户名密码登录、JWT 签发 / 刷新、RBAC |
| `user-service` | 8001 / 9001 | 用户档案、三级分销关系、手机号透明加密 |
| `product-service` | 8002 / 9002 | 商品 / SKU 管理、库存预占 / 释放、审计埋点 |
| `order-service` | 8003 / 9003 | 订单状态机、下单幂等、支付回调幂等、支付 |
| `share-service` | 8004 / 9004 | 分享 token 生成、解析、分销返佣 |
| `marketing-service` | 8005 / 9005 | 热门推荐、营销规则、订阅订单事件 |
| `gateway-service` | 8080 / 9080 | 统一入口、JWT 解析、RBAC、限流、路由转发、错误统一 |

每个服务遵循 Kratos 约定目录：`internal/{biz,data,server,service}` + `cmd/`。详见 [backend.md](backend.md)。

## 服务间调用关系

```
                 ┌──────────┐
                 │  gateway │  ← 唯一对外入口
                 └─────┬────┘
                       │ svc-account HMAC
       ┌───────┬───────┼───────┬───────┬──────┐
       ▼       ▼       ▼       ▼       ▼      ▼
     auth    user   product  order   share  marketing
                       │       │       │       ▲
                       │       │       │       │
                       └───────┴───────┴───────┘
                          异步事件（Kafka）
                       - order.created   →  share  / marketing
                       - order.paid      →  share  / marketing
                       - product.updated →  marketing
```

**同步调用**（gRPC + HMAC）：

- `order-service` → `product-service`：下单时预占库存、支付 / 取消时释放
- `order-service` → `share-service`：下单时解析分享 token、记录返佣上下文
- `user-service` → 自身：分销网络查询
- `gateway-service` → 任意：路由转发

**异步事件**（Kafka topic）：

- `order.created` / `order.paid` / `order.completed` / `order.canceled` → share-service（结算返佣）、marketing-service（更新推荐权重）
- `product.updated` → marketing-service（缓存失效）

事件 schema 在 `pkg/events/` 共享，producer / consumer 各自注册到 `pkg/mq`。

## 前端拆分

- `frontend/miniapp`（Taro 3 + React）— 微信小程序端，负责购物、分享、分销、订单。
- `frontend/admin`（Vite + React + antd）— 管理后台，负责商品、订单、用户、分销配置、营销。

两端通过**统一网关**调后端 API，鉴权用 `Authorization: Bearer <JWT>`，网关把 JWT 解析后注入到下游 gRPC metadata（`x-jwt-user-id`、`x-jwt-role`）。

## 数据流

### 登录

```
miniapp  → wx.login() → auth-svc.WxLogin
                       → 调微信开放平台换 openid+session_key
                       → 生成 JWT (HS256, role=user)
                       → 返 { token, refreshToken, expiresIn, userId, role }
```

### 下单

```
miniapp  → gateway  → order-svc.CreateOrder(items, shareToken)
                     → [idem] 检查 Idempotency-Key
                     → [svc-auth] 校验 svc-account HMAC
                     → [biz] 调 product-svc.ReserveStock
                     → [biz] 调 share-svc.ResolveShare(shareToken)
                     → [biz] 写 order + order_item
                     → [event] 发布 order.created 到 Kafka
                     → 返 OrderReply
```

### 支付回调（webhook）

```
wechat-pay → order-svc.PaymentCallback(orderId, txid)
           → [idem] 用 txid 做 Idempotency-Key（30 天内同 txid 不重入）
           → [biz] 校验回调签名（dev 模式 secret 留空 → 跳过）
           → [biz] 状态机 created → paid
           → [event] 发布 order.paid 到 Kafka
           → share-svc 订阅 → 写 commission_log
           → marketing-svc 订阅 → 更新 hot 权重
```

## 部署架构

### 本地（docker-compose）

7 个业务服务 + MySQL + Redis + Kafka + ZK。详见 [deploy/README.md](../deploy/README.md)。

### K8s

```
Internet
  │
  ▼
Ingress (nginx)  ────  /api/*  →  gateway-svc:80
                     /admin/*  →  static (admin dist/)
                     /         →  static (miniapp h5 dist/, 可选)
                                          │
                                          ▼
                                gateway-svc  ──── gRPC mTLS ────►  6 个业务 svc
                                                                          │
                                                              ┌───────────┼───────────┐
                                                              ▼           ▼           ▼
                                                          MySQL        Redis       Kafka
```

所有敏感配置走 K8s `Secret` + `envFrom` 注入。`01-configmap.yaml` **不含**任何 secret（已在 [security.md](security.md) 强调）。

## 项目目录结构

```
share-shop/
├── docs/                    # 设计、部署、安全、API
├── frontend/
│   ├── miniapp/             # 微信小程序 (Taro)
│   ├── admin/               # 管理后台 (Vite + antd)
│   └── shared/              # OpenAPI 生成的 TS 类型
├── backend/
│   ├── go.mod
│   ├── pkg/                 # 跨服务公共库
│   │   ├── bootstrap/
│   │   ├── svcauth/         # 服务账号 HMAC
│   │   ├── idempotency/     # 写操作幂等
│   │   ├── audit/           # 审计事件
│   │   ├── cryptox/         # 字段加密
│   │   ├── errs/            # 统一错误码
│   │   ├── observability/   # 指标 + middleware
│   │   ├── health/          # /healthz / /readyz
│   │   ├── idgen/           # 雪花 ID
│   │   ├── db/              # GORM 封装
│   │   ├── redis/
│   │   ├── mq/              # Kafka
│   │   ├── events/          # 业务事件 schema
│   │   ├── sqlloader/       # SQL 迁移
│   │   └── auth/            # JWT 签发 / 校验
│   ├── services/
│   │   ├── auth-service/
│   │   ├── user-service/
│   │   ├── product-service/
│   │   ├── order-service/
│   │   ├── share-service/
│   │   ├── marketing-service/
│   │   └── gateway-service/
│   ├── scripts/             # codegen / 工具脚本
│   ├── third_party/proto/   # 第三方 proto（google/api/...）
│   └── Makefile
└── deploy/
    ├── Dockerfile
    ├── docker-compose.yml
    └── k8s/
        ├── 00-namespace.yaml
        ├── 01-configmap.yaml
        ├── 02-deployment.template.yaml
        └── 03-ingress.yaml
```

## 接口定义位置

各服务的 gRPC/Protobuf 接口定义存放在 `backend/services/{service}/api/proto/v1/` 目录下。改完 proto 必须重生成（见 [setup.md](setup.md)）。
