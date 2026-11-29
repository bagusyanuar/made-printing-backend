package domain

import (
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bagusyanuar/made-printing-backend/pkg/money"
)

const (
	UOMPcs   = "pcs"
	UOMM2    = "m2"
	UOMMLari = "m_lari"
	UOMBox   = "box"
)

// ValidUOMs lists all supported product units of measure.
var ValidUOMs = []string{UOMPcs, UOMM2, UOMMLari, UOMBox}

// IsValidUOM reports whether uom is a supported unit of measure.
func IsValidUOM(uom string) bool {
	return slices.Contains(ValidUOMs, strings.ToLower(strings.TrimSpace(uom)))
}

// Product represents a catalog product entity.
type Product struct {
	ID         string
	CategoryID string
	Name       string
	SKU        string
	UOM        string
	BasePrice  money.Money
	Sequence   int
	Variants   []ProductVariant
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  *time.Time
}

// ProductVariant represents a sellable variant of a product.
type ProductVariant struct {
	ID             string
	ProductID      string
	VariantName    string
	AdditionalCost money.Money
	IsDefault      bool
	Attributes     []ProductAttributeValue
	PriceTiers     []PriceTier
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

// ProductAttributeValue represents a variant attribute assignment.
type ProductAttributeValue struct {
	ID                string
	ProductVariantID  string
	AttributeID       string
	AttributeOptionID *string
	Value             string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// PriceTier represents quantity-based pricing per customer level for a variant.
type PriceTier struct {
	ID               string
	ProductVariantID string
	CustomerLevelID  string
	MinQty           int
	MaxQty           *int
	PricePerUnit     money.Money
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// NewProduct constructs a normalized Product entity, generating a UUID if id is empty.
func NewProduct(id, categoryID, name, sku, uom string, basePrice money.Money, sequence int) *Product {
	if strings.TrimSpace(id) == "" {
		id = uuid.NewString()
	}
	return &Product{
		ID:         strings.TrimSpace(id),
		CategoryID: strings.TrimSpace(categoryID),
		Name:       strings.TrimSpace(name),
		SKU:        strings.TrimSpace(sku),
		UOM:        strings.ToLower(strings.TrimSpace(uom)),
		BasePrice:  basePrice,
		Sequence:   sequence,
	}
}

// NewProductVariant constructs a normalized ProductVariant entity, generating a UUID if id is empty.
func NewProductVariant(id, productID, variantName string, additionalCost money.Money, isDefault bool) *ProductVariant {
	if strings.TrimSpace(id) == "" {
		id = uuid.NewString()
	}
	return &ProductVariant{
		ID:             strings.TrimSpace(id),
		ProductID:      strings.TrimSpace(productID),
		VariantName:    strings.TrimSpace(variantName),
		AdditionalCost: additionalCost,
		IsDefault:      isDefault,
	}
}

// NewProductAttributeValue constructs a normalized ProductAttributeValue entity.
func NewProductAttributeValue(id, variantID, attributeID string, optionID *string, value string) *ProductAttributeValue {
	if strings.TrimSpace(id) == "" {
		id = uuid.NewString()
	}
	var cleanOptID *string
	if optionID != nil && strings.TrimSpace(*optionID) != "" {
		v := strings.TrimSpace(*optionID)
		cleanOptID = &v
	}
	return &ProductAttributeValue{
		ID:                strings.TrimSpace(id),
		ProductVariantID:  strings.TrimSpace(variantID),
		AttributeID:       strings.TrimSpace(attributeID),
		AttributeOptionID: cleanOptID,
		Value:             strings.TrimSpace(value),
	}
}

// NewPriceTier constructs a normalized PriceTier entity.
func NewPriceTier(id, variantID, customerLevelID string, minQty int, maxQty *int, pricePerUnit money.Money) *PriceTier {
	if strings.TrimSpace(id) == "" {
		id = uuid.NewString()
	}
	return &PriceTier{
		ID:               strings.TrimSpace(id),
		ProductVariantID: strings.TrimSpace(variantID),
		CustomerLevelID:  strings.TrimSpace(customerLevelID),
		MinQty:           minQty,
		MaxQty:           maxQty,
		PricePerUnit:     pricePerUnit,
	}
}

// ProductFilter carries optional list/lookup filters.
type ProductFilter struct {
	CategoryID   *string
	IsProduction *bool
	Search       *string
}

// PageQuery carries database-agnostic pagination parameters.
type PageQuery struct {
	Page    int
	PerPage int
	Offset  int
}

// ReorderItem carries a product ID and its target sequence.
type ReorderItem struct {
	ID       string
	Sequence int
}

// ProductLookupAttribute represents a lightweight attribute value in POS/order lookups.
type ProductLookupAttribute struct {
	AttributeID       string  `json:"attribute_id"`
	AttributeOptionID *string `json:"attribute_option_id,omitempty"`
	Value             string  `json:"value"`
}

// ProductLookupVariant represents a lightweight variant in POS/order lookups.
type ProductLookupVariant struct {
	ID             string                   `json:"id"`
	VariantName    string                   `json:"variant_name"`
	AdditionalCost int64                    `json:"additional_cost"`
	IsDefault      bool                     `json:"is_default"`
	Attributes     []ProductLookupAttribute `json:"attributes"`
}

// ProductLookup represents a lightweight product entry for POS/order comboboxes.
type ProductLookup struct {
	ID         string                 `json:"id"`
	CategoryID string                 `json:"category_id"`
	Name       string                 `json:"name"`
	SKU        string                 `json:"sku"`
	UOM        string                 `json:"uom"`
	Sequence   int                    `json:"sequence"`
	Variants   []ProductLookupVariant `json:"variants"`
}

// CheckPriceResult carries the computed unit price for a variant, customer level, and quantity.
type CheckPriceResult struct {
	ProductVariantID string
	CustomerLevelID  string
	Qty              int
	TierPrice        money.Money
	AdditionalCost   money.Money
	UnitPrice        money.Money
}

// AffectedProductRef identifies a product/variant referencing an attribute option.
type AffectedProductRef struct {
	OptionID    string `json:"option_id"`
	ProductID   string `json:"product_id"`
	ProductName string `json:"product_name"`
	VariantID   string `json:"variant_id"`
	VariantName string `json:"variant_name"`
}

// CategorySummary carries minimal category metadata resolved across module boundaries.
type CategorySummary struct {
	ID   string
	Name string
}

// AttributeOptionSummary carries minimal attribute option metadata.
type AttributeOptionSummary struct {
	ID    string
	Value string
}

// AttributeSummary carries minimal attribute metadata resolved across module boundaries.
type AttributeSummary struct {
	ID        string
	Name      string
	Code      string
	ValueType string
	Options   map[string]AttributeOptionSummary
}

// CustomerLevelSummary carries minimal customer level metadata resolved across module boundaries.
type CustomerLevelSummary struct {
	ID   string
	Name string
}
