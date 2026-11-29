package domain

import "context"

// RBACRepository defines persistence contracts for roles, permissions, and user role assignments.
type RBACRepository interface {
	ListRoles(ctx context.Context, filter RoleFilter, page PageQuery) ([]*Role, int64, error)
	GetRoleLookup(ctx context.Context, filter RoleFilter, page PageQuery) ([]*RoleLookup, int64, error)
	GetRoleByID(ctx context.Context, id string) (*Role, error)
	GetRoleByCode(ctx context.Context, code string) (*Role, error)
	CreateRole(ctx context.Context, role *Role) error
	UpdateRole(ctx context.Context, role *Role) error
	DeleteRole(ctx context.Context, id string) error

	ListPermissions(ctx context.Context, module *string) ([]*Permission, error)
	GetPermissionsByRoleID(ctx context.Context, roleID string) ([]*Permission, error)
	GetPermissionIDsByCodes(ctx context.Context, codes []string) ([]string, error)
	CountPermissionsByIDs(ctx context.Context, ids []string) (int64, error)
	SyncRolePermissions(ctx context.Context, roleID string, permissionIDs []string) error

	GetRolesByUserID(ctx context.Context, userID string) ([]*Role, error)
	GetUserPermissionCodes(ctx context.Context, userID string) ([]string, error)
	CountActiveRolesByIDs(ctx context.Context, ids []string) (int64, error)
	SyncUserRoles(ctx context.Context, userID string, roleIDs []string) error
}
