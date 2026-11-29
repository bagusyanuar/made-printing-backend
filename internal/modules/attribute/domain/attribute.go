package domain

import (
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	ValueTypeText    = "text"
	ValueTypeNumber  = "number"
	ValueTypeBoolean = "boolean"
	ValueTypeOptions = "options"
)

// ValidValueTypes lists all supported attribute value types.
var ValidValueTypes = []string{ValueTypeText, ValueTypeNumber, ValueTypeBoolean, ValueTypeOptions}

// IsValidValueType reports whether vt is a supported attribute value_type.
func IsValidValueType(vt string) bool {
	return slices.Contains(ValidValueTypes, strings.ToLower(strings.TrimSpace(vt)))
}

// Attribute represents a pure product variant attribute entity.
type Attribute struct {
	ID        string
	Name      string
	Code      string
	ValueType string
	Options   []AttributeOption
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// AttributeOption represents a selectable option value for an options-type attribute.
type AttributeOption struct {
	ID          string
	AttributeID string
	Value       string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewAttribute constructs a normalized Attribute entity, generating a UUID if id is empty.
func NewAttribute(id, name, code, valueType string, options []AttributeOption) *Attribute {
	if strings.TrimSpace(id) == "" {
		id = uuid.NewString()
	}
	return &Attribute{
		ID:        strings.TrimSpace(id),
		Name:      strings.TrimSpace(name),
		Code:      strings.ToLower(strings.TrimSpace(code)),
		ValueType: strings.ToLower(strings.TrimSpace(valueType)),
		Options:   options,
	}
}

// AttributeOptionLookup represents a minimal option item in attribute lookups.
type AttributeOptionLookup struct {
	ID    string `json:"id"`
	Value string `json:"value"`
}

// AttributeLookup represents a lightweight attribute reference with options for UI product forms.
type AttributeLookup struct {
	ID        string                  `json:"id"`
	Name      string                  `json:"name"`
	Code      string                  `json:"code"`
	ValueType string                  `json:"value_type"`
	Options   []AttributeOptionLookup `json:"options"`
}

// AttributeFilter carries optional list/lookup filters.
type AttributeFilter struct {
	ValueType *string
	Search    *string
}

// PageQuery carries database-agnostic pagination parameters.
type PageQuery struct {
	Page    int
	PerPage int
	Offset  int
}
