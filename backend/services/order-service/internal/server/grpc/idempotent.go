// 阶段 7-2：order-service gRPC handler 的幂等键包装。
//
// 用法（handler 入口）：
//   reply, err := s.idempotent(ctx, "POST /api/v1/orders", req, func() (any, int, error) {
//       ... 原 handler 业务 ...
//       return reply, 200, nil
//   })
//
// 流程：
//   1) 从 gRPC metadata 读 Idempotency-Key；空 → 直接跑原 handler，不缓存。
//   2) 非空 → 先查 Store，命中 → 反射反序列化（这里我们用 json 包装，protobuf 不直接支持任意回放）。
//   3) 不命中 → 抢 in-flight；抢到执行 handler，缓存序列化结果。
//
// 注意：缓存的回放是 JSON 字节，因为我们不知道 reply 的具体类型（CreateOrder
// 返回 *v1.OrderReply，PaymentCallback 返回 *v1.PaymentCallbackReply）。
// 所以缓存是 "encoded bytes"，回放时按 message name 反序列化。
//
// 实际上为了简单：缓存只对 OrderReply 类做（结构稳定、JSON 兼容）。

package grpc

import (
	"context"
	"fmt"

	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

const idempotencyMetadataKey = "idempotency-key"

// idemExec 是 handler 真正要跑的逻辑。返回 (proto.Message, err)。
// proto.Message 走 protojson 序列化进缓存。
type idemExec func(ctx context.Context) (proto.Message, error)

// wrapperIdempotent 阶段 7-2：把 handler 包成幂等。
//
//   - s.idem == nil → 退化直跑（dev 模式 / 没装 Redis）。
//   - ctx 无 Idempotency-Key → 直跑，不缓存（业务非必填）。
//   - 否则按 (key, route, req) 缓存 reply 的 protojson 序列化结果。
//
// 缓存的 reply 必须与 reply 参数同类型（protojson 反序列化要求）。
func (s *OrderServiceServer) wrapperIdempotent(
	ctx context.Context,
	route string,
	req proto.Message,
	reply proto.Message,
	exec idemExec,
) error {
	if s.idem == nil {
		r, err := exec(ctx)
		if err != nil {
			return err
		}
		proto.Merge(reply, r)
		return nil
	}
	key := idempotencyKeyFromCtx(ctx)
	if key == "" {
		r, err := exec(ctx)
		if err != nil {
			return err
		}
		proto.Merge(reply, r)
		return nil
	}

	body, _ := protojson.Marshal(req)
	replyBytes, _, err := s.idem.Do(ctx, key, route, body, func(ctx context.Context) ([]byte, int, error) {
		r, err := exec(ctx)
		if err != nil {
			return nil, 0, err
		}
		buf, marshalErr := protojson.Marshal(r)
		if marshalErr != nil {
			return nil, 0, fmt.Errorf("idempotent: marshal reply: %w", marshalErr)
		}
		return buf, 200, nil
	})
	if err != nil {
		return err
	}
	return protojson.Unmarshal(replyBytes, reply)
}

// idempotencyKeyFromCtx 从 gRPC metadata 抽 Idempotency-Key。
func idempotencyKeyFromCtx(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	vals := md.Get(idempotencyMetadataKey)
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}
