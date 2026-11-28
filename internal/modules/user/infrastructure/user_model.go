package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/user/domain"
)

// UserModel maps the users PostgreSQL table for GORM persistence.
type UserModel struct {
	ID        string         `gorm:"column:id;type:uuid;primaryKey"`
	Username  string         `gorm:"column:username;type:varchar(100);not null"`
	Name      *string        `gorm:"column:name;type:varchar(150)"`
	Email     *string        `gorm:"column:email;type:varchar(255)"`
	Password  string         `gorm:"column:password;type:varchar(255);not null"`
	Pin       *string        `gorm:"column:pin;type:varchar(255)"`
	Status    string         `gorm:"column:status;type:varchar(50);not null;default:'ACTIVE'"`
	CreatedAt time.Time      `gorm:"column:created_at;not null"`
	UpdatedAt time.Time      `gorm:"column:updated_at;not null"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName returns the PostgreSQL table name for UserModel.
func (UserModel) TableName() string {
	return "users"
}

// ToDomain converts a GORM UserModel into a pure domain User entity.
func (m *UserModel) ToDomain() *domain.User {
	if m == nil {
		return nil
	}

	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		deletedAt = &m.DeletedAt.Time
	}

	return &domain.User{
		ID:        m.ID,
		Username:  m.Username,
		Name:      m.Name,
		Email:     m.Email,
		Password:  m.Password,
		Pin:       m.Pin,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
		DeletedAt: deletedAt,
	}
}

// FromUserDomain converts a pure domain User entity into a GORM UserModel.
func FromUserDomain(d *domain.User) *UserModel {
	if d == nil {
		return nil
	}

	var deletedAt gorm.DeletedAt
	if d.DeletedAt != nil {
		deletedAt = gorm.DeletedAt{Time: *d.DeletedAt, Valid: true}
	}

	return &UserModel{
		ID:        d.ID,
		Username:  d.Username,
		Name:      d.Name,
		Email:     d.Email,
		Password:  d.Password,
		Pin:       d.Pin,
		Status:    d.Status,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
		DeletedAt: deletedAt,
	}
}
