package domain

import "errors"

var (
	// ErrSupplierNotFound indicates the requested supplier does not exist.
	ErrSupplierNotFound = errors.New("supplier not found")
	// ErrInvalidSequence indicates sequence is below the minimum allowed value (1).
	ErrInvalidSequence = errors.New("sequence must be at least 1")
	// ErrSequenceOutOfBounds indicates target sequence exceeds the maximum active sequence.
	ErrSequenceOutOfBounds = errors.New("target sequence exceeds maximum active sequence")
)
