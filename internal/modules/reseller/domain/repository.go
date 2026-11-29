package domain

import "context"

// ResellerRepository defines persistence contracts for resellers and customer level references.
type ResellerRepository interface {
	List(ctx context.Context, filter ResellerFilter, page PageQuery) ([]*Reseller, int64, error)
	GetLookup(ctx context.Context, filter ResellerFilter, page PageQuery) ([]*ResellerLookup, int64, error)
	GetByID(ctx context.Context, id string) (*Reseller, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Reseller, error)
	GetByEmail(ctx context.Context, email string) (*Reseller, error)
	Create(ctx context.Context, reseller *Reseller) error
	Update(ctx context.Context, reseller *Reseller) error
	Delete(ctx context.Context, id string) error

	CustomerLevelExists(ctx context.Context, id string) (bool, error)
	GetCustomerLevelLookup(ctx context.Context, search *string, page PageQuery) ([]*CustomerLevelLookup, int64, error)
}
