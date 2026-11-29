package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	// RoleOwner is the built-in full-access owner role.
	RoleOwner = "OWNER"
)

// Role represents a pure RBAC role entity.
type Role struct {
	ID          string
	Code        string
	Name        string
	Description *string
	IsSystem    bool
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

// NewRole constructs a normalized Role entity, generating a UUID if id is empty.
func NewRole(id, code, name string, description *string, isSystem, isActive bool) *Role {
	if strings.TrimSpace(id) == "" {
		id = uuid.NewString()
	}
	return &Role{
		ID:          strings.TrimSpace(id),
		Code:        strings.ToUpper(strings.TrimSpace(code)),
		Name:        strings.TrimSpace(name),
		Description: description,
		IsSystem:    isSystem,
		IsActive:    isActive,
	}
}

// Permission represents a backend-registered action capability grouped by module.
type Permission struct {
	ID          string
	Module      string
	Code        string
	Name        string
	Description *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// RoleLookup represents a minimal active role reference for UI comboboxes.
type RoleLookup struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// RoleFilter carries optional list/lookup filters.
type RoleFilter struct {
	IsActive *bool
	Search   *string
}

// PageQuery carries database-agnostic pagination parameters.
type PageQuery struct {
	Page    int
	PerPage int
	Offset  int
}
