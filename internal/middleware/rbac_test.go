package middleware_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	"github.com/bagusyanuar/made-printing-backend/pkg/contextutil"
)

type stubPermissionChecker struct {
	allowed bool
	err     error
}

func (s *stubPermissionChecker) HasPermission(_ context.Context, _, _ string) (bool, error) {
	return s.allowed, s.err
}

func TestRequirePermission(t *testing.T) {
	tests := []struct {
		name       string
		checker    middleware.PermissionChecker
		userID     string
		wantStatus int
	}{
		{
			name:       "nil checker returns 500",
			checker:    nil,
			userID:     "u-1",
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "missing user id returns 401",
			checker:    &stubPermissionChecker{allowed: true},
			userID:     "",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "checker error returns 500",
			checker:    &stubPermissionChecker{err: errors.New("db down")},
			userID:     "u-1",
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "missing permission returns 403",
			checker:    &stubPermissionChecker{allowed: false},
			userID:     "u-1",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "allowed permission passes through",
			checker:    &stubPermissionChecker{allowed: true},
			userID:     "u-1",
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()
			app.Get("/protected", func(c fiber.Ctx) error {
				if tt.userID != "" {
					contextutil.SetUserID(c, tt.userID)
				}
				return c.Next()
			}, middleware.RequirePermission(tt.checker, "users:read"), func(c fiber.Ctx) error {
				return c.SendStatus(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test() error = %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Fatalf("got status %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}
