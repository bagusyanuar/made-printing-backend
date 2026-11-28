package delivery

// LoginRequest defines HTTP payload for login (username-anchored in Phase 1).
type LoginRequest struct {
	Identifier string `json:"identifier" validate:"required"`
	Password   string `json:"password" validate:"required,min=6,max=72"`
}

// ChangePasswordRequest defines HTTP payload for authenticated self-service password change.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=72"`
}
