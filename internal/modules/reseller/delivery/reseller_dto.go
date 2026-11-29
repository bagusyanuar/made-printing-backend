package delivery

// CreateResellerRequest defines HTTP payload to create a reseller.
type CreateResellerRequest struct {
	ID              string  `json:"id" validate:"omitempty,uuid4"`
	CustomerLevelID *string `json:"customer_level_id" validate:"omitempty,uuid4"`
	Name            string  `json:"name" validate:"required,min=2,max=255"`
	Email           *string `json:"email" validate:"omitempty,email,max=255"`
	Phone           *string `json:"phone" validate:"omitempty,max=20"`
	Address         *string `json:"address" validate:"omitempty,max=1000"`
	CreditLimit     *int64  `json:"credit_limit" validate:"omitempty,min=0"`
}

// UpdateResellerRequest defines HTTP payload to update a reseller.
type UpdateResellerRequest struct {
	CustomerLevelID *string `json:"customer_level_id" validate:"omitempty,uuid4"`
	Name            *string `json:"name" validate:"omitempty,min=2,max=255"`
	Email           *string `json:"email" validate:"omitempty,email,max=255"`
	Phone           *string `json:"phone" validate:"omitempty,max=20"`
	Address         *string `json:"address" validate:"omitempty,max=1000"`
	CreditLimit     *int64  `json:"credit_limit" validate:"omitempty,min=0"`
}
