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

	"github.com/bagusyanuar/made-printing-backend/internal/modules/product/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/product/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
)

type stubProductUsecase struct{}

func (s *stubProductUsecase) List(_ context.Context, _ domain.ProductFilter, _ domain.PageQuery) ([]*usecase.ProductResponse, int64, error) {
	return []*usecase.ProductResponse{{ID: "11111111-1111-4111-8111-111111111111", Name: "Stiker"}}, 1, nil
}
func (s *stubProductUsecase) GetLookup(_ context.Context, _ domain.ProductFilter, _ domain.PageQuery) ([]*domain.ProductLookup, int64, error) {
	return []*domain.ProductLookup{{ID: "11111111-1111-4111-8111-111111111111", Name: "Stiker"}}, 1, nil
}
func (s *stubProductUsecase) GetByID(_ context.Context, id string) (*usecase.ProductResponse, error) {
	return &usecase.ProductResponse{ID: id, Name: "Stiker"}, nil
}
func (s *stubProductUsecase) Create(_ context.Context, input usecase.CreateProductInput) (*usecase.ProductResponse, error) {
	return &usecase.ProductResponse{ID: "11111111-1111-4111-8111-111111111111", Name: input.Name, SKU: input.SKU}, nil
}
func (s *stubProductUsecase) Update(_ context.Context, id string, _ usecase.UpdateProductInput) (*usecase.ProductResponse, error) {
	return &usecase.ProductResponse{ID: id, Name: "Updated"}, nil
}
func (s *stubProductUsecase) Delete(_ context.Context, _ string) error { return nil }
func (s *stubProductUsecase) SetSequence(_ context.Context, id string, seq int) (*usecase.ProductResponse, error) {
	return &usecase.ProductResponse{ID: id, Sequence: seq}, nil
}
func (s *stubProductUsecase) Reorder(_ context.Context, _ []domain.ReorderItem) error { return nil }
func (s *stubProductUsecase) CreateVariant(_ context.Context, _ string, input usecase.VariantInput) (*usecase.ProductVariantResponse, error) {
	return &usecase.ProductVariantResponse{ID: "22222222-2222-4222-8222-222222222222", VariantName: input.VariantName}, nil
}
func (s *stubProductUsecase) UpdateVariant(_ context.Context, _, variantID string, input usecase.VariantInput) (*usecase.ProductVariantResponse, error) {
	return &usecase.ProductVariantResponse{ID: variantID, VariantName: input.VariantName}, nil
}
func (s *stubProductUsecase) DeleteVariant(_ context.Context, _, _ string) error { return nil }
func (s *stubProductUsecase) CheckPrice(_ context.Context, input usecase.CheckPriceInput) (*usecase.CheckPriceResponse, error) {
	return &usecase.CheckPriceResponse{
		ProductVariantID: input.VariantID,
		CustomerLevelID:  input.CustomerLevelID,
		Qty:              input.Qty,
		TierPrice:        5000,
		UnitPrice:        5000,
		Currency:         "IDR",
	}, nil
}

func setupProductTestApp(t *testing.T) (*fiber.App, string) {
	t.Helper()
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
	RegisterProductRoutes(app.Group("/api/v1"), &stubProductUsecase{}, jwtMgr, nil, nil)
	return app, token
}

func TestProductHandler_Routes(t *testing.T) {
	app, token := setupProductTestApp(t)

	// 1. Lookup
	req := httptest.NewRequest(http.MethodGet, "/api/v1/products/lookup", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("lookup failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on lookup, got %d", resp.StatusCode)
	}

	// 2. CheckPrice
	req = httptest.NewRequest(http.MethodGet, "/api/v1/products/check-price?variant_id=11111111-1111-4111-8111-111111111111&customer_level_id=22222222-2222-4222-8222-222222222222&qty=5", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("check-price failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on check-price, got %d", resp.StatusCode)
	}

	// 3. Create
	body, _ := json.Marshal(CreateProductRequest{
		CategoryID: "11111111-1111-4111-8111-111111111111",
		Name:       "Stiker A3+",
		SKU:        "STK-A3",
		UOM:        "pcs",
		Variants: []ProductVariantRequest{
			{
				VariantName: "Default",
				PriceTiers: []PriceTierRequest{
					{CustomerLevelID: "22222222-2222-4222-8222-222222222222", MinQty: 1, PricePerUnit: 5000},
				},
			},
		},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 on create, got %d", resp.StatusCode)
	}
}
