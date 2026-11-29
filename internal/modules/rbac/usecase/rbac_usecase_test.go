package usecase_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/usecase"
)

type mockRBACRepo struct {
	rolesByID   map[string]*domain.Role
	rolesByCode map[string]*domain.Role
	permissions []*domain.Permission
	rolePerms   map[string][]*domain.Permission
	userPerms   map[string][]string
	permQueries int
}

func newMockRBACRepo() *mockRBACRepo {
	return &mockRBACRepo{
		rolesByID:   make(map[string]*domain.Role),
		rolesByCode: make(map[string]*domain.Role),
		rolePerms:   make(map[string][]*domain.Permission),
		userPerms:   make(map[string][]string),
	}
}

func (m *mockRBACRepo) ListRoles(_ context.Context, _ domain.RoleFilter, _ domain.PageQuery) ([]*domain.Role, int64, error) {
	return nil, 0, nil
}
func (m *mockRBACRepo) GetRoleLookup(_ context.Context, _ domain.RoleFilter, _ domain.PageQuery) ([]*domain.RoleLookup, int64, error) {
	return nil, 0, nil
}
func (m *mockRBACRepo) GetRoleByID(_ context.Context, id string) (*domain.Role, error) {
	r, ok := m.rolesByID[id]
	if !ok {
		return nil, domain.ErrRoleNotFound
	}
	return r, nil
}
func (m *mockRBACRepo) GetRoleByCode(_ context.Context, code string) (*domain.Role, error) {
	r, ok := m.rolesByCode[code]
	if !ok {
		return nil, domain.ErrRoleNotFound
	}
	return r, nil
}
func (m *mockRBACRepo) CreateRole(_ context.Context, role *domain.Role) error {
	m.rolesByID[role.ID] = role
	m.rolesByCode[role.Code] = role
	return nil
}
func (m *mockRBACRepo) UpdateRole(_ context.Context, role *domain.Role) error {
	m.rolesByID[role.ID] = role
	m.rolesByCode[role.Code] = role
	return nil
}
func (m *mockRBACRepo) DeleteRole(_ context.Context, id string) error {
	delete(m.rolesByID, id)
	return nil
}
func (m *mockRBACRepo) ListPermissions(_ context.Context, _ *string) ([]*domain.Permission, error) {
	return m.permissions, nil
}
func (m *mockRBACRepo) GetPermissionsByRoleID(_ context.Context, roleID string) ([]*domain.Permission, error) {
	return m.rolePerms[roleID], nil
}
func (m *mockRBACRepo) GetPermissionIDsByCodes(_ context.Context, codes []string) ([]string, error) {
	want := make(map[string]struct{}, len(codes))
	for _, c := range codes {
		want[c] = struct{}{}
	}
	var ids []string
	for _, p := range m.permissions {
		if _, ok := want[p.Code]; ok {
			ids = append(ids, p.ID)
		}
	}
	return ids, nil
}
func (m *mockRBACRepo) CountPermissionsByIDs(_ context.Context, ids []string) (int64, error) {
	var count int64
	for _, id := range ids {
		for _, p := range m.permissions {
			if p.ID == id {
				count++
				break
			}
		}
	}
	return count, nil
}
func (m *mockRBACRepo) SyncRolePermissions(_ context.Context, roleID string, permissionIDs []string) error {
	var synced []*domain.Permission
	for _, id := range permissionIDs {
		for _, p := range m.permissions {
			if p.ID == id {
				synced = append(synced, p)
				break
			}
		}
	}
	m.rolePerms[roleID] = synced
	return nil
}
func (m *mockRBACRepo) GetRolesByUserID(_ context.Context, _ string) ([]*domain.Role, error) {
	return nil, nil
}
func (m *mockRBACRepo) GetUserPermissionCodes(_ context.Context, userID string) ([]string, error) {
	m.permQueries++
	return m.userPerms[userID], nil
}
func (m *mockRBACRepo) CountActiveRolesByIDs(_ context.Context, _ []string) (int64, error) {
	return 0, nil
}
func (m *mockRBACRepo) SyncUserRoles(_ context.Context, _ string, _ []string) error {
	return nil
}

func TestRBACCache_HitAndInvalidate(t *testing.T) {
	repo := newMockRBACRepo()
	repo.userPerms["u-1"] = []string{"users:read"}
	cache := usecase.NewRBACCache(repo)

	allowed, err := cache.HasPermission(context.Background(), "u-1", "users:read")
	if err != nil || !allowed {
		t.Fatalf("expected allowed=true, err=nil; got allowed=%v, err=%v", allowed, err)
	}
	allowed, err = cache.HasPermission(context.Background(), "u-1", "users:delete")
	if err != nil || allowed {
		t.Fatalf("expected allowed=false, err=nil; got allowed=%v, err=%v", allowed, err)
	}
	if repo.permQueries != 1 {
		t.Fatalf("expected 1 repo query due to cache hit, got %d", repo.permQueries)
	}

	cache.InvalidateUser("u-1")
	repo.userPerms["u-1"] = []string{"users:read", "users:delete"}
	allowed, err = cache.HasPermission(context.Background(), "u-1", "users:delete")
	if err != nil || !allowed {
		t.Fatalf("expected allowed=true after invalidation, got allowed=%v, err=%v", allowed, err)
	}
	if repo.permQueries != 2 {
		t.Fatalf("expected 2 repo queries after invalidation, got %d", repo.permQueries)
	}
}

func TestRBACUsecase_SystemRoleAndOwnerAntiLockout(t *testing.T) {
	repo := newMockRBACRepo()
	ownerRole := &domain.Role{ID: "r-owner", Code: "OWNER", Name: "Owner", IsSystem: true, IsActive: true}
	repo.rolesByID[ownerRole.ID] = ownerRole
	repo.rolesByCode[ownerRole.Code] = ownerRole
	repo.permissions = []*domain.Permission{
		{ID: "p-1", Module: "rbac", Code: "rbac:read", Name: "View RBAC"},
		{ID: "p-2", Module: "rbac", Code: "rbac:manage", Name: "Manage RBAC"},
		{ID: "p-3", Module: "users", Code: "users:read", Name: "View Users"},
	}

	cache := usecase.NewRBACCache(repo)
	uc := usecase.NewRBACUsecase(repo, nil, cache, slog.New(slog.DiscardHandler))

	if err := uc.DeleteRole(context.Background(), ownerRole.ID); !errors.Is(err, domain.ErrSystemRoleProtected) {
		t.Fatalf("expected ErrSystemRoleProtected, got %v", err)
	}

	// Attempting to remove rbac:manage from OWNER must fail
	if _, err := uc.SyncRolePermissions(context.Background(), ownerRole.ID, []string{"p-1", "p-3"}); !errors.Is(err, domain.ErrCannotRemoveCriticalPermissions) {
		t.Fatalf("expected ErrCannotRemoveCriticalPermissions, got %v", err)
	}

	// Keeping rbac:read + rbac:manage succeeds
	res, err := uc.SyncRolePermissions(context.Background(), ownerRole.ID, []string{"p-1", "p-2"})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if len(res.Permissions) != 2 {
		t.Fatalf("expected 2 permissions, got %d", len(res.Permissions))
	}

	groups, err := uc.ListPermissions(context.Background(), nil)
	if err != nil || len(groups) != 2 {
		t.Fatalf("expected 2 permission groups, got %d (err=%v)", len(groups), err)
	}
}
