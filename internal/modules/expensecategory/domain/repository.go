package domain

import "context"

// ExpenseCategoryRepository defines persistence contracts for expense categories.
type ExpenseCategoryRepository interface {
	List(ctx context.Context, filter ExpenseCategoryFilter, page PageQuery) ([]*ExpenseCategory, int64, error)
	GetLookup(ctx context.Context, filter ExpenseCategoryFilter, page PageQuery) ([]*ExpenseCategoryLookup, int64, error)
	GetByID(ctx context.Context, id string) (*ExpenseCategory, error)
	GetByIDs(ctx context.Context, ids []string) ([]*ExpenseCategory, error)
	Create(ctx context.Context, ec *ExpenseCategory) error
	Update(ctx context.Context, ec *ExpenseCategory) error
	Delete(ctx context.Context, id string) error

	AcquireSequenceLock(ctx context.Context) error
	GetMaxSequence(ctx context.Context) (int, error)
	ShiftSequence(ctx context.Context, id string, oldSeq, newSeq int) error
	Reorder(ctx context.Context, items []ReorderItem) error
}

// ProductCategoryReader resolves product category existence and names across module boundaries.
type ProductCategoryReader interface {
	Exists(ctx context.Context, id string) (bool, error)
	GetByIDs(ctx context.Context, ids []string) (map[string]ProductCategorySummary, error)
}
