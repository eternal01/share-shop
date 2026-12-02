package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"share-shop/pkg/auth"
	"share-shop/pkg/bootstrap"
	"share-shop/services/gateway-service/internal/biz/entity"
)

type stubGatewayUseCase struct{}

func (stubGatewayUseCase) ForwardRequest(context.Context, string, string, []byte, string) (int, []byte, error) {
	return http.StatusOK, nil, nil
}
func (stubGatewayUseCase) GetRoute(context.Context, string, string) (*entity.Route, error) {
	return nil, nil
}

func newTestGateway(t *testing.T, downstream http.Handler) (*GatewayServiceHTTPHandler, *auth.Manager) {
	t.Helper()
	server := httptest.NewServer(downstream)
	t.Cleanup(server.Close)
	var cfg bootstrap.ServiceConfig
	cfg.Clients.ProductHTTP = server.URL
	cfg.Clients.OrderHTTP = server.URL
	cfg.Clients.UserHTTP = server.URL
	manager := auth.NewManager([]byte("test-jwt-secret-at-least-32-bytes"), "auth-service", time.Hour)
	return NewHTTPHandler(stubGatewayUseCase{}, cfg, manager), manager
}

func TestGatewayAllowsPublicProductGET(t *testing.T) {
	h, _ := newTestGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/products/10" {
			t.Fatalf("path=%q", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/products/10", nil)
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	if resp.Code != http.StatusNoContent {
		t.Fatalf("status=%d body=%s", resp.Code, resp.Body.String())
	}
}

func TestGatewayRejectsProtectedRouteWithoutToken(t *testing.T) {
	h, _ := newTestGateway(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("downstream must not be called")
	}))
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/api/v1/orders?user_id=1", nil))
	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", resp.Code)
	}
}

func TestGatewayRequiresAdminForProductMutation(t *testing.T) {
	h, manager := newTestGateway(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("downstream must not be called")
	}))
	token, _, err := manager.Sign(7, "user")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/products", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("status=%d", resp.Code)
	}
}

func TestGatewayRejectsAnotherUsersResource(t *testing.T) {
	h, manager := newTestGateway(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("downstream must not be called")
	}))
	token, _, err := manager.Sign(42, "user")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/99", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("status=%d", resp.Code)
	}
}

func TestGatewayOverwritesIdentityHeaders(t *testing.T) {
	h, manager := newTestGateway(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-User-Id") != "42" || r.Header.Get("X-User-Role") != "admin" {
			t.Fatalf("identity headers user=%q role=%q", r.Header.Get("X-User-Id"), r.Header.Get("X-User-Role"))
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	token, _, err := manager.Sign(42, "admin")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/products", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-User-Id", "999")
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	if resp.Code != http.StatusNoContent {
		t.Fatalf("status=%d body=%s", resp.Code, resp.Body.String())
	}
}
