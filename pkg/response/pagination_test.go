package response_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/made-printing-backend/pkg/response"
)

func TestNewMeta(t *testing.T) {
	meta := response.NewMeta(1, 20, 95)
	if meta.Pagination == nil {
		t.Fatal("expected non-nil pagination meta")
	}
	if meta.Pagination.Page != 1 || meta.Pagination.PerPage != 20 || meta.Pagination.TotalData != 95 || meta.Pagination.TotalPages != 5 {
		t.Errorf("unexpected meta calculation: %+v", meta.Pagination)
	}

	metaZero := response.NewMeta(1, 0, 0)
	if metaZero.Pagination.TotalPages != 0 {
		t.Errorf("expected 0 total pages for 0 limit, got %d", metaZero.Pagination.TotalPages)
	}

	meta.WithSummary(map[string]any{"total_revenue": 100000})
	if meta.Summary == nil {
		t.Error("expected non-nil summary")
	}
}

func TestPaginationParams_Offset(t *testing.T) {
	p := response.PaginationParams{Page: 3, PerPage: 15}
	if p.Offset() != 30 {
		t.Errorf("expected offset 30, got %d", p.Offset())
	}
}

func TestPaginationParams_PaginateScope(t *testing.T) {
	p := response.PaginationParams{Page: 2, PerPage: 10}
	if p.Paginate() == nil {
		t.Fatal("expected non-nil scope")
	}
	if p.Scope() == nil {
		t.Fatal("expected non-nil alias scope")
	}
	if response.Paginate(p) == nil {
		t.Fatal("expected non-nil standalone scope")
	}
	if response.PaginateScope(2, 10) == nil {
		t.Fatal("expected non-nil raw scope")
	}
}

func TestPaginationParams_SortScopes(t *testing.T) {
	p1 := response.PaginationParams{SortBy: ""}
	if got := p1.ResolveSort("created_at DESC"); got != "created_at DESC" {
		t.Fatalf("expected default sort, got %q", got)
	}
	if p1.Sort("created_at DESC") == nil {
		t.Fatal("expected non-nil scope for default sort")
	}

	// Rejects SQL injection attempt and falls back safely
	pInject := response.PaginationParams{SortBy: "name; DROP TABLE orders;--", SortOrder: "desc"}
	if got := pInject.ResolveSort("created_at DESC"); got != "created_at DESC" {
		t.Fatalf("expected fallback to default sort on invalid SortBy, got %q", got)
	}

	// Valid identifier sort
	pValid := response.PaginationParams{SortBy: "job_number", SortOrder: "DESC"}
	if got := pValid.ResolveSort("created_at DESC"); got != "job_number desc" {
		t.Fatalf("expected 'job_number desc', got %q", got)
	}

	// Whitelist sort
	allowed := map[string]string{"name": "orders.customer_name", "created_at": "orders.created_at"}
	pWhite := response.PaginationParams{SortBy: "name", SortOrder: "desc"}
	if got := pWhite.ResolveSortWithWhitelist(allowed, "orders.created_at DESC"); got != "orders.customer_name desc" {
		t.Fatalf("expected 'orders.customer_name desc', got %q", got)
	}
	if pWhite.SortWithWhitelist(allowed, "orders.created_at DESC") == nil {
		t.Fatal("expected non-nil whitelist sort scope")
	}

	pWhiteUnknown := response.PaginationParams{SortBy: "unknown_col", SortOrder: "asc"}
	if got := pWhiteUnknown.ResolveSortWithWhitelist(allowed, "orders.created_at DESC"); got != "orders.created_at DESC" {
		t.Fatalf("expected fallback on non-whitelisted column, got %q", got)
	}
}

func TestParsePagination(t *testing.T) {
	app := fiber.New()

	app.Get("/test", func(c fiber.Ctx) error {
		p := response.ParsePagination(c)
		return c.JSON(p)
	})

	t.Run("default params", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("failed test request: %v", err)
		}
		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("expected 200, got %d", resp.StatusCode)
		}
	})

	t.Run("query params with limit fallback", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test?page=3&limit=50&sort_by=email&sort_order=asc", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("failed test request: %v", err)
		}
		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("expected 200, got %d", resp.StatusCode)
		}
	})
}
