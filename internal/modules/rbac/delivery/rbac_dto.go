package delivery

// CreateRoleRequest defines HTTP payload to create a new custom role.
type CreateRoleRequest struct {
	ID          string  `json:"id" validate:"omitempty,uuid4"`
	Code        string  `json:"code" validate:"required,min=2,max=50"`
	Name        string  `json:"name" validate:"required,min=2,max=100"`
	Description *string `json:"description" validate:"omitempty,max=500"`
	IsActive    *bool   `json:"is_active"`
}

// UpdateRoleRequest defines HTTP payload to update role metadata.
type UpdateRoleRequest struct {
	Code        *string `json:"code" validate:"omitempty,min=2,max=50"`
	Name        *string `json:"name" validate:"omitempty,min=2,max=100"`
	Description *string `json:"description" validate:"omitempty,max=500"`
	IsActive    *bool   `json:"is_active"`
}

// SyncRolePermissionsRequest defines HTTP payload for saving the UI permission checklist of a role.
type SyncRolePermissionsRequest struct {
	PermissionIDs []string `json:"permission_ids" validate:"required,dive,uuid4"`
}

// SyncUserRolesRequest defines HTTP payload for assigning roles to a user.
type SyncUserRolesRequest struct {
	RoleIDs []string `json:"role_ids" validate:"required,dive,uuid4"`
}
