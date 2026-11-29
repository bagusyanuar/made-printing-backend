package infrastructure

import (
	"context"
	"errors"

	catdomain "github.com/bagusyanuar/made-printing-backend/internal/modules/category/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/expensecategory/domain"
)

type productCategoryReaderAdapter struct {
	repo catdomain.CategoryRepository
}

// NewProductCategoryReaderAdapter adapts category repository for expensecategory domain reads.
func NewProductCategoryReaderAdapter(repo catdomain.CategoryRepository) domain.ProductCategoryReader {
	return &productCategoryReaderAdapter{repo: repo}
}

func (a *productCategoryReaderAdapter) Exists(ctx context.Context, id string) (bool, error) {
	_, err := a.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, catdomain.ErrCategoryNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (a *productCategoryReaderAdapter) GetByIDs(ctx context.Context, ids []string) (map[string]domain.ProductCategorySummary, error) {
	items, err := a.repo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string]domain.ProductCategorySummary, len(items))
	for _, item := range items {
		out[item.ID] = domain.ProductCategorySummary{
			ID:   item.ID,
			Name: item.Name,
		}
	}
	return out, nil
}
