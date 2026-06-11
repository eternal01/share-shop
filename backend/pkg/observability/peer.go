package observability

import (
	"context"
	"strings"

	"google.golang.org/grpc/status"

	"github.com/go-kratos/kratos/v2/transport"
)

// peerInfo 解析 ctx 拿到 protocol / method。
func peerInfo(ctx context.Context) (string, string) {
	if t, ok := transport.FromServerContext(ctx); ok {
		method := t.Operation()
		return strings.ToLower(t.Kind().String()), method
	}
	return "unknown", "unknown"
}

// errCode 把 error 映射到 status code 字符串。
func errCode(err error) string {
	if err == nil {
		return "ok"
	}
	if s, ok := status.FromError(err); ok {
		return s.Code().String()
	}
	return "internal"
}
