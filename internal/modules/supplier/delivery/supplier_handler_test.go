package delivery_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/supplier/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/supplier/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/supplier/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
)

type stubSupplierUsecase struct{}

func (s *stubSupplierUsecase) List(_ context.Context, _ domain.SupplierFilter, _ domain.PageQuery) ([]*usecase.SupplierResponse, int64, error) {
	return []*usecase.SupplierResponse{{ID: "11111111-1111-4111-8111-111111111111", Name: "Supplier A", Sequence: 1}}, 1, nil
}
func (s *stubSupplierUsecase) GetLookup(_ context.Context, _ domain.SupplierFilter, _ domain.PageQuery) ([]*domain.SupplierLookup, int64, error) {
	return []*domain.SupplierLookup{{ID: "11111111-1111-4111-8111-111111111111", Name: "Supplier A", Sequence: 1}}, 1, nil
}
func (s *stubSupplierUsecase) GetByID(_ context.Context, id string) (*usecase.SupplierResponse, error) {
	return &usecase.SupplierResponse{ID: id, Name: "Supplier A", Sequence: 1}, nil
}
func (s *stubSupplierUsecase) Create(_ context.Context, input usecase.CreateSupplierInput) (*usecase.SupplierResponse, error) {
	return &usecase.SupplierResponse{ID: "22222222-2222-4222-8222-222222222222", Name: input.Name, Sequence: 1}, nil
}
func (s *stubSupplierUsecase) Update(_ context.Context, id string, _ usecase.UpdateSupplierInput) (*usecase.SupplierResponse, error) {
	return &usecase.SupplierResponse{ID: id, Name: "Supplier Updated", Sequence: 1}, nil
}
func (s *stubSupplierUsecase) SetSequence(_ context.Context, id string, sequence int) (*usecase.SupplierResponse, error) {
	return &usecase.SupplierResponse{ID: id, Name: "Supplier A", Sequence: sequence}, nil
}
func (s *stubSupplierUsecase) Reorder(_ context.Context, _ []domain.ReorderItem) error { return nil }
func (s *stubSupplierUsecase) Delete(_ context.Context, _ string) error               { return nil }

type stubSupplierChecker struct {
	allow map[string]bool
}

func (c *stubSupplierChecker) HasPermission(_ context.Context, _, perm string) (bool, error) {
	return c.allow[perm], nil
}

func setupSupplierTestApp(t *testing.T, allow map[string]bool) (*fiber.App, string) {
	t.Helper()
	priv, pub, err := jwt.GenerateRSAKeyPair(2048)
	if err != nil {
		t.Fatalf("jwt.GenerateRSAKeyPair() error = %v", err)
	}
	jwtManager := jwt.NewRSAManager(priv, pub, "made-printing-test", "made-printing-test")
	token, err := jwtManager.GenerateToken(jwt.TokenPayload{
		UserID:   "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		Name:     "Admin",
		Duration: time.Hour,
	})
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	app := fiber.New()
	v1 := app.Group("/api/v1")
	delivery.RegisterSupplierRoutes(v1, &stubSupplierUsecase{}, jwtManager, &stubSupplierChecker{allow: allow}, slog.New(slog.DiscardHandler))
	return app, token
}

func TestSupplierHandler_LookupAndRBAC(t *testing.T) {
	app, token := setupSupplierTestApp(t, map[string]bool{"suppliers:read": true})

	reqLookup := httptest.NewRequest(http.MethodGet, "/api/v1/suppliers/lookup?search=sup", nil)
	reqLookup.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	respLookup, err := app.Test(reqLookup)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer respLookup.Body.Close()
	if respLookup.StatusCode != http.StatusOK {
		t.Fatalf("lookup status = %d, want 200", respLookup.StatusCode)
	}

	body, _ := json.Marshal(map[string]any{"sequence": 1})
	reqSeq := httptest.NewRequest(http.MethodPatch, "/api/v1/suppliers/11111111-1111-4111-8111-111111111111/sequence", bytes.NewReader(body))
	reqSeq.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	reqSeq.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	respSeq, err := app.Test(reqSeq)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer respSeq.Body.Close()
	if respSeq.StatusCode != http.StatusForbidden {
		t.Fatalf("set sequence without suppliers:update status = %d, want 403", respSeq.StatusCode)
	}
}
