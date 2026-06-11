#!/usr/bin/env bash
# 阶段 5-5：OpenAPI 聚合索引。
#
# 读 ../docs/openapi/<service>.json，生成 ../docs/openapi/index.json，
# 包含所有 7 个服务的元信息（title / version / path 数 / 暴露的路径前缀）。
#
# 用法：
#   ./scripts/openapi-index.sh
#
# 设计目的：前端 Swagger UI / codegen 工具只需拉 1 个 index 文件，
# 不用读 7 份分散的 swagger.json。

set -euo pipefail

OUT_DIR="$(cd "$(dirname "$0")/.." && pwd)/../docs/openapi"
INDEX="$OUT_DIR/index.json"
TMP="$(mktemp)"

trap 'rm -f "$TMP"' EXIT

SERVICES=(auth user product order share marketing gateway)

{
  echo "{"
  echo '  "version": "1.0.0",'
  echo '  "generated_at": "'"$(date -u +%Y-%m-%dT%H:%M:%SZ)"'",'
  echo '  "services": ['
  first=1
  for svc in "${SERVICES[@]}"; do
    f="$OUT_DIR/${svc}-service.json"
    if [ ! -f "$f" ]; then
      echo "skip: $f missing" >&2
      continue
    fi
    if [ $first -eq 0 ]; then echo ","; fi
    first=0
    python3 - "$f" <<'PY'
import json, sys
p = sys.argv[1]
with open(p) as fh:
    d = json.load(fh)
title = d.get("info", {}).get("title", "")
ver = d.get("info", {}).get("version", "")
paths = sorted(d.get("paths", {}).keys())
prefixes = sorted({("/" + p.split("/", 2)[1]) if p.count("/") >= 2 else p for p in paths})
obj = {
    "name": p.split("/")[-1].replace(".json", ""),
    "file": p.split("/")[-1],
    "title": title,
    "version": ver,
    "path_count": len(paths),
    "path_prefixes": prefixes,
}
print(json.dumps(obj, ensure_ascii=False, indent=4), end="")
PY
  done
  echo
  echo "  ]"
  echo "}"
} > "$INDEX"

echo "==> wrote $INDEX"
ls -la "$INDEX"