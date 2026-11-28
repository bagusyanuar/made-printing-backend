package domain

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	StatusActive    = "ACTIVE"
	StatusInactive  = "INACTIVE"
	StatusSuspended = "SUSPENDED"
)

// IsValidStatus reports whether status is one of ACTIVE, INACTIVE, or SUSPENDED.
func IsValidStatus(status string) bool {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case StatusActive, StatusInactive, StatusSuspended:
		return true
	default:
		return false
	}
}

// User represents a system identity (admin, cashier, designer, production, or owner).
type User struct {
	ID        string     `json:"id"`
	Username  string     `json:"username"`
	Name      *string    `json:"name"`
	Email     *string    `json:"email"`
	Password  string     `json:"-"`
	Pin       *string    `json:"-"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"-"`
}

// NewUser creates a User entity. If id is empty, a new UUID v4 is generated.
func NewUser(id, username string, name, email *string, hashedPassword string, hashedPIN *string, status string) *User {
	if strings.TrimSpace(id) == "" {
		id = uuid.NewString()
	}
	if strings.TrimSpace(status) == "" {
		status = StatusActive
	} else {
		status = strings.ToUpper(strings.TrimSpace(status))
	}

	now := time.Now().UTC()
	return &User{
		ID:        id,
		Username:  strings.TrimSpace(username),
		Name:      name,
		Email:     email,
		Password:  hashedPassword,
		Pin:       hashedPIN,
		Status:    status,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// DisplayName returns Name when present and non-empty, otherwise Username.
func (u *User) DisplayName() string {
	if u.Name != nil && strings.TrimSpace(*u.Name) != "" {
		return *u.Name
	}
	return u.Username
}

// UserLookup represents a lightweight active user reference for UI comboboxes and dropdowns.
type UserLookup struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
}

// UserFilter defines query criteria for listing or looking up users.
type UserFilter struct {
	Status *string
	Search *string
}

// PageQuery carries pagination offsets and limits without transport or ORM dependencies.
type PageQuery struct {
	Page    int
	PerPage int
	Offset  int
}

// UserRepository defines persistence contracts for User entities.
type UserRepository interface {
	GetByID(ctx context.Context, id string) (*User, error)
	GetByIDs(ctx context.Context, ids []string) ([]*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	List(ctx context.Context, filter UserFilter, page PageQuery) ([]*User, int64, error)
	GetLookup(ctx context.Context, filter UserFilter, page PageQuery) ([]*UserLookup, int64, error)
	Create(ctx context.Context, user *User) error
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id string) error
}
