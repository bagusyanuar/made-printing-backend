package usecase

import (
	"time"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/domain"
)

// AttributeOptionInput carries an option value (with optional existing UUID on update).
type AttributeOptionInput struct {
	ID    string
	Value string
}

// CreateAttributeInput carries validated fields to create an attribute and its options.
type CreateAttributeInput struct {
	ID        string
	Name      string
	Code      string
	ValueType string
	Options   []AttributeOptionInput
}

// UpdateAttributeInput carries fields to update an existing attribute and replace its options.
type UpdateAttributeInput struct {
	Name      *string
	Code      *string
	ValueType *string
	Options   []AttributeOptionInput
	Force     bool
}

// AttributeOptionResponse represents a selectable option item.
type AttributeOptionResponse struct {
	ID    string `json:"id"`
	Value string `json:"value"`
}

// AttributeResponse represents the API view of an attribute.
type AttributeResponse struct {
	ID        string                    `json:"id"`
	Name      string                    `json:"name"`
	Code      string                    `json:"code"`
	ValueType string                    `json:"value_type"`
	Options   []AttributeOptionResponse `json:"options"`
	CreatedAt time.Time                 `json:"created_at"`
	UpdatedAt time.Time                 `json:"updated_at"`
}

// ToAttributeResponse maps a domain.Attribute to AttributeResponse.
func ToAttributeResponse(a *domain.Attribute) *AttributeResponse {
	if a == nil {
		return nil
	}
	opts := make([]AttributeOptionResponse, len(a.Options))
	for i, opt := range a.Options {
		opts[i] = AttributeOptionResponse{
			ID:    opt.ID,
			Value: opt.Value,
		}
	}
	return &AttributeResponse{
		ID:        a.ID,
		Name:      a.Name,
		Code:      a.Code,
		ValueType: a.ValueType,
		Options:   opts,
		CreatedAt: a.CreatedAt,
		UpdatedAt: a.UpdatedAt,
	}
}

// ToAttributeResponses maps a slice of domain.Attribute entities to AttributeResponse DTOs.
func ToAttributeResponses(items []*domain.Attribute) []*AttributeResponse {
	out := make([]*AttributeResponse, len(items))
	for i, item := range items {
		out[i] = ToAttributeResponse(item)
	}
	return out
}
