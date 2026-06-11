// gRPC interceptor for svcauth.
//
// 阶段 7-1 接入路径：
//   - server 端：bootstrap.NewGRPCServer 自动装上 ServerInterceptor(verifier)。
//     不带合法 token 的请求直接 PermissionDenied，不再走 handler。
//   - client 端：order-service 调 product-service 时，在 dial 时加 ClientInterceptor(issuer)。
//     出站 metadata 自动带 token。
//
// 设计取舍：
//   - 走 Kratos middleware.Middleware 抽象，不直接依赖 grpc.UnaryServerInterceptor，
//     与阶段 4-1 的 metrics / recovery 风格统一。
//   - HTTP server 暂不装（外部流量靠 gateway JWT）；后面阶段要 BFF 时再补。
//   - 不在拦截器里记日志（observability.Metrics 已经统计 code），减少噪音。

package svcauth

import (
	"context"

	"github.com/go-kratos/kratos/v2/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// ServerMiddleware 返回 Kratos 中间件：校验入站 metadata 里的 svcauth token。
//
// 校验失败：
//   - ErrTokenExpired     → codes.DeadlineExceeded（客户端可重试）
//   - 其它 (bad sig / 缺 / 拼错 / 不在白名单) → codes.PermissionDenied
//
// 校验成功：把 principal 塞到 ctx，handler 可用 PrincipalFromContext 取出。
func ServerMiddleware(v *Verifier) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			md, ok := metadata.FromIncomingContext(ctx)
			if !ok {
				return nil, status.Error(codes.PermissionDenied, ErrTokenMissing.Error())
			}
			vals := md.Get(MetadataKey)
			if len(vals) == 0 {
				return nil, status.Error(codes.PermissionDenied, ErrTokenMissing.Error())
			}
			principal, err := v.Verify(vals[0])
			if err != nil {
				if IsExpiredError(err) {
					return nil, status.Error(codes.DeadlineExceeded, err.Error())
				}
				return nil, status.Error(codes.PermissionDenied, err.Error())
			}
			ctx = WithPrincipal(ctx, principal)
			return handler(ctx, req)
		}
	}
}

// UnaryClientInterceptor 返回 gRPC 客户端拦截器：每次 RPC 自动带 svcauth token。
//
// 用法（kratos client 构造）：
//
//	conn, _ := grpc.Dial(addr,
//	    grpc.WithUnaryInterceptor(svcauth.UnaryClientInterceptor(issuer)))
func UnaryClientInterceptor(iss *Issuer) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		tok, err := iss.Issue()
		if err != nil {
			return status.Error(codes.Internal, "svcauth: issue token: "+err.Error())
		}
		// 把 token 写到出站 metadata；如果调用方已经塞了 metadata，要 append 而不是覆盖。
		md, _ := metadata.FromOutgoingContext(ctx)
		md = metadata.Join(md, metadata.Pairs(MetadataKey, tok))
		ctx = metadata.NewOutgoingContext(ctx, md)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
