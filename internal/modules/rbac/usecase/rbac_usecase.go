package usecase

import (
	"context"
	"log/slog"
	"strings"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

// RBACUsecase defines application business rules for roles, permission checklists, and user role assignments.
type RBACUsecase interface {
	ListRoles(ctx context.Context, filter domain.RoleFilter, page domain.PageQuery) ([]*RoleResponse, int64, error)
	GetRoleLookup(ctx context.Context, filter domain.RoleFilter, page domain.PageQuery) ([]*domain.RoleLookup, int64, error)
	GetRoleByID(ctx context.Context, id string) (*RoleDetailResponse, error)
	CreateRole(ctx context.Context, input CreateRoleInput) (*RoleResponse, error)
	UpdateRole(ctx context.Context, id string, input UpdateRoleInput) (*RoleResponse, error)
	DeleteRole(ctx context.Context, id string) error

	ListPermissions(ctx context.Context, module *string) ([]PermissionGroupResponse, error)
	SyncRolePermissions(ctx context.Context, roleID string, permissionIDs []string) (*RoleDetailResponse, error)

	GetUserRoles(ctx context.Context, userID string) (*UserRolesResponse, error)
	SyncUserRoles(ctx context.Context, userID string, roleIDs []string) (*UserRolesResponse, error)
}

type rbacUsecase struct {
	repo      domain.RBACRepository
	txManager trx.Manager
	cache     *RBACCache
	log       *slog.Logger
}

// NewRBACUsecase constructs an RBACUsecase.
func NewRBACUsecase(repo domain.RBACRepository, txManager trx.Manager, cache *RBACCache, log *slog.Logger) RBACUsecase {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &rbacUsecase{
		repo:      repo,
		txManager: txManager,
		cache:     cache,
		log:       log,
	}
}

func (u *rbacUsecase) ListRoles(ctx context.Context, filter domain.RoleFilter, page domain.PageQuery) ([]*RoleResponse, int64, error) {
	roles, total, err := u.repo.ListRoles(ctx, filter, page)
	if err != nil {
		return nil, 0, err
	}
	return ToRoleResponses(roles), total, nil
}

func (u *rbacUsecase) GetRoleLookup(ctx context.Context, filter domain.RoleFilter, page domain.PageQuery) ([]*domain.RoleLookup, int64, error) {
	return u.repo.GetRoleLookup(ctx, filter, page)
}

func (u *rbacUsecase) GetRoleByID(ctx context.Context, id string) (*RoleDetailResponse, error) {
	role, err := u.repo.GetRoleByID(ctx, id)
	if err != nil {
		return nil, err
	}

	perms, err := u.repo.GetPermissionsByRoleID(ctx, role.ID)
	if err != nil {
		return nil, err
	}

	permDTOs := make([]PermissionResponse, len(perms))
	for i, p := range perms {
		permDTOs[i] = ToPermissionResponse(p)
	}

	return &RoleDetailResponse{
		RoleResponse: *ToRoleResponse(role),
		Permissions:  permDTOs,
	}, nil
}

func (u *rbacUsecase) CreateRole(ctx context.Context, input CreateRoleInput) (*RoleResponse, error) {
	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	role := domain.NewRole(input.ID, input.Code, input.Name, input.Description, false, isActive)
	if _, err := u.repo.GetRoleByCode(ctx, role.Code); err == nil {
		return nil, domain.ErrRoleCodeAlreadyExists
	}

	if err := u.repo.CreateRole(ctx, role); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "role created", slog.String("role_id", role.ID), slog.String("code", role.Code))
	return ToRoleResponse(role), nil
}

func (u *rbacUsecase) UpdateRole(ctx context.Context, id string, input UpdateRoleInput) (*RoleResponse, error) {
	role, err := u.repo.GetRoleByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Code != nil {
		normalized := strings.ToUpper(strings.TrimSpace(*input.Code))
		if role.IsSystem && normalized != role.Code {
			return nil, domain.ErrSystemRoleProtected
		}
		if normalized != role.Code {
			if existing, err := u.repo.GetRoleByCode(ctx, normalized); err == nil && existing != nil && existing.ID != role.ID {
				return nil, domain.ErrRoleCodeAlreadyExists
			}
			role.Code = normalized
		}
	}

	if input.Name != nil {
		role.Name = strings.TrimSpace(*input.Name)
	}
	if input.Description != nil {
		role.Description = input.Description
	}
	if input.IsActive != nil {
		if role.IsSystem && !*input.IsActive {
			return nil, domain.ErrSystemRoleProtected
		}
		role.IsActive = *input.IsActive
	}

	if err := u.repo.UpdateRole(ctx, role); err != nil {
		return nil, err
	}

	if u.cache != nil {
		u.cache.InvalidateAll()
	}

	u.log.InfoContext(ctx, "role updated", slog.String("role_id", role.ID), slog.String("code", role.Code))
	return ToRoleResponse(role), nil
}

func (u *rbacUsecase) DeleteRole(ctx context.Context, id string) error {
	role, err := u.repo.GetRoleByID(ctx, id)
	if err != nil {
		return err
	}
	if role.IsSystem {
		return domain.ErrSystemRoleProtected
	}

	if err := u.repo.DeleteRole(ctx, role.ID); err != nil {
		return err
	}

	if u.cache != nil {
		u.cache.InvalidateAll()
	}

	u.log.InfoContext(ctx, "role deleted", slog.String("role_id", role.ID), slog.String("code", role.Code))
	return nil
}

func (u *rbacUsecase) ListPermissions(ctx context.Context, module *string) ([]PermissionGroupResponse, error) {
	perms, err := u.repo.ListPermissions(ctx, module)
	if err != nil {
		return nil, err
	}

	groups := make([]PermissionGroupResponse, 0)
	indexByModule := make(map[string]int)

	for _, p := range perms {
		idx, exists := indexByModule[p.Module]
		if !exists {
			idx = len(groups)
			indexByModule[p.Module] = idx
			groups = append(groups, PermissionGroupResponse{
				Module:      p.Module,
				Permissions: make([]PermissionResponse, 0),
			})
		}
		groups[idx].Permissions = append(groups[idx].Permissions, ToPermissionResponse(p))
	}

	return groups, nil
}

func (u *rbacUsecase) SyncRolePermissions(ctx context.Context, roleID string, permissionIDs []string) (*RoleDetailResponse, error) {
	role, err := u.repo.GetRoleByID(ctx, roleID)
	if err != nil {
		return nil, err
	}

	uniqueIDs := dedupeTrimmed(permissionIDs)
	if len(uniqueIDs) > 0 {
		count, err := u.repo.CountPermissionsByIDs(ctx, uniqueIDs)
		if err != nil {
			return nil, err
		}
		if count != int64(len(uniqueIDs)) {
			return nil, domain.ErrInvalidPermissions
		}
	}

	// Anti-lockout: OWNER must retain critical rbac:read and rbac:manage permissions.
	if role.Code == domain.RoleOwner {
		criticalIDs, err := u.repo.GetPermissionIDsByCodes(ctx, []string{"rbac:read", "rbac:manage"})
		if err != nil {
			return nil, err
		}
		selected := make(map[string]struct{}, len(uniqueIDs))
		for _, id := range uniqueIDs {
			selected[id] = struct{}{}
		}
		for _, cid := range criticalIDs {
			if _, ok := selected[cid]; !ok {
				return nil, domain.ErrCannotRemoveCriticalPermissions
			}
		}
	}

	if err := u.runTx(ctx, func(txCtx context.Context) error {
		return u.repo.SyncRolePermissions(txCtx, role.ID, uniqueIDs)
	}); err != nil {
		return nil, err
	}

	if u.cache != nil {
		u.cache.InvalidateAll()
	}

	u.log.InfoContext(ctx, "role permissions synced",
		slog.String("role_id", role.ID),
		slog.String("code", role.Code),
		slog.Int("permissions_count", len(uniqueIDs)),
	)

	return u.GetRoleByID(ctx, role.ID)
}

func (u *rbacUsecase) GetUserRoles(ctx context.Context, userID string) (*UserRolesResponse, error) {
	roles, err := u.repo.GetRolesByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	perms, err := u.repo.GetUserPermissionCodes(ctx, userID)
	if err != nil {
		return nil, err
	}
	if perms == nil {
		perms = []string{}
	}

	roleDTOs := make([]RoleResponse, len(roles))
	for i, r := range roles {
		roleDTOs[i] = *ToRoleResponse(r)
	}

	return &UserRolesResponse{
		UserID:      userID,
		Roles:       roleDTOs,
		Permissions: perms,
	}, nil
}

func (u *rbacUsecase) SyncUserRoles(ctx context.Context, userID string, roleIDs []string) (*UserRolesResponse, error) {
	uniqueIDs := dedupeTrimmed(roleIDs)
	if len(uniqueIDs) > 0 {
		count, err := u.repo.CountActiveRolesByIDs(ctx, uniqueIDs)
		if err != nil {
			return nil, err
		}
		if count != int64(len(uniqueIDs)) {
			return nil, domain.ErrInvalidRoles
		}
	}

	if err := u.runTx(ctx, func(txCtx context.Context) error {
		return u.repo.SyncUserRoles(txCtx, userID, uniqueIDs)
	}); err != nil {
		return nil, err
	}

	if u.cache != nil {
		u.cache.InvalidateUser(userID)
	}

	u.log.InfoContext(ctx, "user roles synced",
		slog.String("user_id", userID),
		slog.Int("roles_count", len(uniqueIDs)),
	)

	return u.GetUserRoles(ctx, userID)
}

func (u *rbacUsecase) runTx(ctx context.Context, fn func(context.Context) error) error {
	if u.txManager == nil {
		return fn(ctx)
	}
	return u.txManager.Execute(ctx, fn)
}

func dedupeTrimmed(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, raw := range items {
		v := strings.TrimSpace(raw)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
