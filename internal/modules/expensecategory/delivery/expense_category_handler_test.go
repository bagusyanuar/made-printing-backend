package delivery

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/expensecategory/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/expensecategory/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
)

type stubExpenseCategoryUsecase struct{}

func (s *stubExpenseCategoryUsecase) List(_ context.Context, _ domain.ExpenseCategoryFilter, _ domain.PageQuery) ([]*usecase.ExpenseCategoryResponse, int64, error) {
	return []*usecase.ExpenseCategoryResponse{{ID: "11111111-1111-4111-8111-111111111111", Name: "Tinta", Group: "PRODUCTION"}}, 1, nil
}
func (s *stubExpenseCategoryUsecase) GetLookup(_ context.Context, _ domain.ExpenseCategoryFilter, _ domain.PageQuery) ([]*domain.ExpenseCategoryLookup, int64, error) {
	return []*domain.ExpenseCategoryLookup{{ID: "11111111-1111-4111-8111-111111111111", Name: "Tinta", Group: "PRODUCTION"}}, 1, nil
}
func (s *stubExpenseCategoryUsecase) GetByID(_ context.Context, id string) (*usecase.ExpenseCategoryResponse, error) {
	return &usecase.ExpenseCategoryResponse{ID: id, Name: "Tinta", Group: "PRODUCTION"}, nil
}
func (s *stubExpenseCategoryUsecase) Create(_ context.Context, input usecase.CreateExpenseCategoryInput) (*usecase.ExpenseCategoryResponse, error) {
	return &usecase.ExpenseCategoryResponse{ID: "11111111-1111-4111-8111-111111111111", Name: input.Name, Group: input.Group}, nil
}
func (s *stubExpenseCategoryUsecase) Update(_ context.Context, id string, _ usecase.UpdateExpenseCategoryInput) (*usecase.ExpenseCategoryResponse, error) {
	return &usecase.ExpenseCategoryResponse{ID: id, Name: "Tinta Updated", Group: "PRODUCTION"}, nil
}
func (s *stubExpenseCategoryUsecase) Delete(_ context.Context, _ string) error { return nil }
func (s *stubExpenseCategoryUsecase) SetSequence(_ context.Context, id string, seq int) (*usecase.ExpenseCategoryResponse, error) {
	return &usecase.ExpenseCategoryResponse{ID: id, Sequence: seq}, nil
}
func (s *stubExpenseCategoryUsecase) Reorder(_ context.Context, _ []domain.ReorderItem) error {
	return nil
}

func TestExpenseCategoryHandler_Routes(t *testing.T) {
	priv, pub, err := jwt.GenerateRSAKeyPair(2048)
	if err != nil {
		t.Fatalf("failed to generate RSA keys: %v", err)
	}
	jwtMgr := jwt.NewRSAManager(priv, pub, "test", "test")
	token, err := jwtMgr.GenerateToken(jwt.TokenPayload{
		UserID:   "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		Name:     "Admin",
		Duration: time.Hour,
	})
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}

	app := fiber.New()
	RegisterExpenseCategoryRoutes(app.Group("/api/v1"), &stubExpenseCategoryUsecase{}, jwtMgr, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/expense-categories/lookup", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on lookup, err=%v status=%v", err, resp.StatusCode)
	}

	body, _ := json.Marshal(CreateExpenseCategoryRequest{
		Name:  "Tinta Outdoor",
		Group: "PRODUCTION",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/expense-categories", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 on create, err=%v status=%v", err, resp.StatusCode)
	}
}
