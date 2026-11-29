package domain

import "errors"

var (
	// ErrAttributeNotFound indicates the requested attribute does not exist.
	ErrAttributeNotFound = errors.New("attribute not found")
	// ErrAttributeCodeAlreadyExists indicates an active attribute with the same code already exists.
	ErrAttributeCodeAlreadyExists = errors.New("attribute code already exists")
	// ErrInvalidValueType indicates an unsupported attribute value_type.
	ErrInvalidValueType = errors.New("invalid attribute value_type")
	// ErrOptionsRequired indicates options must be provided when value_type is options.
	ErrOptionsRequired = errors.New("at least one option is required when value_type is options")
	// ErrDuplicateOptionValue indicates duplicate option values within the same attribute.
	ErrDuplicateOptionValue = errors.New("duplicate option value")
)
