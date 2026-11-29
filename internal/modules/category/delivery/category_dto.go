package delivery

// CreateCategoryRequest defines HTTP payload to create a product category.
type CreateCategoryRequest struct {
	ID            string  `json:"id" validate:"omitempty,uuid4"`
	Name          string  `json:"name" validate:"required,min=2,max=255"`
	Sequence      *int    `json:"sequence" validate:"omitempty,min=1"`
	SPKCategoryID *string `json:"spk_category_id" validate:"omitempty,uuid4"`
	IsProduction  *bool   `json:"is_production"`
}

// UpdateCategoryRequest defines HTTP payload to update a product category.
type UpdateCategoryRequest struct {
	Name          *string `json:"name" validate:"omitempty,min=2,max=255"`
	Sequence      *int    `json:"sequence" validate:"omitempty,min=1"`
	SPKCategoryID *string `json:"spk_category_id" validate:"omitempty,uuid4"`
	IsProduction  *bool   `json:"is_production"`
}

// SetSPKCategoryRequest defines HTTP payload to set or clear spk_category_id.
type SetSPKCategoryRequest struct {
	SPKCategoryID *string `json:"spk_category_id" validate:"omitempty,uuid4"`
}

// SetCategorySequenceRequest defines HTTP payload to move a category to a target sequence (auto-shifting others).
type SetCategorySequenceRequest struct {
	Sequence int `json:"sequence" validate:"min=1"`
}

// ReorderItemRequest represents a single category sequence pair.
type ReorderItemRequest struct {
	ID       string `json:"id" validate:"required,uuid4"`
	Sequence int    `json:"sequence" validate:"min=1"`
}

// ReorderCategoriesRequest defines HTTP payload to bulk-update category sequence order.
type ReorderCategoriesRequest struct {
	Items []ReorderItemRequest `json:"items" validate:"required,min=1,dive"`
}
