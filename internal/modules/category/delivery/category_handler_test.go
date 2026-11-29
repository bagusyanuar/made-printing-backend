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

	"github.com/bagusyanuar/made-printing-backend/internal/modules/category/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/category/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/category/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
)

type stubCategoryUsecase struct{}

func (s *stubCategoryUsecase) List(_ context.Context, _ domain.CategoryFilter, _ domain.PageQuery) ([]*usecase.CategoryResponse, int64, error) {
	return []*usecase.CategoryResponse{{ID: "11111111-1111-4111-8111-111111111111", Name: "Banner", Sequence: 1, IsProduction: true}}, 1, nil
}
func (s *stubCategoryUsecase) GetLookup(_ context.Context, _ domain.CategoryFilter, _ domain.PageQuery) ([]*domain.CategoryLookup, int64, error) {
	return []*domain.CategoryLookup{{ID: "11111111-1111-4111-8111-111111111111", Name: "Banner", Sequence: 1, IsProduction: true}}, 1, nil
}
func (s *stubCategoryUsecase) GetByID(_ context.Context, id string) (*usecase.CategoryResponse, error) {
	return &usecase.CategoryResponse{ID: id, Name: "Banner", Sequence: 1, IsProduction: true}, nil
}
func (s *stubCategoryUsecase) Create(_ context.Context, input usecase.CreateCategoryInput) (*usecase.CategoryResponse, error) {
	return &usecase.CategoryResponse{ID: "22222222-2222-4222-8222-222222222222", Name: input.Name, Sequence: 1, IsProduction: true}, nil
}
func (s *stubCategoryUsecase) Update(_ context.Context, id string, _ usecase.UpdateCategoryInput) (*usecase.CategoryResponse, error) {
	return &usecase.CategoryResponse{ID: id, Name: "Updated", Sequence: 1, IsProduction: true}, nil
}
func (s *stubCategoryUsecase) SetSPKCategory(_ context.Context, id string, spkID *string) (*usecase.CategoryResponse, error) {
	return &usecase.CategoryResponse{ID: id, Name: "Banner", SPKCategoryID: spkID, Sequence: 1, IsProduction: true}, nil
}
func (s *stubCategoryUsecase) SetSequence(_ context.Context, id string, sequence int) (*usecase.CategoryResponse, error) {
	return &usecase.CategoryResponse{ID: id, Name: "Banner", Sequence: sequence, IsProduction: true}, nil
}
func (s *stubCategoryUsecase) Reorder(_ context.Context, _ []domain.ReorderItem) error { return nil }
func (s *stubCategoryUsecase) Delete(_ context.Context, _ string) error               { return nil }

type stubCatChecker struct {
	allow map[string]bool
}

func (c *stubCatChecker) HasPermission(_ context.Context, _, perm string) (bool, error) {
	return c.allow[perm], nil
}

func setupCategoryTestApp(t *testing.T, allow map[string]bool) (*fiber.App, string) {
	t.Helper()
	priv, pub, err := jwt.GenerateRSAKeyPair(2048)
	if err != nil {
		t.Fatalf("jwt.GenerateRSAKeyPair() error = %v", err)
	}
	jwtManager := jwt.NewRSAManager(priv, pub, "made-printing-test", "made-printing-test")
	token, err := jwtManager.GenerateToken(jwt.TokenPayload{
		UserID:   "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		Name:     "Staff",
		Duration: time.Hour,
	})
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	app := fiber.New()
	v1 := app.Group("/api/v1")
	delivery.RegisterCategoryRoutes(v1, &stubCategoryUsecase{}, jwtManager, &stubCatChecker{allow: allow}, slog.New(slog.DiscardHandler))
	return app, token
}

func TestCategoryHandler_LookupAndReorderAndRBAC(t *testing.T) {
	app, token := setupCategoryTestApp(t, map[string]bool{"categories:read": true})

	// Lookup works with Auth only (no categories:read needed)
	reqLookup := httptest.NewRequest(http.MethodGet, "/api/v1/categories/lookup?search=ban", nil)
	reqLookup.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	respLookup, err := app.Test(reqLookup)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer respLookup.Body.Close()
	if respLookup.StatusCode != http.StatusOK {
		t.Fatalf("lookup status = %d, want 200", respLookup.StatusCode)
	}

	// Reorder requires categories:update -> 403 here
	body, _ := json.Marshal(map[string]any{
		"items": []map[string]any{{"id": "11111111-1111-4111-8111-111111111111", "sequence": 1}},
	})
	reqReorder := httptest.NewRequest(http.MethodPut, "/api/v1/categories/reorder", bytes.NewReader(body))
	reqReorder.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	reqReorder.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	respReorder, err := app.Test(reqReorder)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer respReorder.Body.Close()
	if respReorder.StatusCode != http.StatusForbidden {
		t.Fatalf("reorder without categories:update status = %d, want 403", respReorder.StatusCode)
	}
}
