package domain

import "errors"

var (
	// ErrResellerNotFound indicates the requested reseller does not exist.
	ErrResellerNotFound = errors.New("reseller not found")
	// ErrEmailAlreadyExists indicates another active reseller uses the same email.
	ErrEmailAlreadyExists = errors.New("email is already registered")
	// ErrInvalidCustomerLevel indicates the referenced customer_level_id does not exist.
	ErrInvalidCustomerLevel = errors.New("customer level not found")
	// ErrNegativeCreditLimit indicates credit_limit cannot be negative.
	ErrNegativeCreditLimit = errors.New("credit limit cannot be negative")
)
