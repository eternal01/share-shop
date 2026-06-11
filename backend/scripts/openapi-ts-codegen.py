#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""阶段 6-3：OpenAPI → TypeScript 类型 + fetch 客户端 codegen。

读 backend/../docs/openapi/<svc>-service.json（每个服务一份 OpenAPI v2），
合并成两份产物：

  1. frontend/shared/api.generated.ts
     - 所有 7 个服务的 TypeScript interface（与 OpenAPI definitions 对齐）
     - 字段名沿用 OpenAPI 的 camelCase，与 axios / Taro.request 序列化结果一致
     - 路径前缀 /api/v1/... 保留，bigint 字段用 `string`（protobuf int64）

  2. frontend/shared/client.generated.ts
     - 每个 operationId 一个 typed fetch wrapper
     - 返回 `Promise<Reply>`，参数用 path / query / body 三组强类型
     - 业务错误：HTTP 200 + { code, message } 仍 reject（http 拦截器统一处理）

用法：
  ./scripts/openapi-ts-codegen.py            # 生成到 frontend/shared/
  ./scripts/openapi-ts-codegen.py --check    # CI 模式：与已提交产物对比，不一致 exit 1

设计取舍：
- 不用 openapi-typescript / openapi-generator：避免引入 Java / Node 全套工具链，
  仓库里 7 个服务 17 个 path 总共也才 50+ 定义，自己写 ~200 行 Python 反而更可控。
- 不生成 Zod / Yup 校验：现阶段没运行时校验需求，TS 编译期类型够用。
- 不生成 server stub：后端是 Kratos，proto 已经直出 _http.pb.go，前端只读。
"""

from __future__ import annotations

import argparse
import json
import os
import sys
from pathlib import Path
from typing import Any

# ---- 路径配置 ----

REPO_ROOT = Path(__file__).resolve().parent.parent.parent  # share-shop/
OPENAPI_DIR = REPO_ROOT / "docs" / "openapi"
FRONTEND_SHARED = REPO_ROOT / "frontend" / "shared"

SERVICES = ["auth", "user", "product", "order", "share", "marketing", "gateway"]

# ---- 类型映射 ----

TYPE_MAP: dict[str, str] = {
    "string": "string",
    "integer": "number",
    "number": "number",
    "boolean": "boolean",
    "array": "unknown[]",
    "object": "Record<string, unknown>",
}

INT64_FMT = "int64"
INT32_FMT = "int32"


def map_field_type(schema: dict[str, Any]) -> str:
    """把 OpenAPI property schema 映射成 TS 类型。"""
    if "$ref" in schema:
        return schema["$ref"].rsplit("/", 1)[-1]
    if "type" not in schema:
        return "unknown"
    t = schema["type"]
    if t == "array":
        items = schema.get("items", {})
        return f"{map_field_type(items)}[]"
    if t == "integer" and schema.get("format") == INT64_FMT:
        # protobuf int64 → TS string（避免精度丢失）
        return "string"
    return TYPE_MAP.get(t, "unknown")


def emit_interface(name: str, defn: dict[str, Any], lines: list[str]) -> None:
    """把单个 OpenAPI definition 写成 TS interface。"""
    if defn.get("type") != "object":
        return
    props = defn.get("properties") or {}
    if not props:
        # 避免空 interface {} TS 警告
        lines.append(f"export type {name} = Record<string, never>;")
        lines.append("")
        return
    lines.append(f"export interface {name} {{")
    for prop, sub in props.items():
        opt = "" if is_required(defn, prop) else "?"
        ts_type = map_field_type(sub)
        comment = ""
        if sub.get("description"):
            comment = f"  /** {sub['description']} */\n"
        lines.append(f"{comment}  {prop}{opt}: {ts_type};")
    lines.append("}")
    lines.append("")


def is_required(defn: dict[str, Any], prop: str) -> bool:
    """OpenAPI v2 的 required 是数组（v3 是 list of names），v2 里其实就是
    非 required 字段都 optional；我们默认所有字段 optional，更宽松。"""
    required = defn.get("required") or []
    return prop in required


# ---- definitions / paths 解析 ----


def gen_types_and_client(spec_path: Path) -> tuple[list[str], list[str]]:
    """返回 (types_lines, client_lines) 两段。"""
    with spec_path.open() as fh:
        spec = json.load(fh)

    types_lines: list[str] = []
    client_lines: list[str] = []

    svc = spec_path.stem.replace("-service", "")
    svc_pascal = "".join(p.capitalize() for p in svc.split("-"))

    types_lines.append(f"// === auto-generated from {spec_path.name} ===")
    for def_name, defn in (spec.get("definitions") or {}).items():
        # 过滤掉辅助类型（rpcStatus / protobufAny）— 业务代码用不上
        if def_name in {"rpcStatus", "protobufAny"}:
            continue
        emit_interface(def_name, defn, types_lines)

    client_lines.append(f"// === auto-generated from {spec_path.name} ===")
    client_lines.append(f"import type * as T from './api.generated';")
    client_lines.append("")
    client_lines.append(f"export const {svc}Client = {{")

    for path, methods in (spec.get("paths") or {}).items():
        for method, op in methods.items():
            if method.lower() not in {"get", "post", "put", "delete", "patch"}:
                continue
            op_id = op.get("operationId") or f"{method}_{path}"
            args = build_op_args(op)
            reply = extract_reply_type(op)
            client_lines.append(
                f"  {op_id}({args}): Promise<T.{reply}> {{"
            )
            client_lines.append(
                f"    return __fetcher<T.{reply}>({{ method: '{method.upper()}', path: '{path}' }});"
            )
            client_lines.append("  },")
            client_lines.append("")

    client_lines.append("};")
    client_lines.append("")
    return types_lines, client_lines


def build_op_args(op: dict[str, Any]) -> str:
    """组 operation 的入参签名：path / query / body 三组。"""
    parts: list[str] = []
    path_params = []
    query_params = []
    body_param = None

    for p in op.get("parameters") or []:
        loc = p.get("in")
        if loc == "path":
            path_params.append((p["name"], map_field_type(p)))
        elif loc == "query":
            query_params.append((p["name"], map_field_type(p)))
        elif loc == "body":
            body_param = (p["name"], (p.get("schema") or {}).get("$ref", "unknown").rsplit("/", 1)[-1])

    if path_params:
        parts.append("path: { " + ", ".join(f"{n}: {t}" for n, t in path_params) + " }")
    if query_params:
        parts.append("query?: { " + ", ".join(f"{n}?: {t}" for n, t in query_params) + " }")
    if body_param:
        # body 类型如果是 Record<string, never>（空 body schema）就用 unknown
        ref = body_param[1]
        body_type = f"T.{ref}" if ref != "unknown" else "Record<string, never>"
        parts.append(f"body: {body_type}")
    if not parts:
        return ""
    # 末尾不加多余逗号 — caller 直接接到 `(args): Promise<...>` 后面
    return ", ".join(parts)


def extract_reply_type(op: dict[str, Any]) -> str:
    """从 200 响应里拿 schema $ref。"""
    ok = (op.get("responses") or {}).get("200") or {}
    schema = ok.get("schema") or {}
    if "$ref" in schema:
        return schema["$ref"].rsplit("/", 1)[-1]
    return "unknown"


# ---- 入口 ----


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="CI: 比对已生成文件，不写")
    parser.add_argument("--out", default=str(FRONTEND_SHARED), help="输出目录")
    args = parser.parse_args()

    out_dir = Path(args.out)
    types_out = out_dir / "api.generated.ts"
    client_out = out_dir / "client.generated.ts"

    all_types: list[str] = []
    all_clients: list[str] = []
    for svc in SERVICES:
        f = OPENAPI_DIR / f"{svc}-service.json"
        if not f.exists():
            print(f"skip: {f} missing", file=sys.stderr)
            continue
        t, c = gen_types_and_client(f)
        all_types.extend(t)
        all_clients.extend(c)

    header = [
        "/* eslint-disable */",
        "// AUTO-GENERATED. DO NOT EDIT.",
        "// Regenerate via:",
        "//   ./backend/scripts/openapi-ts-codegen.py",
        "// 或者:  make gen-frontend-types",
        "",
    ]

    types_body = "\n".join(all_types)
    client_body = (
        "\n".join(
            [
                "// Minimal fetch wrapper - 业务层用 axios / Taro.request 都可以自己包；",
                "// 这一版只产类型 + 调用模板，运行时由前端项目自己选实现。",
                "",
                "type FetcherOpts = { method: string; path: string; query?: Record<string, unknown>; body?: unknown };",
                "declare const __fetcher: <T>(opts: FetcherOpts) => Promise<T>;",
                "",
            ]
        )
        + "\n".join(all_clients)
    )

    types_str = "\n".join(header) + "\n" + types_body
    client_str = "\n".join(header) + "\n" + client_body

    if args.check:
        if not types_out.exists() or not client_out.exists():
            print(f"::error::{types_out} 或 {client_out} 缺失", file=sys.stderr)
            return 1
        if types_out.read_text() != types_str:
            print(f"::error::{types_out} 与 OpenAPI 不同步，请跑 make gen-frontend-types", file=sys.stderr)
            return 1
        if client_out.read_text() != client_str:
            print(f"::error::{client_out} 与 OpenAPI 不同步，请跑 make gen-frontend-types", file=sys.stderr)
            return 1
        print("ok - frontend/shared/* generated files are up to date")
        return 0

    out_dir.mkdir(parents=True, exist_ok=True)
    types_out.write_text(types_str)
    client_out.write_text(client_str)
    print(f"==> wrote {types_out} ({len(types_str)} bytes)")
    print(f"==> wrote {client_out} ({len(client_str)} bytes)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
