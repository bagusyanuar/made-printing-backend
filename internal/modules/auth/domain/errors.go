package domain

import "errors"

var (
	ErrInvalidCredentials      = errors.New("invalid username or password")
	ErrAccountInactive         = errors.New("user account is inactive or suspended")
	ErrTokenExpired            = errors.New("token has expired")
	ErrInvalidToken            = errors.New("invalid token")
	ErrCurrentPasswordMismatch = errors.New("current password does not match")
	ErrSamePassword            = errors.New("new password cannot be the same as current password")
	ErrTooManyAttempts         = errors.New("too many failed login attempts, account temporarily locked")
	ErrPasswordTooLong         = errors.New("password exceeds maximum allowed length")
)
