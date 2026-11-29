package usecase

import (
	"context"
	"log/slog"
	"strings"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/supplier/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

// SupplierUsecase defines application business rules for suppliers.
type SupplierUsecase interface {
	List(ctx context.Context, filter domain.SupplierFilter, page domain.PageQuery) ([]*SupplierResponse, int64, error)
	GetLookup(ctx context.Context, filter domain.SupplierFilter, page domain.PageQuery) ([]*domain.SupplierLookup, int64, error)
	GetByID(ctx context.Context, id string) (*SupplierResponse, error)
	Create(ctx context.Context, input CreateSupplierInput) (*SupplierResponse, error)
	Update(ctx context.Context, id string, input UpdateSupplierInput) (*SupplierResponse, error)
	SetSequence(ctx context.Context, id string, sequence int) (*SupplierResponse, error)
	Reorder(ctx context.Context, items []domain.ReorderItem) error
	Delete(ctx context.Context, id string) error
}

type supplierUsecase struct {
	repo      domain.SupplierRepository
	txManager trx.Manager
	log       *slog.Logger
}

// NewSupplierUsecase constructs a SupplierUsecase.
func NewSupplierUsecase(repo domain.SupplierRepository, txManager trx.Manager, log *slog.Logger) SupplierUsecase {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &supplierUsecase{
		repo:      repo,
		txManager: txManager,
		log:       log,
	}
}

func (u *supplierUsecase) List(ctx context.Context, filter domain.SupplierFilter, page domain.PageQuery) ([]*SupplierResponse, int64, error) {
	items, total, err := u.repo.List(ctx, filter, page)
	if err != nil {
		return nil, 0, err
	}
	return ToSupplierResponses(items), total, nil
}

func (u *supplierUsecase) GetLookup(ctx context.Context, filter domain.SupplierFilter, page domain.PageQuery) ([]*domain.SupplierLookup, int64, error) {
	return u.repo.GetLookup(ctx, filter, page)
}

func (u *supplierUsecase) GetByID(ctx context.Context, id string) (*SupplierResponse, error) {
	item, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return ToSupplierResponse(item), nil
}

func (u *supplierUsecase) Create(ctx context.Context, input CreateSupplierInput) (*SupplierResponse, error) {
	sup := domain.NewSupplier(
		input.ID,
		input.Name,
		normalizeOptionalStr(input.ContactName),
		normalizeOptionalStr(input.Phone),
		normalizeOptionalLower(input.Email),
		normalizeOptionalStr(input.Address),
		0,
	)

	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if err := u.repo.AcquireSequenceLock(txCtx); err != nil {
			return err
		}

		maxSeq, err := u.repo.GetMaxSequence(txCtx)
		if err != nil {
			return err
		}

		if input.Sequence == nil {
			sup.Sequence = maxSeq + 1
		} else {
			if *input.Sequence < 1 {
				return domain.ErrInvalidSequence
			}
			if *input.Sequence > maxSeq+1 {
				return domain.ErrSequenceOutOfBounds
			}
			sup.Sequence = *input.Sequence
			if sup.Sequence <= maxSeq {
				if err := u.repo.ShiftSequence(txCtx, sup.ID, maxSeq+1, sup.Sequence); err != nil {
					return err
				}
			}
		}

		return u.repo.Create(txCtx, sup)
	}); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "supplier created", slog.String("supplier_id", sup.ID), slog.String("name", sup.Name), slog.Int("sequence", sup.Sequence))
	return ToSupplierResponse(sup), nil
}

func (u *supplierUsecase) Update(ctx context.Context, id string, input UpdateSupplierInput) (*SupplierResponse, error) {
	var sup *domain.Supplier
	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if input.Sequence != nil {
			if err := u.repo.AcquireSequenceLock(txCtx); err != nil {
				return err
			}
		}

		var err error
		sup, err = u.repo.GetByID(txCtx, id)
		if err != nil {
			return err
		}

		oldSeq := sup.Sequence
		if input.Name != nil {
			sup.Name = strings.TrimSpace(*input.Name)
		}
		if input.ContactName != nil {
			sup.ContactName = normalizeOptionalStr(input.ContactName)
		}
		if input.Phone != nil {
			sup.Phone = normalizeOptionalStr(input.Phone)
		}
		if input.Email != nil {
			sup.Email = normalizeOptionalLower(input.Email)
		}
		if input.Address != nil {
			sup.Address = normalizeOptionalStr(input.Address)
		}
		if input.Sequence != nil {
			if *input.Sequence < 1 {
				return domain.ErrInvalidSequence
			}
			maxSeq, err := u.repo.GetMaxSequence(txCtx)
			if err != nil {
				return err
			}
			if *input.Sequence > maxSeq {
				return domain.ErrSequenceOutOfBounds
			}
			sup.Sequence = *input.Sequence
		}

		if sup.Sequence != oldSeq {
			if err := u.repo.ShiftSequence(txCtx, sup.ID, oldSeq, sup.Sequence); err != nil {
				return err
			}
		}
		return u.repo.Update(txCtx, sup)
	}); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "supplier updated", slog.String("supplier_id", sup.ID))
	return ToSupplierResponse(sup), nil
}

func (u *supplierUsecase) SetSequence(ctx context.Context, id string, sequence int) (*SupplierResponse, error) {
	if sequence < 1 {
		return nil, domain.ErrInvalidSequence
	}

	var sup *domain.Supplier
	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if err := u.repo.AcquireSequenceLock(txCtx); err != nil {
			return err
		}

		maxSeq, err := u.repo.GetMaxSequence(txCtx)
		if err != nil {
			return err
		}
		if sequence > maxSeq {
			return domain.ErrSequenceOutOfBounds
		}

		sup, err = u.repo.GetByID(txCtx, id)
		if err != nil {
			return err
		}

		if sequence == sup.Sequence {
			return nil
		}

		oldSeq := sup.Sequence
		sup.Sequence = sequence
		if err := u.repo.ShiftSequence(txCtx, sup.ID, oldSeq, sequence); err != nil {
			return err
		}
		return u.repo.Update(txCtx, sup)
	}); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "supplier sequence updated", slog.String("supplier_id", sup.ID), slog.Int("sequence", sup.Sequence))
	return ToSupplierResponse(sup), nil
}

func (u *supplierUsecase) Reorder(ctx context.Context, items []domain.ReorderItem) error {
	if len(items) == 0 {
		return nil
	}

	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if err := u.repo.AcquireSequenceLock(txCtx); err != nil {
			return err
		}
		return u.repo.BulkUpdateSequence(txCtx, items)
	}); err != nil {
		return err
	}

	u.log.InfoContext(ctx, "suppliers reordered", slog.Int("count", len(items)))
	return nil
}

func (u *supplierUsecase) Delete(ctx context.Context, id string) error {
	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if err := u.repo.AcquireSequenceLock(txCtx); err != nil {
			return err
		}

		sup, err := u.repo.GetByID(txCtx, id)
		if err != nil {
			return err
		}
		if err := u.repo.Delete(txCtx, id); err != nil {
			return err
		}
		return u.repo.ShiftAfterDelete(txCtx, sup.Sequence)
	}); err != nil {
		return err
	}

	u.log.InfoContext(ctx, "supplier deleted", slog.String("supplier_id", id))
	return nil
}

func (u *supplierUsecase) runTx(ctx context.Context, fn func(context.Context) error) error {
	if u.txManager == nil {
		return fn(ctx)
	}
	return u.txManager.Execute(ctx, fn)
}

func normalizeOptionalStr(raw *string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func normalizeOptionalLower(raw *string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.ToLower(strings.TrimSpace(*raw))
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
