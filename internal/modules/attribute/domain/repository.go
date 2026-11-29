package domain

import "context"

// AttributeRepository defines persistence contracts for attributes and their options.
type AttributeRepository interface {
	List(ctx context.Context, filter AttributeFilter, page PageQuery) ([]*Attribute, int64, error)
	GetLookup(ctx context.Context, filter AttributeFilter, page PageQuery) ([]*AttributeLookup, int64, error)
	GetByID(ctx context.Context, id string) (*Attribute, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Attribute, error)
	GetByCode(ctx context.Context, code string) (*Attribute, error)
	Create(ctx context.Context, attr *Attribute) error
	Update(ctx context.Context, attr *Attribute) error
	ReplaceOptions(ctx context.Context, attributeID string, options []AttributeOption) error
	Delete(ctx context.Context, id string) error
}

// OptionSyncHook notifies product catalog when attribute options are renamed or removed.
type OptionSyncHook interface {
	FindActiveProductsByOptionIDs(ctx context.Context, optionIDs []string) ([]AffectedProductRef, error)
	CascadeSoftDeleteByOptionIDs(ctx context.Context, optionIDs []string) error
	SyncOptionValues(ctx context.Context, optionValues map[string]string) error
}
