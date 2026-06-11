// 阶段 7-3 辅助：把 actor 写到 context，handler 层 emit 时取出来。
//
// 优先级（调用方通常按这个顺序设置）：
//   1) 业务层明确调 WithActor 注入（如 HTTP handler 从 JWT claims 取 user_id）
//   2) svcauth middleware 已经 set 了 principal
//   3) 都没有 → "anonymous"
//
// actor 命名规范：
//   - "user:<int64>"       普通用户
//   - "admin:<int64>"      管理员
//   - "svc:<service-name>" 内部服务调用
//   - "anonymous"          兜底

package audit

import (
	"context"

	"share-shop/pkg/svcauth"
)

type actorKey struct{}

// WithActor 把 actor 写到 ctx。
func WithActor(ctx context.Context, actor string) context.Context {
	if actor == "" {
		return ctx
	}
	return context.WithValue(ctx, actorKey{}, actor)
}

// ActorFromContext 安全读 actor；缺省返回 "anonymous"。
//
// 查找顺序：WithActor 显式注入 > svcauth principal > "anonymous"。
func ActorFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(actorKey{}).(string); ok && v != "" {
		return v
	}
	if p, ok := svcauth.PrincipalFromContext(ctx); ok && p != "" {
		return "svc:" + p
	}
	return "anonymous"
}
