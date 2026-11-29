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

	"github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
)

type stubResellerUsecase struct{}

func (s *stubResellerUsecase) List(_ context.Context, _ domain.ResellerFilter, _ domain.PageQuery) ([]*usecase.ResellerResponse, int64, error) {
	return []*usecase.ResellerResponse{{ID: "11111111-1111-4111-8111-111111111111", Name: "Biro A", CreditLimitCurrency: "IDR"}}, 1, nil
}
func (s *stubResellerUsecase) GetLookup(_ context.Context, _ domain.ResellerFilter, _ domain.PageQuery) ([]*domain.ResellerLookup, int64, error) {
	return []*domain.ResellerLookup{{ID: "11111111-1111-4111-8111-111111111111", Name: "Biro A"}}, 1, nil
}
func (s *stubResellerUsecase) GetCustomerLevelLookup(_ context.Context, _ *string, _ domain.PageQuery) ([]*domain.CustomerLevelLookup, int64, error) {
	return []*domain.CustomerLevelLookup{{ID: domain.DefaultResellerLevelID, Name: "Reseller"}}, 1, nil
}
func (s *stubResellerUsecase) GetByID(_ context.Context, id string) (*usecase.ResellerResponse, error) {
	return &usecase.ResellerResponse{ID: id, Name: "Biro A", CreditLimitCurrency: "IDR"}, nil
}
func (s *stubResellerUsecase) Create(_ context.Context, input usecase.CreateResellerInput) (*usecase.ResellerResponse, error) {
	return &usecase.ResellerResponse{ID: "22222222-2222-4222-8222-222222222222", Name: input.Name, CreditLimitCurrency: "IDR"}, nil
}
func (s *stubResellerUsecase) Update(_ context.Context, id string, _ usecase.UpdateResellerInput) (*usecase.ResellerResponse, error) {
	return &usecase.ResellerResponse{ID: id, Name: "Biro Updated", CreditLimitCurrency: "IDR"}, nil
}
func (s *stubResellerUsecase) Delete(_ context.Context, _ string) error { return nil }

type stubResellerChecker struct {
	allow map[string]bool
}

func (c *stubResellerChecker) HasPermission(_ context.Context, _, perm string) (bool, error) {
	return c.allow[perm], nil
}

func setupResellerTestApp(t *testing.T, allow map[string]bool) (*fiber.App, string) {
	t.Helper()
	priv, pub, err := jwt.GenerateRSAKeyPair(2048)
	if err != nil {
		t.Fatalf("jwt.GenerateRSAKeyPair() error = %v", err)
	}
	jwtManager := jwt.NewRSAManager(priv, pub, "made-printing-test", "made-printing-test")
	token, err := jwtManager.GenerateToken(jwt.TokenPayload{
		UserID:   "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		Name:     "Cashier",
		Duration: time.Hour,
	})
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	app := fiber.New()
	v1 := app.Group("/api/v1")
	delivery.RegisterResellerRoutes(v1, &stubResellerUsecase{}, jwtManager, &stubResellerChecker{allow: allow}, slog.New(slog.DiscardHandler))
	return app, token
}

func TestResellerHandler_LookupsAndRBAC(t *testing.T) {
	app, token := setupResellerTestApp(t, map[string]bool{"resellers:read": true})

	for _, path := range []string{"/api/v1/resellers/lookup", "/api/v1/customer-levels/lookup"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test(%s) error = %v", path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", path, resp.StatusCode)
		}
	}

	// Create without resellers:create -> 403
	body, _ := json.Marshal(map[string]string{"name": "Biro Baru"})
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/v1/resellers", bytes.NewReader(body))
	reqCreate.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	reqCreate.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	respCreate, err := app.Test(reqCreate)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer respCreate.Body.Close()
	if respCreate.StatusCode != http.StatusForbidden {
		t.Fatalf("create without resellers:create status = %d, want 403", respCreate.StatusCode)
	}
}
