package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/product/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/money"
)

// ProductModel is the GORM persistence model for products.
type ProductModel struct {
	ID                string         `gorm:"column:id;type:uuid;primaryKey"`
	CategoryID        string         `gorm:"column:category_id;type:uuid;not null"`
	Name              string         `gorm:"column:name;type:varchar(255);not null"`
	SKU               string         `gorm:"column:sku;type:varchar(100);not null"`
	UOM               string         `gorm:"column:uom;type:varchar(50);not null"`
	BasePrice         int64          `gorm:"column:base_price;type:bigint;not null;default:0"`
	BasePriceCurrency string         `gorm:"column:base_price_currency;type:varchar(3);not null;default:'IDR'"`
	Sequence          int            `gorm:"column:sequence;type:int;not null;default:0"`
	CreatedAt         time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt         time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt         gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (ProductModel) TableName() string {
	return "products"
}

// ToDomain maps ProductModel and its variants into a pure domain.Product.
func (m *ProductModel) ToDomain(variants []domain.ProductVariant) *domain.Product {
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}
	return &domain.Product{
		ID:         m.ID,
		CategoryID: m.CategoryID,
		Name:       m.Name,
		SKU:        m.SKU,
		UOM:        m.UOM,
		BasePrice:  money.MustNew(m.BasePrice, m.BasePriceCurrency),
		Sequence:   m.Sequence,
		Variants:   variants,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
		DeletedAt:  deletedAt,
	}
}

// FromProductDomain maps a domain.Product into a ProductModel.
func FromProductDomain(p *domain.Product) *ProductModel {
	return &ProductModel{
		ID:                p.ID,
		CategoryID:        p.CategoryID,
		Name:              p.Name,
		SKU:               p.SKU,
		UOM:               p.UOM,
		BasePrice:         p.BasePrice.Amount(),
		BasePriceCurrency: p.BasePrice.Currency(),
		Sequence:          p.Sequence,
	}
}

// ProductVariantModel is the GORM persistence model for product_variants.
type ProductVariantModel struct {
	ID                     string         `gorm:"column:id;type:uuid;primaryKey"`
	ProductID              string         `gorm:"column:product_id;type:uuid;not null"`
	VariantName            string         `gorm:"column:variant_name;type:varchar(255);not null"`
	AdditionalCost         int64          `gorm:"column:additional_cost;type:bigint;not null;default:0"`
	AdditionalCostCurrency string         `gorm:"column:additional_cost_currency;type:varchar(3);not null;default:'IDR'"`
	IsDefault              bool           `gorm:"column:is_default;type:boolean;not null;default:false"`
	CreatedAt              time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt              time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt              gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (ProductVariantModel) TableName() string {
	return "product_variants"
}

// ToDomain maps ProductVariantModel and its children into a pure domain.ProductVariant.
func (m *ProductVariantModel) ToDomain(attrs []domain.ProductAttributeValue, tiers []domain.PriceTier) domain.ProductVariant {
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}
	return domain.ProductVariant{
		ID:             m.ID,
		ProductID:      m.ProductID,
		VariantName:    m.VariantName,
		AdditionalCost: money.MustNew(m.AdditionalCost, m.AdditionalCostCurrency),
		IsDefault:      m.IsDefault,
		Attributes:     attrs,
		PriceTiers:     tiers,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
		DeletedAt:      deletedAt,
	}
}

// FromVariantDomain maps a domain.ProductVariant into a ProductVariantModel.
func FromVariantDomain(v *domain.ProductVariant) *ProductVariantModel {
	return &ProductVariantModel{
		ID:                     v.ID,
		ProductID:              v.ProductID,
		VariantName:            v.VariantName,
		AdditionalCost:         v.AdditionalCost.Amount(),
		AdditionalCostCurrency: v.AdditionalCost.Currency(),
		IsDefault:              v.IsDefault,
	}
}

// ProductAttributeValueModel is the GORM persistence model for product_attribute_values.
type ProductAttributeValueModel struct {
	ID                string         `gorm:"column:id;type:uuid;primaryKey"`
	ProductVariantID  string         `gorm:"column:product_variant_id;type:uuid;not null"`
	AttributeID       string         `gorm:"column:attribute_id;type:uuid;not null"`
	AttributeOptionID *string        `gorm:"column:attribute_option_id;type:uuid"`
	Value             string         `gorm:"column:value;type:text;not null"`
	CreatedAt         time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt         time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt         gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (ProductAttributeValueModel) TableName() string {
	return "product_attribute_values"
}

// ToDomain maps ProductAttributeValueModel into a pure domain.ProductAttributeValue.
func (m *ProductAttributeValueModel) ToDomain() domain.ProductAttributeValue {
	return domain.ProductAttributeValue{
		ID:                m.ID,
		ProductVariantID:  m.ProductVariantID,
		AttributeID:       m.AttributeID,
		AttributeOptionID: m.AttributeOptionID,
		Value:             m.Value,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
	}
}

// FromAttributeValueDomain maps a domain.ProductAttributeValue into a ProductAttributeValueModel.
func FromAttributeValueDomain(a *domain.ProductAttributeValue) *ProductAttributeValueModel {
	return &ProductAttributeValueModel{
		ID:                a.ID,
		ProductVariantID:  a.ProductVariantID,
		AttributeID:       a.AttributeID,
		AttributeOptionID: a.AttributeOptionID,
		Value:             a.Value,
	}
}

// PriceTierModel is the GORM persistence model for price_tiers.
type PriceTierModel struct {
	ID                   string         `gorm:"column:id;type:uuid;primaryKey"`
	ProductVariantID     string         `gorm:"column:product_variant_id;type:uuid;not null"`
	CustomerLevelID      string         `gorm:"column:customer_level_id;type:uuid;not null"`
	MinQty               int            `gorm:"column:min_qty;type:int;not null"`
	MaxQty               *int           `gorm:"column:max_qty;type:int"`
	PricePerUnit         int64          `gorm:"column:price_per_unit;type:bigint;not null;default:0"`
	PricePerUnitCurrency string         `gorm:"column:price_per_unit_currency;type:varchar(3);not null;default:'IDR'"`
	CreatedAt            time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt            time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt            gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (PriceTierModel) TableName() string {
	return "price_tiers"
}

// ToDomain maps PriceTierModel into a pure domain.PriceTier.
func (m *PriceTierModel) ToDomain() domain.PriceTier {
	return domain.PriceTier{
		ID:               m.ID,
		ProductVariantID: m.ProductVariantID,
		CustomerLevelID:  m.CustomerLevelID,
		MinQty:           m.MinQty,
		MaxQty:           m.MaxQty,
		PricePerUnit:     money.MustNew(m.PricePerUnit, m.PricePerUnitCurrency),
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
	}
}

// FromPriceTierDomain maps a domain.PriceTier into a PriceTierModel.
func FromPriceTierDomain(t *domain.PriceTier) *PriceTierModel {
	return &PriceTierModel{
		ID:                   t.ID,
		ProductVariantID:     t.ProductVariantID,
		CustomerLevelID:      t.CustomerLevelID,
		MinQty:               t.MinQty,
		MaxQty:               t.MaxQty,
		PricePerUnit:         t.PricePerUnit.Amount(),
		PricePerUnitCurrency: t.PricePerUnit.Currency(),
	}
}
