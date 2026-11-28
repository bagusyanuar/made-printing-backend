package usecase

import (
	"time"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/auth/domain"
)

// LoginInput carries credentials for standard login.
// Phase 1 resolves Identifier against username; Phase 2 will add email resolution.
type LoginInput struct {
	Identifier string
	Password   string
}

// UserOutput represents the authenticated user summary returned on login.
type UserOutput struct {
	ID       string  `json:"id"`
	Username string  `json:"username"`
	Name     *string `json:"name"`
	Email    *string `json:"email"`
	Status   string  `json:"status"`
}

// AuthOutput combines the authenticated user and issued token metadata.
type AuthOutput struct {
	User   UserOutput       `json:"user"`
	Tokens domain.TokenPair `json:"tokens"`
}

// UserProfileOutput represents the full non-sensitive profile returned by /auth/me.
type UserProfileOutput struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Name      *string   `json:"name"`
	Email     *string   `json:"email"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ChangePasswordInput carries parameters for self-service password updates.
type ChangePasswordInput struct {
	UserID          string
	CurrentPassword string
	NewPassword     string
}
