package usecase

import (
	"time"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/product/domain"
)

// AttributeValueInput carries a variant attribute assignment.
type AttributeValueInput struct {
	ID                string
	AttributeID       string
	AttributeOptionID *string
	Value             string
}

// PriceTierInput carries a quantity-based price tier for a customer level.
type PriceTierInput struct {
	ID              string
	CustomerLevelID string
	MinQty          int
	MaxQty          *int
	PricePerUnit    int64
}

// VariantInput carries fields to create or update a product variant.
type VariantInput struct {
	ID             string
	VariantName    string
	AdditionalCost *int64
	IsDefault      bool
	Attributes     []AttributeValueInput
	PriceTiers     []PriceTierInput
}

// CreateProductInput carries validated fields to create a product with its variants and price tiers.
type CreateProductInput struct {
	ID         string
	CategoryID string
	Name       string
	SKU        string
	UOM        string
	BasePrice  *int64
	Sequence   *int
	Variants   []VariantInput
}

// UpdateProductInput carries fields to update an existing product and optionally replace its variants.
type UpdateProductInput struct {
	CategoryID *string
	Name       *string
	SKU        *string
	UOM        *string
	BasePrice  *int64
	Sequence   *int
	Variants   []VariantInput
}

// CheckPriceInput carries parameters to resolve unit price for a variant.
type CheckPriceInput struct {
	VariantID       string
	CustomerLevelID string
	Qty             int
}

// ProductAttributeValueResponse represents a variant attribute value in API responses.
type ProductAttributeValueResponse struct {
	ID                string  `json:"id"`
	AttributeID       string  `json:"attribute_id"`
	AttributeName     string  `json:"attribute_name,omitempty"`
	AttributeCode     string  `json:"attribute_code,omitempty"`
	ValueType         string  `json:"value_type,omitempty"`
	AttributeOptionID *string `json:"attribute_option_id"`
	Value             string  `json:"value"`
}

// PriceTierResponse represents a price tier in API responses.
type PriceTierResponse struct {
	ID                   string `json:"id"`
	CustomerLevelID      string `json:"customer_level_id"`
	CustomerLevelName    string `json:"customer_level_name,omitempty"`
	MinQty               int    `json:"min_qty"`
	MaxQty               *int   `json:"max_qty"`
	PricePerUnit         int64  `json:"price_per_unit"`
	PricePerUnitCurrency string `json:"price_per_unit_currency"`
}

// ProductVariantResponse represents a product variant in API responses.
type ProductVariantResponse struct {
	ID                     string                          `json:"id"`
	ProductID              string                          `json:"product_id"`
	VariantName            string                          `json:"variant_name"`
	AdditionalCost         int64                           `json:"additional_cost"`
	AdditionalCostCurrency string                          `json:"additional_cost_currency"`
	IsDefault              bool                            `json:"is_default"`
	Attributes             []ProductAttributeValueResponse `json:"attributes"`
	PriceTiers             []PriceTierResponse             `json:"price_tiers"`
	CreatedAt              time.Time                       `json:"created_at"`
	UpdatedAt              time.Time                       `json:"updated_at"`
}

// ProductResponse represents the administrative API view of a product.
type ProductResponse struct {
	ID                string                   `json:"id"`
	CategoryID        string                   `json:"category_id"`
	CategoryName      string                   `json:"category_name,omitempty"`
	Name              string                   `json:"name"`
	SKU               string                   `json:"sku"`
	UOM               string                   `json:"uom"`
	BasePrice         int64                    `json:"base_price"`
	BasePriceCurrency string                   `json:"base_price_currency"`
	Sequence          int                      `json:"sequence"`
	Variants          []ProductVariantResponse `json:"variants"`
	CreatedAt         time.Time                `json:"created_at"`
	UpdatedAt         time.Time                `json:"updated_at"`
}

// CheckPriceResponse represents the computed unit price breakdown.
type CheckPriceResponse struct {
	ProductVariantID string `json:"product_variant_id"`
	CustomerLevelID  string `json:"customer_level_id"`
	Qty              int    `json:"qty"`
	TierPrice        int64  `json:"tier_price"`
	AdditionalCost   int64  `json:"additional_cost"`
	UnitPrice        int64  `json:"unit_price"`
	Currency         string `json:"currency"`
}

// ToProductResponse maps a domain.Product and cross-module summaries into ProductResponse.
func ToProductResponse(
	p *domain.Product,
	categories map[string]domain.CategorySummary,
	attrs map[string]domain.AttributeSummary,
	levels map[string]domain.CustomerLevelSummary,
) *ProductResponse {
	if p == nil {
		return nil
	}
	baseCurrency := p.BasePrice.Currency()
	if baseCurrency == "" {
		baseCurrency = "IDR"
	}

	variants := make([]ProductVariantResponse, len(p.Variants))
	for i := range p.Variants {
		variants[i] = ToVariantResponse(&p.Variants[i], attrs, levels)
	}

	var categoryName string
	if cat, ok := categories[p.CategoryID]; ok {
		categoryName = cat.Name
	}

	return &ProductResponse{
		ID:                p.ID,
		CategoryID:        p.CategoryID,
		CategoryName:      categoryName,
		Name:              p.Name,
		SKU:               p.SKU,
		UOM:               p.UOM,
		BasePrice:         p.BasePrice.Amount(),
		BasePriceCurrency: baseCurrency,
		Sequence:          p.Sequence,
		Variants:          variants,
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
	}
}

// ToVariantResponse maps a domain.ProductVariant into ProductVariantResponse.
func ToVariantResponse(
	v *domain.ProductVariant,
	attrs map[string]domain.AttributeSummary,
	levels map[string]domain.CustomerLevelSummary,
) ProductVariantResponse {
	addCurrency := v.AdditionalCost.Currency()
	if addCurrency == "" {
		addCurrency = "IDR"
	}

	attrResponses := make([]ProductAttributeValueResponse, len(v.Attributes))
	for i, a := range v.Attributes {
		resp := ProductAttributeValueResponse{
			ID:                a.ID,
			AttributeID:       a.AttributeID,
			AttributeOptionID: a.AttributeOptionID,
			Value:             a.Value,
		}
		if summary, ok := attrs[a.AttributeID]; ok {
			resp.AttributeName = summary.Name
			resp.AttributeCode = summary.Code
			resp.ValueType = summary.ValueType
		}
		attrResponses[i] = resp
	}

	tierResponses := make([]PriceTierResponse, len(v.PriceTiers))
	for i, t := range v.PriceTiers {
		tierCurrency := t.PricePerUnit.Currency()
		if tierCurrency == "" {
			tierCurrency = "IDR"
		}
		resp := PriceTierResponse{
			ID:                   t.ID,
			CustomerLevelID:      t.CustomerLevelID,
			MinQty:               t.MinQty,
			MaxQty:               t.MaxQty,
			PricePerUnit:         t.PricePerUnit.Amount(),
			PricePerUnitCurrency: tierCurrency,
		}
		if lvl, ok := levels[t.CustomerLevelID]; ok {
			resp.CustomerLevelName = lvl.Name
		}
		tierResponses[i] = resp
	}

	return ProductVariantResponse{
		ID:                     v.ID,
		ProductID:              v.ProductID,
		VariantName:            v.VariantName,
		AdditionalCost:         v.AdditionalCost.Amount(),
		AdditionalCostCurrency: addCurrency,
		IsDefault:              v.IsDefault,
		Attributes:             attrResponses,
		PriceTiers:             tierResponses,
		CreatedAt:              v.CreatedAt,
		UpdatedAt:              v.UpdatedAt,
	}
}
