package usecase

import (
	"time"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/domain"
)

// CreateRoleInput carries validated fields to create a new role.
type CreateRoleInput struct {
	ID          string
	Code        string
	Name        string
	Description *string
	IsActive    *bool
}

// UpdateRoleInput carries fields to update an existing role.
type UpdateRoleInput struct {
	Code        *string
	Name        *string
	Description *string
	IsActive    *bool
}

// RoleResponse represents a role summary in list/create/update responses.
type RoleResponse struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsSystem    bool      `json:"is_system"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// PermissionResponse represents a single capability item for the UI checklist.
type PermissionResponse struct {
	ID          string  `json:"id"`
	Module      string  `json:"module"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

// PermissionGroupResponse groups permissions by module for rendering UI checklists.
type PermissionGroupResponse struct {
	Module      string               `json:"module"`
	Permissions []PermissionResponse `json:"permissions"`
}

// RoleDetailResponse combines a role with its assigned permissions.
type RoleDetailResponse struct {
	RoleResponse
	Permissions []PermissionResponse `json:"permissions"`
}

// UserRolesResponse represents the roles and effective permission codes of a user.
type UserRolesResponse struct {
	UserID      string         `json:"user_id"`
	Roles       []RoleResponse `json:"roles"`
	Permissions []string       `json:"permissions"`
}

// ToRoleResponse maps a domain.Role to RoleResponse.
func ToRoleResponse(r *domain.Role) *RoleResponse {
	if r == nil {
		return nil
	}
	return &RoleResponse{
		ID:          r.ID,
		Code:        r.Code,
		Name:        r.Name,
		Description: r.Description,
		IsSystem:    r.IsSystem,
		IsActive:    r.IsActive,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}

// ToRoleResponses maps a slice of domain.Role to RoleResponse.
func ToRoleResponses(roles []*domain.Role) []*RoleResponse {
	out := make([]*RoleResponse, len(roles))
	for i, r := range roles {
		out[i] = ToRoleResponse(r)
	}
	return out
}

// ToPermissionResponse maps a domain.Permission to PermissionResponse.
func ToPermissionResponse(p *domain.Permission) PermissionResponse {
	return PermissionResponse{
		ID:          p.ID,
		Module:      p.Module,
		Code:        p.Code,
		Name:        p.Name,
		Description: p.Description,
	}
}
