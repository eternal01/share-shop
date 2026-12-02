# 部署方案

本仓库提供本地（docker-compose）与生产（Kubernetes）两套部署资源，统一被 7 个 Go 微服务复用。前端管理后台 / 小程序 H5 是纯静态文件，部署到任意 CDN / nginx / k8s ingress 即可。

## 运行环境

| 组件 | 版本 |
| --- | --- |
| Go | 1.25.0 |
| Node | 22 |
| MySQL | 8.x |
| Redis | 7.x |
| Kafka | 3.x（带 Zookeeper 或 KRaft） |
| Kubernetes | 1.27+ |
| Docker | 24+ |

## 服务部署总览

| 服务 | HTTP 端口 | gRPC 端口 | 数据库 / 表 |
| --- | --- | --- | --- |
| gateway-service | 8080 | 9080 | 无（聚合） |
| auth-service | 8000 | 9000 | `share_shop.auth` / `auth_session` |
| user-service | 8001 | 9001 | `share_shop.user` / `user_distribution` / `user_wallet` |
| product-service | 8002 | 9002 | `share_shop.product` / `merchant` / `stock_reservations` |
| order-service | 8003 | 9003 | `share_shop.order` / `order_item` / `event_outbox` |
| share-service | 8004 | 9004 | `share_shop.share_record` / `commission_log` |
| marketing-service | 8005 | 9005 | `share_shop.recommendation` |

> 端口与 `backend/services/*/configs/config.yaml` 的 `server.http.addr` / `server.grpc.addr` 一致。

## 构建产物

### 后端

`deploy/Dockerfile` 是多阶段构建：

```dockerfile
FROM golang:1.25.0-alpine AS build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ .
ARG SERVICE
RUN CGO_ENABLED=0 go build -o /out/app ./services/${SERVICE}-service/cmd

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=build /out/app /app
ENTRYPOINT ["/app"]
```

`build-arg SERVICE=<svc>` 决定编译哪个服务。

### 前端

- `frontend/admin/dist/` — Vite build 产物。
- `frontend/miniapp/dist/` — Taro `build:weapp`（微信开发者工具上传）或 `build:h5`（h5 静态站点）。

## 本地（docker-compose）

[deploy/docker-compose.yml](../deploy/docker-compose.yml) 编排 7 service + MySQL + Redis + Kafka + ZK。

```bash
cd deploy
docker compose -f docker-compose.yml build
docker compose -f docker-compose.yml up -d
```

启动顺序：mysql/redis/kafka/zookeeper 先行 → 业务服务并行起 → gateway 最后。

业务服务暴露端口（与 `configs/config.yaml` 一致）：

| 服务 | HTTP | gRPC |
| --- | --- | --- |
| auth-service | 8000 | 9000 |
| user-service | 8001 | 9001 |
| product-service | 8002 | 9002 |
| order-service | 8003 | 9003 |
| share-service | 8004 | 9004 |
| marketing-service | 8005 | 9005 |
| gateway-service | 8080 | 9080 |

> 端口 8000/9000 是容器内端口；宿主机映射见 `docker-compose.yml`。

## K8s

[deploy/k8s/](../deploy/k8s/) 下：

- `00-namespace.yaml` — `share-shop` namespace
- `01-configmap.yaml` — 通用配置（DB/Redis/Kafka/下游地址），**不含 secret**
- `02-deployment.template.yaml` — 单服务 Deployment + Service 模板
- `03-ingress.yaml` — 网关 Ingress
- `04-migration-job.yaml` — MySQL 初始化/迁移 Job

操作步骤：

> `001-share-shop.sql` 是新库初始化脚本，不会修改已经存在的表；`002` 补订单幂等与库存预占字段/表。历史 `auth_users` 对齐使用独立工具，K8s Job 不会自动执行。先在生产数据副本上验证；迁移遇到 ID、OpenID、推荐码或分销关系冲突会停止，需人工解决后再重试。不要在生产库直接试跑未经验证的迁移。

```bash
kubectl apply -f deploy/k8s/00-namespace.yaml
kubectl apply -f deploy/k8s/01-configmap.yaml

# Secret 由部署系统创建，不要提交明文到仓库。
kubectl -n share-shop create secret generic share-shop-secrets \
  --from-literal=MYSQL_ROOT_PASSWORD='<mysql-root-password>' \
  --dry-run=client -o yaml | kubectl apply -f -

# 打包初始化脚本和增量迁移；执行前先备份并在同版本 MySQL 测试数据副本验证。
kubectl -n share-shop create configmap share-shop-db-migrations \
  --from-file=001-share-shop.sql=deploy/mysql/init.sql \
  --from-file=002-order-idempotency-reservations.sql=deploy/mysql/migrations/002-order-idempotency-reservations.sql \
  --dry-run=client -o yaml | kubectl apply -f -
kubectl -n share-shop delete job share-shop-db-migrate --ignore-not-found
kubectl apply -f deploy/k8s/04-migration-job.yaml
kubectl -n share-shop wait --for=condition=complete job/share-shop-db-migrate --timeout=5m

# 存量库用户对齐：先通过 Secret 管理方式注入 MYSQL_DSN，默认只读 dry-run。
cd backend
go run ./cmd/migrate-auth-users
# 检查报告并在备份/演练通过后，显式指定 schema 才会写入。
go run ./cmd/migrate-auth-users --apply --confirm-schema=share_shop
cd ..

# 对 7 个服务各生成一份 deployment/service：
for svc in auth user product order share marketing gateway; do
  case $svc in
    gateway) HTTP_PORT=80; PORT=9080 ;;
    *)       HTTP_PORT=80; PORT=90${svc:0:1}00 ;;  # 9000/9100/...
  esac
  sed -e "s/{{SERVICE}}/${svc}-service/g" \
      -e "s/{{HTTP_PORT}}/${HTTP_PORT}/g" \
      -e "s/{{PORT}}/${PORT}/g" \
      deploy/k8s/02-deployment.template.yaml \
    | kubectl apply -f -
done

kubectl apply -f deploy/k8s/03-ingress.yaml
```

镜像使用 `share-shop/<service>:dev` tag；本地 kind 集群需先：

```bash
kind load docker-image share-shop/auth-service:dev share-shop/user-service:dev ...
```

## 可观测性

### 指标

每个服务在 HTTP/gRPC server 启动时挂载 `pkg/observability.Metrics.Middleware()`，配合 `02-deployment.template.yaml` 里的 `prometheus.io/scrape` annotation，Prometheus 可直接抓取 `/metrics`。

K8s 上配 ServiceMonitor：

```yaml
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: share-shop
  namespace: share-shop
spec:
  selector:
    matchLabels:
      app: share-shop
  endpoints:
    - port: http
      path: /metrics
      interval: 30s
```

### 健康检查

`pkg/health.Handler` 已挂载到 HTTP server：

- `GET /healthz` → 始终 200（liveness）
- `GET /readyz` → 200 当 MySQL/Redis/Kafka 都通；否则 503（readiness）

K8s `livenessProbe` / `readinessProbe` 已直接指向这两个端点。

### 链路追踪

每个服务默认开 OpenTelemetry，trace 输出 stdout。生产建议对接 Jaeger / Tempo：

```yaml
# backend/services/<svc>/configs/config.yaml
tracer:
  endpoint: "http://jaeger-collector:14268/api/traces"
```

### 日志

dev 模式：stdout，JSON 格式。生产建议接 Loki / ELK。每个服务日志自带 `service=<svc>`、`trace_id`、`user_id`（如可获取）。

## 前端部署

### 管理后台

```bash
cd frontend/admin
npm install
npm run build
# dist/ 下的静态文件丢到任意 nginx / S3 / CDN
```

Nginx 示例：

```nginx
server {
  listen 80;
  server_name admin.example.com;
  root /var/www/admin;
  index index.html;

  location / {
    try_files $uri $uri/ /index.html;  # SPA
  }

  location /api/ {
    proxy_pass http://gateway-service:8080;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
  }
}
```

### 小程序 H5（可选）

```bash
cd frontend/miniapp
SHARE_SHOP_API_BASE=https://api.example.com npm run build:h5
# dist/ 丢到任意静态托管
```

### 小程序 weapp

```bash
cd frontend/miniapp
npm run build:weapp
# 用"微信开发者工具"上传 dist/ 即可
```

## 密钥 / 配置管理

详见 [security.md](security.md) 的"密钥 / 凭据管理"一节。要点：

- `deploy/docker-compose.yml` 的 `MYSQL_ROOT_PASSWORD=password` **仅 dev**。
- `deploy/k8s/01-configmap.yaml` **不含**任何 secret（CI 用 grep 校验）。
- 生产 secret 走 K8s `Secret` + `envFrom.secretRef`，或对接 Vault。

## 滚动升级

镜像 tag 用 `dev-<short-sha>` 或 `v0.1.0` 之类的语义版本，避免 `:latest`。

```bash
kubectl set image deployment/auth-service \
  auth-service=share-shop/auth-service:dev-abc1234 \
  -n share-shop

# 观察
kubectl rollout status deployment/auth-service -n share-shop
```

## 回滚

```bash
kubectl rollout undo deployment/auth-service -n share-shop
```

数据迁移是单独的步骤（用 `kubectl exec` 跑 migrate 脚本或 Job 资源），不要塞到应用镜像里。

## 监控告警建议

- Pod OOM / CPU > 80% 持续 5min
- 任意 5xx 率 > 1% 持续 5min
- `/readyz` 失败持续 1min（说明下游 DB / Redis / Kafka 不通）
- Kafka consumer lag > 10000 持续 5min（事件积压）

告警规则由部署方在 Alertmanager / Grafana 配置；本仓库不内置。
