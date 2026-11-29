package domain

import "errors"

var (
	// ErrCategoryNotFound indicates the requested category does not exist.
	ErrCategoryNotFound = errors.New("category not found")
	// ErrInvalidSPKCategory indicates spk_category_id does not exist or points to itself.
	ErrInvalidSPKCategory = errors.New("invalid spk category reference")
	// ErrSelfSPKCategory indicates a category cannot reference itself as its SPK parent.
	ErrSelfSPKCategory = errors.New("category cannot reference itself as spk category")
	// ErrInvalidSequence indicates sequence is below the minimum allowed value (1).
	ErrInvalidSequence = errors.New("sequence must be at least 1")
	// ErrSequenceOutOfBounds indicates target sequence exceeds the maximum active sequence.
	ErrSequenceOutOfBounds = errors.New("target sequence exceeds maximum active sequence")
)
