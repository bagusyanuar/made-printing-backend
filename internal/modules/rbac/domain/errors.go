package domain

import "errors"

var (
	// ErrRoleNotFound indicates the requested role does not exist.
	ErrRoleNotFound = errors.New("role not found")
	// ErrRoleCodeAlreadyExists indicates a role with the same code is already registered.
	ErrRoleCodeAlreadyExists = errors.New("role code already exists")
	// ErrSystemRoleProtected indicates a built-in system role cannot be deleted or deactivated.
	ErrSystemRoleProtected = errors.New("system role is protected")
	// ErrInvalidPermissions indicates one or more provided permission IDs do not exist.
	ErrInvalidPermissions = errors.New("one or more permissions are invalid")
	// ErrInvalidRoles indicates one or more provided role IDs do not exist or are inactive.
	ErrInvalidRoles = errors.New("one or more roles are invalid")
	// ErrCannotRemoveCriticalPermissions prevents locking admins out of RBAC management.
	ErrCannotRemoveCriticalPermissions = errors.New("cannot remove critical rbac permissions from OWNER role")
)
