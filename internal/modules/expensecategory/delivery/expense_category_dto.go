package delivery

// CreateExpenseCategoryRequest defines HTTP payload to create an expense category.
type CreateExpenseCategoryRequest struct {
	ID                string  `json:"id" validate:"omitempty,uuid4"`
	Name              string  `json:"name" validate:"required,min=2,max=255"`
	Group             string  `json:"group" validate:"required,oneof=PRODUCTION OPERATIONAL"`
	ProductCategoryID *string `json:"product_category_id" validate:"omitempty,uuid4"`
	Sequence          *int    `json:"sequence" validate:"omitempty,min=1"`
}

// UpdateExpenseCategoryRequest defines HTTP payload to update an expense category.
type UpdateExpenseCategoryRequest struct {
	Name              *string `json:"name" validate:"omitempty,min=2,max=255"`
	Group             *string `json:"group" validate:"omitempty,oneof=PRODUCTION OPERATIONAL"`
	ProductCategoryID *string `json:"product_category_id" validate:"omitempty,uuid4"`
	ClearProdCategory bool    `json:"clear_product_category"`
	Sequence          *int    `json:"sequence" validate:"omitempty,min=1"`
}

// SetExpenseCategorySequenceRequest defines HTTP payload to move an expense category to a target sequence.
type SetExpenseCategorySequenceRequest struct {
	Sequence int `json:"sequence" validate:"min=1"`
}

// ReorderExpenseCategoryItemRequest represents a single expense category sequence pair.
type ReorderExpenseCategoryItemRequest struct {
	ID       string `json:"id" validate:"required,uuid4"`
	Sequence int    `json:"sequence" validate:"min=1"`
}

// ReorderExpenseCategoriesRequest defines HTTP payload to bulk-update expense category sequence order.
type ReorderExpenseCategoriesRequest struct {
	Items []ReorderExpenseCategoryItemRequest `json:"items" validate:"required,min=1,dive"`
}
