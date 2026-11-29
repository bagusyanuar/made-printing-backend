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

	"github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
)

type stubAttributeUsecase struct{}

func (s *stubAttributeUsecase) List(_ context.Context, _ domain.AttributeFilter, _ domain.PageQuery) ([]*usecase.AttributeResponse, int64, error) {
	return []*usecase.AttributeResponse{{ID: "11111111-1111-4111-8111-111111111111", Name: "Gramasi", Code: "gramasi", ValueType: "options"}}, 1, nil
}
func (s *stubAttributeUsecase) GetLookup(_ context.Context, _ domain.AttributeFilter, _ domain.PageQuery) ([]*domain.AttributeLookup, int64, error) {
	return []*domain.AttributeLookup{{ID: "11111111-1111-4111-8111-111111111111", Name: "Gramasi", Code: "gramasi", ValueType: "options"}}, 1, nil
}
func (s *stubAttributeUsecase) GetByID(_ context.Context, id string) (*usecase.AttributeResponse, error) {
	return &usecase.AttributeResponse{ID: id, Name: "Gramasi", Code: "gramasi", ValueType: "options"}, nil
}
func (s *stubAttributeUsecase) Create(_ context.Context, input usecase.CreateAttributeInput) (*usecase.AttributeResponse, error) {
	return &usecase.AttributeResponse{ID: "22222222-2222-4222-8222-222222222222", Name: input.Name, Code: input.Code, ValueType: input.ValueType}, nil
}
func (s *stubAttributeUsecase) Update(_ context.Context, id string, _ usecase.UpdateAttributeInput) (*usecase.AttributeResponse, error) {
	return &usecase.AttributeResponse{ID: id, Name: "Gramasi Updated", Code: "gramasi", ValueType: "options"}, nil
}
func (s *stubAttributeUsecase) Delete(_ context.Context, _ string) error { return nil }

type stubAttrChecker struct {
	allow map[string]bool
}

func (c *stubAttrChecker) HasPermission(_ context.Context, _, perm string) (bool, error) {
	return c.allow[perm], nil
}

func setupAttributeTestApp(t *testing.T, allow map[string]bool) (*fiber.App, string) {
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
	delivery.RegisterAttributeRoutes(v1, &stubAttributeUsecase{}, jwtManager, &stubAttrChecker{allow: allow}, slog.New(slog.DiscardHandler))
	return app, token
}

func TestAttributeHandler_LookupAndRBAC(t *testing.T) {
	app, token := setupAttributeTestApp(t, map[string]bool{"attributes:read": true})

	reqLookup := httptest.NewRequest(http.MethodGet, "/api/v1/attributes/lookup", nil)
	reqLookup.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	respLookup, err := app.Test(reqLookup)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer respLookup.Body.Close()
	if respLookup.StatusCode != http.StatusOK {
		t.Fatalf("lookup status = %d, want 200", respLookup.StatusCode)
	}

	body, _ := json.Marshal(map[string]any{"name": "Laminasi", "code": "laminasi", "value_type": "text"})
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/v1/attributes", bytes.NewReader(body))
	reqCreate.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	reqCreate.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	respCreate, err := app.Test(reqCreate)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer respCreate.Body.Close()
	if respCreate.StatusCode != http.StatusForbidden {
		t.Fatalf("create without attributes:create status = %d, want 403", respCreate.StatusCode)
	}
}
