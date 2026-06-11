# share-shop backend proto generation Makefile
#
# 重生所有 7 个微服务的 *.pb.go / *_grpc.pb.go / *_http.pb.go + OpenAPI v2 (阶段 4-6)。
# 第三方 proto 依赖（google/api/annotations.proto 等）放在 third_party/proto/。
#
# 用法（在 backend/ 目录下执行）：
#   make proto         # 重生所有 7 个服务
#   make proto-auth    # 单服务（其它服务类似：proto-user / proto-product / proto-order / proto-marketing / proto-share / proto-gateway）
#   make openapi       # 重导出 OpenAPI v2 (JSON) 到 ../docs/openapi/*.json
#   make clean-pb      # 删掉所有 _grpc.pb.go / _http.pb.go（用于强制全量重生）
#   make openapi-clean # 清空 ../docs/openapi/
#
# 工具依赖（PATH 中需包含）：
#   protoc                       来自 apt install protobuf-compiler
#   protoc-gen-go                来自 go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
#   protoc-gen-go-grpc           来自 go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
#   protoc-gen-go-http           来自 go install github.com/go-kratos/kratos/cmd/protoc-gen-go-http@latest
#   protoc-gen-openapiv2 (可选)  来自 go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest
#
# 注意：路径相对 backend/ 目录。

SERVICES := auth user product order marketing share gateway
PROTO_ROOT := .
THIRD_PARTY := third_party/proto
MODULE := share-shop
OPENAPI_OUT := ../docs/openapi

# OpenAPI 生成后会被 protoc 拆到 <OPENAPI_OUT>/services/<svc>/api/proto/v1/*.swagger.json；
# 用脚本搬到平铺的 <OPENAPI_OUT>/<svc>.json，方便前端直接 import。
OPENAPI_FLATTEN := $(shell pwd)/scripts/openapi-flatten.sh

.PHONY: proto
proto: $(addprefix proto-,$(SERVICES))

.PHONY: proto-%
proto-%:
	protoc \
	  --proto_path=$(PROTO_ROOT) \
	  --proto_path=$(THIRD_PARTY) \
	  --go_out=$(PROTO_ROOT) --go_opt=module=$(MODULE) \
	  --go-grpc_out=$(PROTO_ROOT) --go-grpc_opt=module=$(MODULE) \
	  --go-http_out=$(PROTO_ROOT) --go-http_opt=module=$(MODULE) \
	  services/$*-service/api/proto/v1/$*-service.proto

.PHONY: clean-pb
clean-pb:
	find services -name '*_grpc.pb.go' -delete
	find services -name '*_http.pb.go' -delete

# 阶段 4-6：从 *.proto 重导出 OpenAPI v2（JSON）到 $(OPENAPI_OUT)/<svc>.json。
.PHONY: openapi
openapi: $(addprefix openapi-,$(SERVICES))
	./scripts/openapi-index.sh

.PHONY: openapi-%
openapi-%:
	mkdir -p $(OPENAPI_OUT)
	protoc \
	  --proto_path=$(PROTO_ROOT) \
	  --proto_path=$(THIRD_PARTY) \
	  --openapiv2_out=$(OPENAPI_OUT) --openapiv2_opt=allow_delete_body=true \
	  services/$*-service/api/proto/v1/$*-service.proto
	# protoc 把 .swagger.json 落到 services/<svc>/api/proto/v1/ 下；搬到平铺位置
	mv $(OPENAPI_OUT)/services/$*-service/api/proto/v1/$*-service.swagger.json \
	   $(OPENAPI_OUT)/$*-service.json
	rm -rf $(OPENAPI_OUT)/services/$*-service

.PHONY: openapi-clean
openapi-clean:
	rm -rf $(OPENAPI_OUT)

# 阶段 5-5：聚合 index。openapi 目标已默认调它，这里也独立暴露以便补生成。
.PHONY: openapi-index
openapi-index:
	./scripts/openapi-index.sh

# 阶段 6-3：OpenAPI → TypeScript 类型 + fetch 客户端 codegen。
#
# 读 docs/openapi/<svc>-service.json，产 frontend/shared/{api,client}.generated.ts。
# admin / miniapp 都用这一份共享类型（避免两份手写代码漂移）。
#
# 用法：
#   make gen-frontend-types         # 真生成（开发期改 proto 后跑）
#   make gen-frontend-types-check   # CI：与已提交产物对比，不一致 exit 1
.PHONY: gen-frontend-types
gen-frontend-types:
	python3 ./scripts/openapi-ts-codegen.py

.PHONY: gen-frontend-types-check
gen-frontend-types-check:
	python3 ./scripts/openapi-ts-codegen.py --check

# 阶段 5-3：错误码统一 lint。
#
# biz/usecase 层不允许直接 errors.New / fmt.Errorf；
# 所有错误必须用 pkg/errs.Xxx 构造器（让前端能拿到稳定 Reason 字段做 i18n）。
#
# 用法：
#   make lint-errors
#
# 实现：grep 出所有 services/*/internal/biz/usecase/*.go（非 _test.go）里的错误构造，
# 如果有匹配就退出非 0。

.PHONY: lint-errors
lint-errors:
	@echo "==> scanning biz/usecase for raw errors.New / fmt.Errorf ..."
	@leaks=$$(grep -rnE 'errors\.New\(|fmt\.Errorf\(' \
	          services/*/internal/biz/usecase/*.go 2>/dev/null \
	          | grep -v '_test.go' || true); \
	if [ -n "$$leaks" ]; then \
	  echo "::error::biz/usecase 层不允许直接 errors.New / fmt.Errorf，请用 pkg/errs.Xxx 替换："; \
	  echo "$$leaks"; \
	  exit 1; \
	fi; \
	echo "ok - no raw errors leak from biz/usecase"

# 阶段 5-4：buf 静态 lint + breaking 检查。
# buf 不存在时跳过（CI 会用 install buf 步骤）。
.PHONY: lint-buf
lint-buf:
	@if ! command -v buf >/dev/null 2>&1; then \
	  echo "buf not installed; skip (CI installs buf via setup-go cache)"; \
	  exit 0; \
	fi; \
	echo "==> buf lint"; \
	buf lint; \
	echo "==> buf breaking against origin/main"; \
	if git rev-parse --verify origin/main >/dev/null 2>&1; then \
	  buf breaking --against '.git#branch=origin/main'; \
	else \
	  echo "skip breaking: origin/main not fetched (no git history here)"; \
	fi