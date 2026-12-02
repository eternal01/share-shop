# share-shop 通用 Dockerfile（多 service 复用）
#
# 用法（在 repo 根）：
#   docker build -f deploy/Dockerfile \
#                --build-arg SERVICE=auth-service \
#                -t share-shop/auth-service:dev .
#
# 多阶段构建：
#   1) builder：完整 go toolchain + 拉依赖 + 跑 wire
#   2) runtime：alpine + ca-certs + 二进制
#
# 阶段 4-3：把 7 个服务统一用一个 Dockerfile，靠 --build-arg SERVICE 切换。

# ---------- builder ----------
FROM golang:1.25.0-alpine AS builder

ARG SERVICE
ENV SERVICE=${SERVICE}

# 装 protoc / protoc-gen-go / protoc-gen-go-grpc / protoc-gen-go-http（proto 重生成用）
RUN apk add --no-cache git ca-certificates protobuf protobuf-dev
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest \
    && go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest \
    && go install github.com/go-kratos/kratos/cmd/protoc-gen-go-http@latest \
    && go install github.com/google/wire/cmd/wire@latest

WORKDIR /src

# 1) 先拉 go.mod / go.sum（缓存命中）
COPY backend/go.mod backend/go.sum ./backend/
WORKDIR /src/backend
RUN go mod download

# 2) 拷源码
COPY backend/ ./

# 3) 重生 wire_gen.go（保持仓库同步）
RUN wire ./services/${SERVICE}/cmd

# 4) 编译二进制
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /out/app \
    ./services/${SERVICE}/cmd

# ---------- runtime ----------
FROM alpine:3.20 AS runtime
ARG SERVICE
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /out/app /app/app
COPY backend/services/${SERVICE}/configs /app/configs

# 阶段 4-2：暴露 HTTP（healthz / readyz / metrics 在 HTTP 端口）
EXPOSE 8000 9000

ENV TZ=Asia/Shanghai \
    SERVICE_NAME=${SERVICE}

ENTRYPOINT ["/app/app"]
