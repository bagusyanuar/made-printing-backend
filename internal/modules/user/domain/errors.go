package domain

import "errors"

var (
	ErrUserNotFound          = errors.New("user not found")
	ErrUserInactive          = errors.New("user account is inactive or suspended")
	ErrEmailAlreadyExists    = errors.New("email is already registered")
	ErrUsernameAlreadyExists = errors.New("username is already registered")
	ErrInvalidStatus         = errors.New("invalid user status")
	ErrPasswordTooLong       = errors.New("password exceeds maximum allowed length")
)
