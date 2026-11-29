package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/domain"
)

// RoleModel is the GORM persistence model for the roles table.
type RoleModel struct {
	ID          string         `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	Code        string         `gorm:"column:code;type:varchar(50);not null"`
	Name        string         `gorm:"column:name;type:varchar(100);not null"`
	Description *string        `gorm:"column:description;type:text"`
	IsSystem    bool           `gorm:"column:is_system;not null;default:false"`
	IsActive    bool           `gorm:"column:is_active;not null;default:true"`
	CreatedAt   time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName returns the PostgreSQL table name.
func (RoleModel) TableName() string {
	return "roles"
}

// ToDomain maps a RoleModel to a pure domain.Role entity.
func (m *RoleModel) ToDomain() *domain.Role {
	if m == nil {
		return nil
	}
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}
	return &domain.Role{
		ID:          m.ID,
		Code:        m.Code,
		Name:        m.Name,
		Description: m.Description,
		IsSystem:    m.IsSystem,
		IsActive:    m.IsActive,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		DeletedAt:   deletedAt,
	}
}

// FromRoleDomain maps a pure domain.Role entity to RoleModel.
func FromRoleDomain(r *domain.Role) *RoleModel {
	if r == nil {
		return nil
	}
	return &RoleModel{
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

// PermissionModel is the GORM persistence model for the permissions table.
type PermissionModel struct {
	ID          string    `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	Module      string    `gorm:"column:module;type:varchar(50);not null"`
	Code        string    `gorm:"column:code;type:varchar(100);not null"`
	Name        string    `gorm:"column:name;type:varchar(150);not null"`
	Description *string   `gorm:"column:description;type:text"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

// TableName returns the PostgreSQL table name.
func (PermissionModel) TableName() string {
	return "permissions"
}

// ToDomain maps a PermissionModel to a pure domain.Permission entity.
func (m *PermissionModel) ToDomain() *domain.Permission {
	if m == nil {
		return nil
	}
	return &domain.Permission{
		ID:          m.ID,
		Module:      m.Module,
		Code:        m.Code,
		Name:        m.Name,
		Description: m.Description,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

// RolePermissionModel represents the role_permissions join table.
type RolePermissionModel struct {
	RoleID       string    `gorm:"column:role_id;type:uuid;primaryKey"`
	PermissionID string    `gorm:"column:permission_id;type:uuid;primaryKey"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime"`
}

// TableName returns the PostgreSQL table name.
func (RolePermissionModel) TableName() string {
	return "role_permissions"
}

// UserRoleModel represents the user_roles join table.
type UserRoleModel struct {
	UserID    string    `gorm:"column:user_id;type:uuid;primaryKey"`
	RoleID    string    `gorm:"column:role_id;type:uuid;primaryKey"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

// TableName returns the PostgreSQL table name.
func (UserRoleModel) TableName() string {
	return "user_roles"
}
