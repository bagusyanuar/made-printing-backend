package delivery

// AttributeOptionRequest represents an option payload when creating/updating an attribute.
type AttributeOptionRequest struct {
	ID    string `json:"id" validate:"omitempty,uuid4"`
	Value string `json:"value" validate:"required,min=1,max=255"`
}

// CreateAttributeRequest defines HTTP payload to create an attribute and optional options.
type CreateAttributeRequest struct {
	ID        string                   `json:"id" validate:"omitempty,uuid4"`
	Name      string                   `json:"name" validate:"required,min=2,max=255"`
	Code      string                   `json:"code" validate:"required,min=2,max=100"`
	ValueType string                   `json:"value_type" validate:"required,oneof=text number boolean options"`
	Options   []AttributeOptionRequest `json:"options" validate:"omitempty,dive"`
}

// UpdateAttributeRequest defines HTTP payload to update an attribute and replace its options.
type UpdateAttributeRequest struct {
	Name      *string                  `json:"name" validate:"omitempty,min=2,max=255"`
	Code      *string                  `json:"code" validate:"omitempty,min=2,max=100"`
	ValueType *string                  `json:"value_type" validate:"omitempty,oneof=text number boolean options"`
	Options   []AttributeOptionRequest `json:"options" validate:"omitempty,dive"`
}
