// Package http 实现 gateway-service HTTP 入口和下游反向代理。
package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"

	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"share-shop/pkg/auth"
	"share-shop/pkg/bootstrap"
	v1 "share-shop/services/gateway-service/api/proto/v1"
	"share-shop/services/gateway-service/internal/biz/usecase"
)

// GatewayServiceHTTPHandler 同时实现生成的调试接口和 /api/* 真实代理。
type GatewayServiceHTTPHandler struct {
	uc      usecase.GatewayUseCase
	jwtMgr  *auth.Manager
	proxies map[string]*httputil.ReverseProxy
}

func NewHTTPHandler(uc usecase.GatewayUseCase, cfg bootstrap.ServiceConfig, jwtMgr *auth.Manager) *GatewayServiceHTTPHandler {
	targets := map[string]string{
		"/api/v1/auth":      cfg.Clients.AuthHTTP,
		"/api/v1/users":     cfg.Clients.UserHTTP,
		"/api/v1/products":  cfg.Clients.ProductHTTP,
		"/api/v1/orders":    cfg.Clients.OrderHTTP,
		"/api/v1/shares":    cfg.Clients.ShareHTTP,
		"/api/v1/marketing": cfg.Clients.MarketingHTTP,
	}
	proxies := make(map[string]*httputil.ReverseProxy, len(targets))
	for prefix, target := range targets {
		if parsed, err := url.Parse(target); err == nil && parsed.Scheme != "" && parsed.Host != "" {
			proxy := httputil.NewSingleHostReverseProxy(parsed)
			proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
				writeJSONError(w, http.StatusBadGateway, "BadGateway", "downstream service unavailable")
			}
			proxies[prefix] = proxy
		}
	}
	return &GatewayServiceHTTPHandler{uc: uc, jwtMgr: jwtMgr, proxies: proxies}
}

func NewRegisterRoutes(handler *GatewayServiceHTTPHandler) func(*kratoshttp.Server) {
	return func(srv *kratoshttp.Server) {
		if srv == nil {
			return
		}
		v1.RegisterGatewayServiceHTTPServer(srv, handler)
		srv.HandlePrefix("/api/", handler)
	}
}

// ServeHTTP 校验 JWT/RBAC 后将原始 HTTP 请求透明转发给对应服务。
func (h *GatewayServiceHTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	proxy := h.matchProxy(r.URL.Path)
	if proxy == nil {
		writeJSONError(w, http.StatusNotFound, "NotFound", "gateway route not found")
		return
	}

	claims, err := h.authorize(r)
	if err != nil {
		writeJSONError(w, http.StatusUnauthorized, "Unauthorized", err.Error())
		return
	}
	if claims != nil && requiresAdmin(r) && claims.Role != "admin" {
		writeJSONError(w, http.StatusForbidden, "Forbidden", "admin role required")
		return
	}
	if claims != nil && !canAccessUserResource(r.URL.Path, claims) {
		writeJSONError(w, http.StatusForbidden, "Forbidden", "user resource does not belong to current user")
		return
	}

	// 不信任客户端伪造的身份头，统一由网关覆盖。
	r.Header.Del("X-User-Id")
	r.Header.Del("X-User-Role")
	if claims != nil {
		r.Header.Set("X-User-Id", strconv.FormatInt(claims.UserID, 10))
		r.Header.Set("X-User-Role", claims.Role)
	}
	proxy.ServeHTTP(w, r)
}

func (h *GatewayServiceHTTPHandler) matchProxy(path string) *httputil.ReverseProxy {
	for _, prefix := range []string{"/api/v1/marketing", "/api/v1/products", "/api/v1/orders", "/api/v1/shares", "/api/v1/users", "/api/v1/auth"} {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return h.proxies[prefix]
		}
	}
	return nil
}

func (h *GatewayServiceHTTPHandler) authorize(r *http.Request) (*auth.Claims, error) {
	raw := bearerToken(r.Header.Get("Authorization"))
	if isPublicRoute(r) && raw == "" {
		return nil, nil
	}
	if raw == "" {
		return nil, status.Error(codes.Unauthenticated, "missing bearer token")
	}
	if h.jwtMgr == nil {
		return nil, status.Error(codes.Unauthenticated, "gateway jwt verifier is not configured")
	}
	return h.jwtMgr.Verify(raw)
}

func isPublicRoute(r *http.Request) bool {
	path := r.URL.Path
	if r.Method == http.MethodPost && (path == "/api/v1/auth/login" || path == "/api/v1/auth/wx-login" || path == "/api/v1/auth/refresh") {
		return true
	}
	if r.Method == http.MethodPost && path == "/api/v1/orders/payment/callback" {
		return true
	}
	return r.Method == http.MethodGet && (path == "/api/v1/products" || strings.HasPrefix(path, "/api/v1/products/") || strings.HasPrefix(path, "/api/v1/marketing"))
}

func requiresAdmin(r *http.Request) bool {
	path := r.URL.Path
	if path == "/api/v1/gateway/route" {
		return true
	}
	if path == "/api/v1/users" {
		return true
	}
	if strings.HasPrefix(path, "/api/v1/users/") && r.Method != http.MethodGet {
		return true
	}
	if strings.HasPrefix(path, "/api/v1/products") && r.Method != http.MethodGet {
		return true
	}
	return strings.Contains(path, "/mark-paid")
}

func canAccessUserResource(path string, claims *auth.Claims) bool {
	if claims == nil || claims.Role == "admin" || !strings.HasPrefix(path, "/api/v1/users/") {
		return true
	}
	rest := strings.TrimPrefix(path, "/api/v1/users/")
	idPart := strings.SplitN(rest, "/", 2)[0]
	id, err := strconv.ParseInt(idPart, 10, 64)
	return err == nil && id == claims.UserID
}

func bearerToken(value string) string {
	parts := strings.Fields(value)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return parts[1]
	}
	return ""
}

func writeJSONError(w http.ResponseWriter, statusCode int, reason, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(map[string]any{"code": statusCode, "reason": reason, "message": message})
}

func (h *GatewayServiceHTTPHandler) Route(ctx context.Context, req *v1.RouteRequest) (*v1.RouteReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	token := bearerToken(req.GetHeaders()["authorization"])
	if token == "" || h.jwtMgr == nil {
		return nil, status.Error(codes.Unauthenticated, "admin bearer token is required")
	}
	claims, err := h.jwtMgr.Verify(token)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}
	if claims.Role != "admin" {
		return nil, status.Error(codes.PermissionDenied, "admin role required")
	}
	statusCode, body, err := h.uc.ForwardRequest(ctx, req.GetPath(), req.GetMethod(), req.GetBody(), token)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &v1.RouteReply{Status: int32(statusCode), Body: body, Headers: make(map[string]string)}
	for k, value := range req.GetHeaders() {
		reply.Headers[k] = value
	}
	return reply, nil
}
