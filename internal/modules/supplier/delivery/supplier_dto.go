package delivery

// CreateSupplierRequest defines HTTP payload to create a supplier.
type CreateSupplierRequest struct {
	ID          string  `json:"id" validate:"omitempty,uuid4"`
	Name        string  `json:"name" validate:"required,min=2,max=255"`
	ContactName *string `json:"contact_name" validate:"omitempty,max=255"`
	Phone       *string `json:"phone" validate:"omitempty,max=50"`
	Email       *string `json:"email" validate:"omitempty,email,max=100"`
	Address     *string `json:"address" validate:"omitempty,max=1000"`
	Sequence    *int    `json:"sequence" validate:"omitempty,min=1"`
}

// UpdateSupplierRequest defines HTTP payload to update a supplier.
type UpdateSupplierRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=2,max=255"`
	ContactName *string `json:"contact_name" validate:"omitempty,max=255"`
	Phone       *string `json:"phone" validate:"omitempty,max=50"`
	Email       *string `json:"email" validate:"omitempty,email,max=100"`
	Address     *string `json:"address" validate:"omitempty,max=1000"`
	Sequence    *int    `json:"sequence" validate:"omitempty,min=1"`
}

// SetSupplierSequenceRequest defines HTTP payload to move a supplier to a target sequence (auto-shifting others).
type SetSupplierSequenceRequest struct {
	Sequence int `json:"sequence" validate:"min=1"`
}

// ReorderSupplierItemRequest represents a single supplier sequence pair.
type ReorderSupplierItemRequest struct {
	ID       string `json:"id" validate:"required,uuid4"`
	Sequence int    `json:"sequence" validate:"min=1"`
}

// ReorderSuppliersRequest defines HTTP payload to bulk-update supplier sequence order.
type ReorderSuppliersRequest struct {
	Items []ReorderSupplierItemRequest `json:"items" validate:"required,min=1,dive"`
}
