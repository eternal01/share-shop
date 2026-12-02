package grpc

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc/status"

	"share-shop/pkg/audit"
	"share-shop/pkg/errs"
	v1 "share-shop/services/product-service/api/proto/v1"
	"share-shop/services/product-service/internal/biz/entity"
)

// fakeProductUseCase 满足 usecase.ProductUseCase 全部方法；只测 server 层 audit 行为。
type fakeProductUseCase struct {
	createErr             error
	updateErr             error
	reservationID         string
	releasedReservationID string
}

func (f *fakeProductUseCase) CreateProduct(_ context.Context, p *entity.Product) error {
	if p != nil && p.ID == 0 {
		p.ID = 123
	}
	return f.createErr
}
func (f *fakeProductUseCase) UpdateProduct(_ context.Context, _ *entity.Product) error {
	return f.updateErr
}
func (f *fakeProductUseCase) GetProduct(_ context.Context, _ int64) (*entity.Product, error) {
	return nil, nil
}
func (f *fakeProductUseCase) ListProducts(_ context.Context, _, _ int) ([]*entity.Product, error) {
	return nil, nil
}
func (f *fakeProductUseCase) ListProductsWithFilter(_ context.Context, _, _ string, _, _ int) ([]*entity.Product, int64, error) {
	return nil, 0, nil
}
func (f *fakeProductUseCase) ReserveStock(_ context.Context, _ int64, _ int) (int64, error) {
	return 0, nil
}
func (f *fakeProductUseCase) ReleaseStock(_ context.Context, _ int64, _ int) error { return nil }
func (f *fakeProductUseCase) ReserveStockWithID(_ context.Context, _ int64, _ int, reservationID string) (int64, bool, error) {
	f.reservationID = reservationID
	return 4, true, nil
}
func (f *fakeProductUseCase) ReleaseStockWithID(_ context.Context, _ int64, _ int, reservationID string) error {
	f.releasedReservationID = reservationID
	return nil
}

func newServerWithAudit(uc *fakeProductUseCase, ar *audit.Recorder) *ProductServiceServer {
	return NewProductServiceServerWithAudit(uc, ar)
}

func TestStockReservationRPCUsesReservationIdentity(t *testing.T) {
	uc := &fakeProductUseCase{}
	server := NewProductServiceServer(uc)
	reserve, err := server.ReserveStockWithID(context.Background(), &v1.ReserveStockWithIDRequest{
		Id: 5, Quantity: 2, ReservationId: "order-5-item-0",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reserve.GetNewReservation() || reserve.GetNewStock() != 4 || uc.reservationID != "order-5-item-0" {
		t.Fatalf("reserve reply=%+v reservation=%q", reserve, uc.reservationID)
	}
	if _, err := server.ReleaseStockWithID(context.Background(), &v1.ReleaseStockWithIDRequest{
		Id: 5, Quantity: 2, ReservationId: "order-5-item-0",
	}); err != nil {
		t.Fatal(err)
	}
	if uc.releasedReservationID != "order-5-item-0" {
		t.Fatalf("release reservation=%q", uc.releasedReservationID)
	}
}

func TestCreateProduct_EmitsAuditOnSuccess(t *testing.T) {
	w := audit.NewMemWriter()
	uc := &fakeProductUseCase{}
	s := newServerWithAudit(uc, audit.New(w))

	_, err := s.CreateProduct(audit.WithActor(context.Background(), "user:1"), &v1.CreateProductRequest{
		MerchantId: 7, Name: "phone", Price: 100, Stock: 5,
	})
	if err != nil {
		t.Fatalf("CreateProduct err=%v", err)
	}
	evs := w.Events()
	if len(evs) != 1 {
		t.Fatalf("events=%d", len(evs))
	}
	e := evs[0]
	if e.Action != "product.create" || e.Result != audit.ResultOK {
		t.Errorf("event=%+v", e)
	}
	if e.Actor != "user:1" {
		t.Errorf("actor=%q", e.Actor)
	}
	if e.Resource != "product:123" {
		t.Errorf("resource=%q", e.Resource)
	}
	if e.Meta["name"] != "phone" {
		t.Errorf("meta=%+v", e.Meta)
	}
}

func TestUpdateProduct_EmitsAuditOnError(t *testing.T) {
	w := audit.NewMemWriter()
	uc := &fakeProductUseCase{updateErr: errs.NotFound("nope")}
	s := newServerWithAudit(uc, audit.New(w))

	_, _ = s.UpdateProduct(audit.WithActor(context.Background(), "admin:9"), &v1.UpdateProductRequest{
		Id: 999, Name: "x",
	})
	evs := w.Events()
	if len(evs) != 1 {
		t.Fatalf("events=%d", len(evs))
	}
	if evs[0].Result != audit.ResultDeny {
		t.Errorf("result=%q (expected denied for NotFound)", evs[0].Result)
	}
	if evs[0].Action != "product.update" {
		t.Errorf("action=%q", evs[0].Action)
	}
}

func TestUpdateProduct_EmitsErrorResult(t *testing.T) {
	w := audit.NewMemWriter()
	// 非 errs.Error（普通 errors.New）→ result=error
	uc := &fakeProductUseCase{updateErr: errors.New("db down")}
	s := newServerWithAudit(uc, audit.New(w))

	_, _ = s.UpdateProduct(context.Background(), &v1.UpdateProductRequest{Id: 1})
	if w.Events()[0].Result != audit.ResultError {
		t.Errorf("result=%q", w.Events()[0].Result)
	}
}

func TestNilRecorder_StillWorks(t *testing.T) {
	// 老用法：NewProductServiceServer 不带 audit，handler 不应 panic。
	uc := &fakeProductUseCase{}
	s := NewProductServiceServer(uc)
	if _, err := s.CreateProduct(context.Background(), &v1.CreateProductRequest{MerchantId: 1, Name: "y"}); err != nil {
		t.Fatalf("err=%v", err)
	}
}

// 确认 emitAudit 在 status.FromError 失败时走 error 分支。
func TestEmitAudit_StatusError(t *testing.T) {
	w := audit.NewMemWriter()
	s := &ProductServiceServer{audit: audit.New(w)}
	s.emitAudit(context.Background(), status.Error(13 /*Internal*/, "x"), "x", "x:y", nil)
	if w.Events()[0].Result != audit.ResultDeny {
		t.Errorf("result=%q (grpc status → denied)", w.Events()[0].Result)
	}
}
