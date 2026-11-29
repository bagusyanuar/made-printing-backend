package domain

import "errors"

var (
	ErrProductNotFound            = errors.New("product not found")
	ErrProductSKUAlreadyExists    = errors.New("product sku already exists")
	ErrInvalidUOM                 = errors.New("invalid product uom")
	ErrCategoryNotFound           = errors.New("category not found")
	ErrVariantNotFound            = errors.New("product variant not found")
	ErrAtLeastOneVariantRequired  = errors.New("product must have at least one variant")
	ErrMultipleDefaultVariants    = errors.New("product can only have one default variant")
	ErrInvalidAttribute           = errors.New("attribute not found")
	ErrInvalidAttributeOption     = errors.New("attribute option not found for attribute")
	ErrAttributeValueRequired     = errors.New("attribute value is required")
	ErrCustomerLevelNotFound      = errors.New("customer level not found")
	ErrInvalidPriceTierRange      = errors.New("invalid price tier qty range")
	ErrPriceTierOverlap           = errors.New("price tier qty range overlaps with another tier")
	ErrPriceTierNotFound          = errors.New("matching price tier not found")
	ErrInvalidSequence            = errors.New("invalid product sequence")
	ErrInvalidPriceAmount         = errors.New("price amount cannot be negative")
)
