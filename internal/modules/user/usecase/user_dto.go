package usecase

import (
	"time"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/user/domain"
)

// CreateUserInput carries validated data to create a new user entity.
type CreateUserInput struct {
	ID       string
	Username string
	Name     *string
	Email    *string
	Password string
	PIN      *string
	Status   string
}

// UpdateUserInput carries fields for updating an existing user profile.
type UpdateUserInput struct {
	Username *string
	Name     *string
	Email    *string
	PIN      *string
	Status   *string
}

// UserResponse represents the safe public/admin view of a User (excluding password and PIN).
type UserResponse struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Name      *string   `json:"name"`
	Email     *string   `json:"email"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ToUserResponse maps a domain.User to a safe UserResponse DTO.
func ToUserResponse(u *domain.User) *UserResponse {
	if u == nil {
		return nil
	}
	return &UserResponse{
		ID:        u.ID,
		Username:  u.Username,
		Name:      u.Name,
		Email:     u.Email,
		Status:    u.Status,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// ToUserResponses maps a slice of domain.User entities to UserResponse DTOs.
func ToUserResponses(users []*domain.User) []*UserResponse {
	out := make([]*UserResponse, len(users))
	for i, u := range users {
		out[i] = ToUserResponse(u)
	}
	return out
}
