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

	"github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
)

type stubRBACUsecase struct{}

func (s *stubRBACUsecase) ListRoles(_ context.Context, _ domain.RoleFilter, _ domain.PageQuery) ([]*usecase.RoleResponse, int64, error) {
	return []*usecase.RoleResponse{{ID: "11111111-1111-4111-8111-111111111111", Code: "OWNER", Name: "Owner", IsSystem: true, IsActive: true}}, 1, nil
}
func (s *stubRBACUsecase) GetRoleLookup(_ context.Context, _ domain.RoleFilter, _ domain.PageQuery) ([]*domain.RoleLookup, int64, error) {
	return []*domain.RoleLookup{{ID: "11111111-1111-4111-8111-111111111111", Code: "OWNER", Name: "Owner"}}, 1, nil
}
func (s *stubRBACUsecase) GetRoleByID(_ context.Context, id string) (*usecase.RoleDetailResponse, error) {
	return &usecase.RoleDetailResponse{RoleResponse: usecase.RoleResponse{ID: id, Code: "OWNER", Name: "Owner"}}, nil
}
func (s *stubRBACUsecase) CreateRole(_ context.Context, input usecase.CreateRoleInput) (*usecase.RoleResponse, error) {
	return &usecase.RoleResponse{ID: "22222222-2222-4222-8222-222222222222", Code: input.Code, Name: input.Name, IsActive: true}, nil
}
func (s *stubRBACUsecase) UpdateRole(_ context.Context, id string, input usecase.UpdateRoleInput) (*usecase.RoleResponse, error) {
	return &usecase.RoleResponse{ID: id, Code: "CUSTOM", Name: "Updated"}, nil
}
func (s *stubRBACUsecase) DeleteRole(_ context.Context, _ string) error { return nil }
func (s *stubRBACUsecase) ListPermissions(_ context.Context, _ *string) ([]usecase.PermissionGroupResponse, error) {
	return []usecase.PermissionGroupResponse{{
		Module:      "users",
		Permissions: []usecase.PermissionResponse{{ID: "33333333-3333-4333-8333-333333333333", Module: "users", Code: "users:read", Name: "View Users"}},
	}}, nil
}
func (s *stubRBACUsecase) SyncRolePermissions(_ context.Context, id string, _ []string) (*usecase.RoleDetailResponse, error) {
	return &usecase.RoleDetailResponse{RoleResponse: usecase.RoleResponse{ID: id, Code: "CUSTOM", Name: "Custom"}}, nil
}
func (s *stubRBACUsecase) GetUserRoles(_ context.Context, userID string) (*usecase.UserRolesResponse, error) {
	return &usecase.UserRolesResponse{UserID: userID, Roles: []usecase.RoleResponse{}, Permissions: []string{}}, nil
}
func (s *stubRBACUsecase) SyncUserRoles(_ context.Context, userID string, _ []string) (*usecase.UserRolesResponse, error) {
	return &usecase.UserRolesResponse{UserID: userID, Roles: []usecase.RoleResponse{}, Permissions: []string{}}, nil
}

type stubChecker struct {
	allow map[string]bool
}

func (c *stubChecker) HasPermission(_ context.Context, _, perm string) (bool, error) {
	return c.allow[perm], nil
}

func setupRBACTestApp(t *testing.T, allow map[string]bool) (*fiber.App, string) {
	t.Helper()
	priv, pub, err := jwt.GenerateRSAKeyPair(2048)
	if err != nil {
		t.Fatalf("jwt.GenerateRSAKeyPair() error = %v", err)
	}
	jwtManager := jwt.NewRSAManager(priv, pub, "made-printing-test", "made-printing-test")
	token, err := jwtManager.GenerateToken(jwt.TokenPayload{
		UserID:   "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		Name:     "Owner",
		Duration: time.Hour,
	})
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	app := fiber.New()
	v1 := app.Group("/api/v1")
	delivery.RegisterRBACRoutes(v1, &stubRBACUsecase{}, jwtManager, &stubChecker{allow: allow}, slog.New(slog.DiscardHandler))
	return app, token
}

func TestRBACHandler_PermissionsAndLookup(t *testing.T) {
	app, token := setupRBACTestApp(t, map[string]bool{"rbac:read": true})

	// Lookup works with Auth only
	reqLookup := httptest.NewRequest(http.MethodGet, "/api/v1/rbac/roles/lookup", nil)
	reqLookup.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	respLookup, err := app.Test(reqLookup)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer respLookup.Body.Close()
	if respLookup.StatusCode != http.StatusOK {
		t.Fatalf("lookup status = %d, want 200", respLookup.StatusCode)
	}

	// ListPermissions allowed with rbac:read
	reqPerms := httptest.NewRequest(http.MethodGet, "/api/v1/rbac/permissions", nil)
	reqPerms.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	respPerms, err := app.Test(reqPerms)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer respPerms.Body.Close()
	if respPerms.StatusCode != http.StatusOK {
		t.Fatalf("permissions status = %d, want 200", respPerms.StatusCode)
	}

	// CreateRole forbidden without rbac:manage
	body, _ := json.Marshal(map[string]string{"code": "SUPERVISOR", "name": "Supervisor"})
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/v1/rbac/roles", bytes.NewReader(body))
	reqCreate.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	reqCreate.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	respCreate, err := app.Test(reqCreate)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer respCreate.Body.Close()
	if respCreate.StatusCode != http.StatusForbidden {
		t.Fatalf("create role without rbac:manage status = %d, want 403", respCreate.StatusCode)
	}
}
