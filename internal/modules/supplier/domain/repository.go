package domain

import "context"

// SupplierRepository defines persistence contracts for suppliers.
type SupplierRepository interface {
	List(ctx context.Context, filter SupplierFilter, page PageQuery) ([]*Supplier, int64, error)
	GetLookup(ctx context.Context, filter SupplierFilter, page PageQuery) ([]*SupplierLookup, int64, error)
	GetByID(ctx context.Context, id string) (*Supplier, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Supplier, error)
	Create(ctx context.Context, supplier *Supplier) error
	Update(ctx context.Context, supplier *Supplier) error
	AcquireSequenceLock(ctx context.Context) error
	GetMaxSequence(ctx context.Context) (int, error)
	ShiftSequence(ctx context.Context, id string, oldSeq, newSeq int) error
	ShiftAfterDelete(ctx context.Context, deletedSeq int) error
	BulkUpdateSequence(ctx context.Context, items []ReorderItem) error
	Delete(ctx context.Context, id string) error
}
