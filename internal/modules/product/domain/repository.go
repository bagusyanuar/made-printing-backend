package domain

import "context"

// ProductRepository defines persistence contracts for products, variants, attributes, and price tiers.
type ProductRepository interface {
	List(ctx context.Context, filter ProductFilter, page PageQuery) ([]*Product, int64, error)
	GetLookup(ctx context.Context, filter ProductFilter, page PageQuery) ([]*ProductLookup, int64, error)
	GetByID(ctx context.Context, id string) (*Product, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Product, error)
	GetBySKU(ctx context.Context, sku string) (*Product, error)
	Create(ctx context.Context, product *Product) error
	Update(ctx context.Context, product *Product) error
	ReplaceVariants(ctx context.Context, productID string, variants []ProductVariant) error
	Delete(ctx context.Context, id string) error

	AcquireSequenceLock(ctx context.Context) error
	GetMaxSequence(ctx context.Context) (int, error)
	ShiftSequence(ctx context.Context, id string, oldSeq, newSeq int) error
	Reorder(ctx context.Context, items []ReorderItem) error

	GetVariantByID(ctx context.Context, productID, variantID string) (*ProductVariant, error)
	CreateVariant(ctx context.Context, variant *ProductVariant) error
	UpdateVariant(ctx context.Context, variant *ProductVariant) error
	DeleteVariant(ctx context.Context, productID, variantID string) error
	ClearDefaultVariants(ctx context.Context, productID, exceptVariantID string) error

	FindMatchingPriceTier(ctx context.Context, variantID, customerLevelID string, qty int) (*PriceTier, *ProductVariant, error)

	FindActiveProductsByOptionIDs(ctx context.Context, optionIDs []string) ([]AffectedProductRef, error)
	CascadeSoftDeleteByOptionIDs(ctx context.Context, optionIDs []string) error
	SyncAttributeOptionValues(ctx context.Context, optionValues map[string]string) error
}

// CategoryReader resolves category existence and names across module boundaries.
type CategoryReader interface {
	Exists(ctx context.Context, id string) (bool, error)
	GetByIDs(ctx context.Context, ids []string) (map[string]CategorySummary, error)
}

// AttributeReader resolves attributes and their options across module boundaries.
type AttributeReader interface {
	GetByIDs(ctx context.Context, ids []string) (map[string]AttributeSummary, error)
}

// CustomerLevelReader resolves customer levels across module boundaries.
type CustomerLevelReader interface {
	Exists(ctx context.Context, id string) (bool, error)
	GetByIDs(ctx context.Context, ids []string) (map[string]CustomerLevelSummary, error)
}
