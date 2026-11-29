package usecase

import (
	"context"
	"log/slog"
	"strings"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/expensecategory/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

// ExpenseCategoryUsecase defines application business rules for expense categories.
type ExpenseCategoryUsecase interface {
	List(ctx context.Context, filter domain.ExpenseCategoryFilter, page domain.PageQuery) ([]*ExpenseCategoryResponse, int64, error)
	GetLookup(ctx context.Context, filter domain.ExpenseCategoryFilter, page domain.PageQuery) ([]*domain.ExpenseCategoryLookup, int64, error)
	GetByID(ctx context.Context, id string) (*ExpenseCategoryResponse, error)
	Create(ctx context.Context, input CreateExpenseCategoryInput) (*ExpenseCategoryResponse, error)
	Update(ctx context.Context, id string, input UpdateExpenseCategoryInput) (*ExpenseCategoryResponse, error)
	Delete(ctx context.Context, id string) error
	SetSequence(ctx context.Context, id string, sequence int) (*ExpenseCategoryResponse, error)
	Reorder(ctx context.Context, items []domain.ReorderItem) error
}

type expenseCategoryUsecase struct {
	repo              domain.ExpenseCategoryRepository
	productCatReader  domain.ProductCategoryReader
	txManager         trx.Manager
	log               *slog.Logger
}

// NewExpenseCategoryUsecase constructs an ExpenseCategoryUsecase.
func NewExpenseCategoryUsecase(
	repo domain.ExpenseCategoryRepository,
	productCatReader domain.ProductCategoryReader,
	txManager trx.Manager,
	log *slog.Logger,
) ExpenseCategoryUsecase {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &expenseCategoryUsecase{
		repo:             repo,
		productCatReader: productCatReader,
		txManager:        txManager,
		log:              log,
	}
}

func (u *expenseCategoryUsecase) List(ctx context.Context, filter domain.ExpenseCategoryFilter, page domain.PageQuery) ([]*ExpenseCategoryResponse, int64, error) {
	items, total, err := u.repo.List(ctx, filter, page)
	if err != nil {
		return nil, 0, err
	}
	summaries, err := u.loadProductCategories(ctx, items)
	if err != nil {
		return nil, 0, err
	}
	out := make([]*ExpenseCategoryResponse, len(items))
	for i, item := range items {
		out[i] = ToExpenseCategoryResponse(item, summaries)
	}
	return out, total, nil
}

func (u *expenseCategoryUsecase) GetLookup(ctx context.Context, filter domain.ExpenseCategoryFilter, page domain.PageQuery) ([]*domain.ExpenseCategoryLookup, int64, error) {
	return u.repo.GetLookup(ctx, filter, page)
}

func (u *expenseCategoryUsecase) GetByID(ctx context.Context, id string) (*ExpenseCategoryResponse, error) {
	item, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	summaries, err := u.loadProductCategories(ctx, []*domain.ExpenseCategory{item})
	if err != nil {
		return nil, err
	}
	return ToExpenseCategoryResponse(item, summaries), nil
}

func (u *expenseCategoryUsecase) Create(ctx context.Context, input CreateExpenseCategoryInput) (*ExpenseCategoryResponse, error) {
	group := strings.ToUpper(strings.TrimSpace(input.Group))
	if !domain.IsValidGroup(group) {
		return nil, domain.ErrInvalidGroup
	}

	prodCatID := normalizeProductCategoryID(group, input.ProductCategoryID)
	if prodCatID != nil && u.productCatReader != nil {
		exists, err := u.productCatReader.Exists(ctx, *prodCatID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, domain.ErrProductCategoryNotFound
		}
	}

	ec := domain.NewExpenseCategory(input.ID, input.Name, group, prodCatID, 0)

	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if err := u.repo.AcquireSequenceLock(txCtx); err != nil {
			return err
		}
		maxSeq, err := u.repo.GetMaxSequence(txCtx)
		if err != nil {
			return err
		}
		seq := maxSeq + 1
		if input.Sequence != nil && *input.Sequence > 0 {
			if *input.Sequence <= maxSeq {
				if err := u.repo.ShiftSequence(txCtx, ec.ID, maxSeq+1, *input.Sequence); err != nil {
					return err
				}
			}
			seq = *input.Sequence
		}
		ec.Sequence = seq
		return u.repo.Create(txCtx, ec)
	}); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "expense category created", slog.String("expense_category_id", ec.ID), slog.String("group", ec.Group))
	return u.GetByID(ctx, ec.ID)
}

func (u *expenseCategoryUsecase) Update(ctx context.Context, id string, input UpdateExpenseCategoryInput) (*ExpenseCategoryResponse, error) {
	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if input.Sequence != nil {
			if err := u.repo.AcquireSequenceLock(txCtx); err != nil {
				return err
			}
		}

		ec, err := u.repo.GetByID(txCtx, id)
		if err != nil {
			return err
		}

		if input.Name != nil {
			ec.Name = strings.TrimSpace(*input.Name)
		}
		if input.Group != nil {
			group := strings.ToUpper(strings.TrimSpace(*input.Group))
			if !domain.IsValidGroup(group) {
				return domain.ErrInvalidGroup
			}
			ec.Group = group
		}

		if input.ClearProdCategory {
			ec.ProductCategoryID = nil
		} else if input.ProductCategoryID != nil {
			ec.ProductCategoryID = input.ProductCategoryID
		}

		ec.ProductCategoryID = normalizeProductCategoryID(ec.Group, ec.ProductCategoryID)
		if ec.ProductCategoryID != nil && u.productCatReader != nil {
			exists, err := u.productCatReader.Exists(txCtx, *ec.ProductCategoryID)
			if err != nil {
				return err
			}
			if !exists {
				return domain.ErrProductCategoryNotFound
			}
		}

		if input.Sequence != nil {
			if *input.Sequence < 1 {
				return domain.ErrInvalidSequence
			}
			maxSeq, err := u.repo.GetMaxSequence(txCtx)
			if err != nil {
				return err
			}
			newSeq := *input.Sequence
			if newSeq > maxSeq {
				newSeq = maxSeq
			}
			if newSeq != ec.Sequence {
				if err := u.repo.ShiftSequence(txCtx, ec.ID, ec.Sequence, newSeq); err != nil {
					return err
				}
				ec.Sequence = newSeq
			}
		}

		return u.repo.Update(txCtx, ec)
	}); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "expense category updated", slog.String("expense_category_id", id))
	return u.GetByID(ctx, id)
}

func (u *expenseCategoryUsecase) Delete(ctx context.Context, id string) error {
	if _, err := u.repo.GetByID(ctx, id); err != nil {
		return err
	}
	if err := u.runTx(ctx, func(txCtx context.Context) error {
		return u.repo.Delete(txCtx, id)
	}); err != nil {
		return err
	}
	u.log.InfoContext(ctx, "expense category deleted", slog.String("expense_category_id", id))
	return nil
}

func (u *expenseCategoryUsecase) SetSequence(ctx context.Context, id string, sequence int) (*ExpenseCategoryResponse, error) {
	if sequence < 1 {
		return nil, domain.ErrInvalidSequence
	}

	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if err := u.repo.AcquireSequenceLock(txCtx); err != nil {
			return err
		}
		ec, err := u.repo.GetByID(txCtx, id)
		if err != nil {
			return err
		}
		maxSeq, err := u.repo.GetMaxSequence(txCtx)
		if err != nil {
			return err
		}
		newSeq := sequence
		if newSeq > maxSeq {
			newSeq = maxSeq
		}
		if newSeq == ec.Sequence {
			return nil
		}
		if err := u.repo.ShiftSequence(txCtx, ec.ID, ec.Sequence, newSeq); err != nil {
			return err
		}
		ec.Sequence = newSeq
		return u.repo.Update(txCtx, ec)
	}); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "expense category sequence updated", slog.String("expense_category_id", id), slog.Int("sequence", sequence))
	return u.GetByID(ctx, id)
}

func (u *expenseCategoryUsecase) Reorder(ctx context.Context, items []domain.ReorderItem) error {
	if len(items) == 0 {
		return domain.ErrInvalidSequence
	}
	for _, item := range items {
		if item.Sequence < 1 {
			return domain.ErrInvalidSequence
		}
	}
	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if err := u.repo.AcquireSequenceLock(txCtx); err != nil {
			return err
		}
		return u.repo.Reorder(txCtx, items)
	}); err != nil {
		return err
	}
	u.log.InfoContext(ctx, "expense categories reordered", slog.Int("count", len(items)))
	return nil
}

func normalizeProductCategoryID(group string, id *string) *string {
	if group != domain.GroupProduction || id == nil || strings.TrimSpace(*id) == "" {
		return nil
	}
	v := strings.TrimSpace(*id)
	return &v
}

func (u *expenseCategoryUsecase) loadProductCategories(ctx context.Context, items []*domain.ExpenseCategory) (map[string]domain.ProductCategorySummary, error) {
	if u.productCatReader == nil {
		return map[string]domain.ProductCategorySummary{}, nil
	}
	seen := make(map[string]struct{}, len(items))
	ids := make([]string, 0, len(items))
	for _, item := range items {
		if item.ProductCategoryID != nil && *item.ProductCategoryID != "" {
			if _, ok := seen[*item.ProductCategoryID]; !ok {
				seen[*item.ProductCategoryID] = struct{}{}
				ids = append(ids, *item.ProductCategoryID)
			}
		}
	}
	if len(ids) == 0 {
		return map[string]domain.ProductCategorySummary{}, nil
	}
	return u.productCatReader.GetByIDs(ctx, ids)
}

func (u *expenseCategoryUsecase) runTx(ctx context.Context, fn func(context.Context) error) error {
	if u.txManager == nil {
		return fn(ctx)
	}
	return u.txManager.Execute(ctx, fn)
}
