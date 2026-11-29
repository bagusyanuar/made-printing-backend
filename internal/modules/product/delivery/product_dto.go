package delivery

// AttributeValueRequest carries a variant attribute assignment in HTTP payloads.
type AttributeValueRequest struct {
	ID                string  `json:"id" validate:"omitempty,uuid4"`
	AttributeID       string  `json:"attribute_id" validate:"required,uuid4"`
	AttributeOptionID *string `json:"attribute_option_id" validate:"omitempty,uuid4"`
	Value             string  `json:"value" validate:"omitempty,max=1000"`
}

// PriceTierRequest carries a quantity-based price tier in HTTP payloads.
type PriceTierRequest struct {
	ID              string `json:"id" validate:"omitempty,uuid4"`
	CustomerLevelID string `json:"customer_level_id" validate:"required,uuid4"`
	MinQty          int    `json:"min_qty" validate:"required,min=1"`
	MaxQty          *int   `json:"max_qty" validate:"omitempty,min=1"`
	PricePerUnit    int64  `json:"price_per_unit" validate:"min=0"`
}

// ProductVariantRequest carries variant fields when creating or updating a product.
type ProductVariantRequest struct {
	ID             string                  `json:"id" validate:"omitempty,uuid4"`
	VariantName    string                  `json:"variant_name" validate:"required,min=1,max=255"`
	AdditionalCost *int64                  `json:"additional_cost" validate:"omitempty,min=0"`
	IsDefault      bool                    `json:"is_default"`
	Attributes     []AttributeValueRequest `json:"attributes" validate:"omitempty,dive"`
	PriceTiers     []PriceTierRequest      `json:"price_tiers" validate:"omitempty,dive"`
}

// CreateProductRequest defines HTTP payload to create a product with variants and price tiers.
type CreateProductRequest struct {
	ID         string                  `json:"id" validate:"omitempty,uuid4"`
	CategoryID string                  `json:"category_id" validate:"required,uuid4"`
	Name       string                  `json:"name" validate:"required,min=2,max=255"`
	SKU        string                  `json:"sku" validate:"required,min=1,max=100"`
	UOM        string                  `json:"uom" validate:"required,oneof=pcs m2 m_lari box"`
	BasePrice  *int64                  `json:"base_price" validate:"omitempty,min=0"`
	Sequence   *int                    `json:"sequence" validate:"omitempty,min=1"`
	Variants   []ProductVariantRequest `json:"variants" validate:"required,min=1,dive"`
}

// UpdateProductRequest defines HTTP payload to update a product and optionally its variants.
type UpdateProductRequest struct {
	CategoryID *string                 `json:"category_id" validate:"omitempty,uuid4"`
	Name       *string                 `json:"name" validate:"omitempty,min=2,max=255"`
	SKU        *string                 `json:"sku" validate:"omitempty,min=1,max=100"`
	UOM        *string                 `json:"uom" validate:"omitempty,oneof=pcs m2 m_lari box"`
	BasePrice  *int64                  `json:"base_price" validate:"omitempty,min=0"`
	Sequence   *int                    `json:"sequence" validate:"omitempty,min=1"`
	Variants   []ProductVariantRequest `json:"variants" validate:"omitempty,dive"`
}

// SetProductSequenceRequest defines HTTP payload to move a product to a target sequence (auto-shifting others).
type SetProductSequenceRequest struct {
	Sequence int `json:"sequence" validate:"min=1"`
}

// ReorderProductItemRequest represents a single product sequence pair.
type ReorderProductItemRequest struct {
	ID       string `json:"id" validate:"required,uuid4"`
	Sequence int    `json:"sequence" validate:"min=1"`
}

// ReorderProductsRequest defines HTTP payload to bulk-update product sequence order.
type ReorderProductsRequest struct {
	Items []ReorderProductItemRequest `json:"items" validate:"required,min=1,dive"`
}
