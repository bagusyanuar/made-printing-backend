package domain

import (
	"errors"
	"fmt"
	"strings"
)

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
	// ErrAttributeOptionInUse indicates one or more attribute options are still referenced by active product variants.
	ErrAttributeOptionInUse = errors.New("attribute option is still used by active product variants")
)

// AffectedProductRef identifies an active product variant using an attribute option.
type AffectedProductRef struct {
	OptionID    string
	ProductID   string
	ProductName string
	VariantID   string
	VariantName string
}

// OptionInUseError wraps ErrAttributeOptionInUse with the list of affected products/variants.
type OptionInUseError struct {
	Affected []AffectedProductRef
}

func (e *OptionInUseError) Error() string {
	if len(e.Affected) == 0 {
		return ErrAttributeOptionInUse.Error()
	}
	names := make([]string, 0, len(e.Affected))
	seen := make(map[string]struct{}, len(e.Affected))
	for _, ref := range e.Affected {
		label := fmt.Sprintf("%s (%s)", ref.ProductName, ref.VariantName)
		if _, ok := seen[label]; !ok {
			seen[label] = struct{}{}
			names = append(names, label)
		}
	}
	return fmt.Sprintf("%s: %s", ErrAttributeOptionInUse.Error(), strings.Join(names, ", "))
}

func (e *OptionInUseError) Unwrap() error {
	return ErrAttributeOptionInUse
}
