package domain

import "context"

// CategoryRepository defines persistence contracts for product categories.
type CategoryRepository interface {
	List(ctx context.Context, filter CategoryFilter, page PageQuery) ([]*Category, int64, error)
	GetLookup(ctx context.Context, filter CategoryFilter, page PageQuery) ([]*CategoryLookup, int64, error)
	GetByID(ctx context.Context, id string) (*Category, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Category, error)
	Create(ctx context.Context, category *Category) error
	Update(ctx context.Context, category *Category) error
	UpdateSPKCategory(ctx context.Context, id string, spkCategoryID *string) error
	AcquireSequenceLock(ctx context.Context) error
	GetMaxSequence(ctx context.Context) (int, error)
	ShiftSequence(ctx context.Context, id string, oldSeq, newSeq int) error
	ShiftAfterDelete(ctx context.Context, deletedSeq int) error
	BulkUpdateSequence(ctx context.Context, items []ReorderItem) error
	Delete(ctx context.Context, id string) error
}
