package usecase

import (
	"context"
	"log/slog"
	"strings"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/category/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

// CategoryUsecase defines application business rules for product categories.
type CategoryUsecase interface {
	List(ctx context.Context, filter domain.CategoryFilter, page domain.PageQuery) ([]*CategoryResponse, int64, error)
	GetLookup(ctx context.Context, filter domain.CategoryFilter, page domain.PageQuery) ([]*domain.CategoryLookup, int64, error)
	GetByID(ctx context.Context, id string) (*CategoryResponse, error)
	Create(ctx context.Context, input CreateCategoryInput) (*CategoryResponse, error)
	Update(ctx context.Context, id string, input UpdateCategoryInput) (*CategoryResponse, error)
	SetSPKCategory(ctx context.Context, id string, spkCategoryID *string) (*CategoryResponse, error)
	SetSequence(ctx context.Context, id string, sequence int) (*CategoryResponse, error)
	Reorder(ctx context.Context, items []domain.ReorderItem) error
	Delete(ctx context.Context, id string) error
}

type categoryUsecase struct {
	repo      domain.CategoryRepository
	txManager trx.Manager
	log       *slog.Logger
}

// NewCategoryUsecase constructs a CategoryUsecase.
func NewCategoryUsecase(repo domain.CategoryRepository, txManager trx.Manager, log *slog.Logger) CategoryUsecase {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &categoryUsecase{
		repo:      repo,
		txManager: txManager,
		log:       log,
	}
}

func (u *categoryUsecase) List(ctx context.Context, filter domain.CategoryFilter, page domain.PageQuery) ([]*CategoryResponse, int64, error) {
	items, total, err := u.repo.List(ctx, filter, page)
	if err != nil {
		return nil, 0, err
	}
	return ToCategoryResponses(items), total, nil
}

func (u *categoryUsecase) GetLookup(ctx context.Context, filter domain.CategoryFilter, page domain.PageQuery) ([]*domain.CategoryLookup, int64, error) {
	return u.repo.GetLookup(ctx, filter, page)
}

func (u *categoryUsecase) GetByID(ctx context.Context, id string) (*CategoryResponse, error) {
	item, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return ToCategoryResponse(item), nil
}

func (u *categoryUsecase) Create(ctx context.Context, input CreateCategoryInput) (*CategoryResponse, error) {
	isProduction := true
	if input.IsProduction != nil {
		isProduction = *input.IsProduction
	}

	spkID := normalizeOptionalUUID(input.SPKCategoryID)
	cat := domain.NewCategory(input.ID, input.Name, 0, spkID, isProduction)

	if err := u.validateSPKReference(ctx, cat.ID, cat.SPKCategoryID); err != nil {
		return nil, err
	}

	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if err := u.repo.AcquireSequenceLock(txCtx); err != nil {
			return err
		}

		maxSeq, err := u.repo.GetMaxSequence(txCtx)
		if err != nil {
			return err
		}

		if input.Sequence == nil {
			cat.Sequence = maxSeq + 1
		} else {
			if *input.Sequence < 1 {
				return domain.ErrInvalidSequence
			}
			if *input.Sequence > maxSeq+1 {
				return domain.ErrSequenceOutOfBounds
			}
			cat.Sequence = *input.Sequence
			if cat.Sequence <= maxSeq {
				if err := u.repo.ShiftSequence(txCtx, cat.ID, maxSeq+1, cat.Sequence); err != nil {
					return err
				}
			}
		}

		return u.repo.Create(txCtx, cat)
	}); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "category created", slog.String("category_id", cat.ID), slog.String("name", cat.Name), slog.Int("sequence", cat.Sequence))
	return ToCategoryResponse(cat), nil
}

func (u *categoryUsecase) Update(ctx context.Context, id string, input UpdateCategoryInput) (*CategoryResponse, error) {
	var cat *domain.Category
	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if input.Sequence != nil {
			if err := u.repo.AcquireSequenceLock(txCtx); err != nil {
				return err
			}
		}

		var err error
		cat, err = u.repo.GetByID(txCtx, id)
		if err != nil {
			return err
		}

		oldSeq := cat.Sequence
		if input.Name != nil {
			cat.Name = strings.TrimSpace(*input.Name)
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
			cat.Sequence = *input.Sequence
		}
		if input.IsProduction != nil {
			cat.IsProduction = *input.IsProduction
		}
		if input.SPKCategoryID != nil {
			spkID := normalizeOptionalUUID(input.SPKCategoryID)
			if err := u.validateSPKReference(txCtx, cat.ID, spkID); err != nil {
				return err
			}
			cat.SPKCategoryID = spkID
		}

		if cat.Sequence != oldSeq {
			if err := u.repo.ShiftSequence(txCtx, cat.ID, oldSeq, cat.Sequence); err != nil {
				return err
			}
		}
		return u.repo.Update(txCtx, cat)
	}); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "category updated", slog.String("category_id", cat.ID))
	return ToCategoryResponse(cat), nil
}

func (u *categoryUsecase) SetSequence(ctx context.Context, id string, sequence int) (*CategoryResponse, error) {
	if sequence < 1 {
		return nil, domain.ErrInvalidSequence
	}

	var cat *domain.Category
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

		cat, err = u.repo.GetByID(txCtx, id)
		if err != nil {
			return err
		}

		if sequence == cat.Sequence {
			return nil
		}

		oldSeq := cat.Sequence
		cat.Sequence = sequence
		if err := u.repo.ShiftSequence(txCtx, cat.ID, oldSeq, sequence); err != nil {
			return err
		}
		return u.repo.Update(txCtx, cat)
	}); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "category sequence updated", slog.String("category_id", cat.ID), slog.Int("sequence", cat.Sequence))
	return ToCategoryResponse(cat), nil
}

func (u *categoryUsecase) SetSPKCategory(ctx context.Context, id string, spkCategoryID *string) (*CategoryResponse, error) {
	cat, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	spkID := normalizeOptionalUUID(spkCategoryID)
	if err := u.validateSPKReference(ctx, cat.ID, spkID); err != nil {
		return nil, err
	}

	if err := u.repo.UpdateSPKCategory(ctx, cat.ID, spkID); err != nil {
		return nil, err
	}
	cat.SPKCategoryID = spkID

	u.log.InfoContext(ctx, "category spk parent updated", slog.String("category_id", cat.ID))
	return ToCategoryResponse(cat), nil
}

func (u *categoryUsecase) Reorder(ctx context.Context, items []domain.ReorderItem) error {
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

	u.log.InfoContext(ctx, "categories reordered", slog.Int("count", len(items)))
	return nil
}

func (u *categoryUsecase) Delete(ctx context.Context, id string) error {
	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if err := u.repo.AcquireSequenceLock(txCtx); err != nil {
			return err
		}

		cat, err := u.repo.GetByID(txCtx, id)
		if err != nil {
			return err
		}
		if err := u.repo.Delete(txCtx, id); err != nil {
			return err
		}
		return u.repo.ShiftAfterDelete(txCtx, cat.Sequence)
	}); err != nil {
		return err
	}

	u.log.InfoContext(ctx, "category deleted", slog.String("category_id", id))
	return nil
}

func (u *categoryUsecase) validateSPKReference(ctx context.Context, selfID string, spkCategoryID *string) error {
	if spkCategoryID == nil {
		return nil
	}
	if *spkCategoryID == selfID {
		return domain.ErrSelfSPKCategory
	}
	if _, err := u.repo.GetByID(ctx, *spkCategoryID); err != nil {
		return domain.ErrInvalidSPKCategory
	}
	return nil
}

func (u *categoryUsecase) runTx(ctx context.Context, fn func(context.Context) error) error {
	if u.txManager == nil {
		return fn(ctx)
	}
	return u.txManager.Execute(ctx, fn)
}

func normalizeOptionalUUID(raw *string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
