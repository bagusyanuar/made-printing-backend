package delivery

// CreateUserRequest defines HTTP payload to create a new user account.
type CreateUserRequest struct {
	ID       string  `json:"id" validate:"omitempty,uuid4"`
	Username string  `json:"username" validate:"required,min=3,max=100"`
	Name     *string `json:"name" validate:"omitempty,max=150"`
	Email    *string `json:"email" validate:"omitempty,email,max=255"`
	Password string  `json:"password" validate:"required,min=8,max=72"`
	PIN      *string `json:"pin" validate:"omitempty,numeric,min=4,max=8"`
	Status   string  `json:"status" validate:"omitempty,oneof=ACTIVE INACTIVE SUSPENDED"`
}

// UpdateUserRequest defines HTTP payload for updating user profile fields.
type UpdateUserRequest struct {
	Username *string `json:"username" validate:"omitempty,min=3,max=100"`
	Name     *string `json:"name" validate:"omitempty,max=150"`
	Email    *string `json:"email" validate:"omitempty,email,max=255"`
	PIN      *string `json:"pin" validate:"omitempty,numeric,min=4,max=8"`
	Status   *string `json:"status" validate:"omitempty,oneof=ACTIVE INACTIVE SUSPENDED"`
}

// UpdateUserStatusRequest defines HTTP payload for toggling user status.
type UpdateUserStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=ACTIVE INACTIVE SUSPENDED"`
}

// ChangePasswordRequest defines HTTP payload for resetting/changing a user's password.
type ChangePasswordRequest struct {
	NewPassword string `json:"new_password" validate:"required,min=8,max=72"`
}
