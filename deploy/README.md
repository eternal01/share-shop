# share-shop 部署文件（阶段 4-3）

本目录提供本地 / K8s 两套部署资源，统一被 7 个 Go 微服务复用。

## 目录

```
deploy/
├── Dockerfile                 # 多阶段构建：build → alpine runtime
├── docker-compose.yml         # 7 service + MySQL + Redis + Kafka + ZK（dev 用）
└── k8s/
    ├── 00-namespace.yaml      # share-shop 命名空间
    ├── 01-configmap.yaml      # 通用配置（DB/Redis/Kafka/下游地址）
    ├── 02-deployment.template.yaml   # 单服务 Deployment + Service 模板
    └── 03-ingress.yaml        # 网关 Ingress
```

## 本地（docker compose）

```bash
cd /workspace/Golang/src/share-shop
docker compose -f deploy/docker-compose.yml build
docker compose -f deploy/docker-compose.yml up -d
```

启动顺序：mysql/redis/kafka/zookeeper 先行 → 业务服务并行起 → gateway 最后。

业务服务暴露端口（与 [backend/services/*/configs/config.yaml](backend/services/*/configs/config.yaml) 的 `server.http.addr` 一致）：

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

```bash
kubectl apply -f deploy/k8s/00-namespace.yaml
kubectl apply -f deploy/k8s/01-configmap.yaml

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

## 与可观测性的对接

阶段 4-1 的 `pkg/observability.Metrics.Middleware()` 已在每个 HTTP/gRPC server 注册，配合 `02-deployment.template.yaml` 里的 `prometheus.io/scrape` annotation，Prometheus 可直接抓取 `/metrics`。

阶段 4-2 的 `pkg/health.Handler` 已挂载到 HTTP server：

- `GET /healthz` → 始终 200（liveness）
- `GET /readyz` → 200 当 MySQL/Redis/Kafka 都通；否则 503（readiness）
- K8s `livenessProbe` / `readinessProbe` 已直接指向这两个端点。

## 安全说明

- `docker-compose.yml` 中的 `MYSQL_ROOT_PASSWORD=password` 仅 dev 用；生产 K8s 应通过 `Secret` 注入。
- `01-configmap.yaml` 不含任何 secret / token；所有敏感字段（wx app_secret、jwt secret、支付 key）应走 `Secret` + 配置中心，不入 Git。