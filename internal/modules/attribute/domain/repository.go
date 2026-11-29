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
