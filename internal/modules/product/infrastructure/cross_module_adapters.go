package infrastructure

import (
	"context"
	"errors"

	attrdomain "github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/domain"
	catdomain "github.com/bagusyanuar/made-printing-backend/internal/modules/category/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/product/domain"
	resellerdomain "github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/domain"
)

type categoryReaderAdapter struct {
	repo catdomain.CategoryRepository
}

// NewCategoryReaderAdapter adapts category repository for product domain reads.
func NewCategoryReaderAdapter(repo catdomain.CategoryRepository) domain.CategoryReader {
	return &categoryReaderAdapter{repo: repo}
}

func (a *categoryReaderAdapter) Exists(ctx context.Context, id string) (bool, error) {
	_, err := a.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, catdomain.ErrCategoryNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (a *categoryReaderAdapter) GetByIDs(ctx context.Context, ids []string) (map[string]domain.CategorySummary, error) {
	items, err := a.repo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string]domain.CategorySummary, len(items))
	for _, item := range items {
		out[item.ID] = domain.CategorySummary{
			ID:   item.ID,
			Name: item.Name,
		}
	}
	return out, nil
}

type attributeReaderAdapter struct {
	repo attrdomain.AttributeRepository
}

// NewAttributeReaderAdapter adapts attribute repository for product domain reads.
func NewAttributeReaderAdapter(repo attrdomain.AttributeRepository) domain.AttributeReader {
	return &attributeReaderAdapter{repo: repo}
}

func (a *attributeReaderAdapter) GetByIDs(ctx context.Context, ids []string) (map[string]domain.AttributeSummary, error) {
	items, err := a.repo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string]domain.AttributeSummary, len(items))
	for _, item := range items {
		opts := make(map[string]domain.AttributeOptionSummary, len(item.Options))
		for _, opt := range item.Options {
			opts[opt.ID] = domain.AttributeOptionSummary{
				ID:    opt.ID,
				Value: opt.Value,
			}
		}
		out[item.ID] = domain.AttributeSummary{
			ID:        item.ID,
			Name:      item.Name,
			Code:      item.Code,
			ValueType: item.ValueType,
			Options:   opts,
		}
	}
	return out, nil
}

type customerLevelReaderAdapter struct {
	repo resellerdomain.ResellerRepository
}

// NewCustomerLevelReaderAdapter adapts reseller/customer-level repository for product domain reads.
func NewCustomerLevelReaderAdapter(repo resellerdomain.ResellerRepository) domain.CustomerLevelReader {
	return &customerLevelReaderAdapter{repo: repo}
}

func (a *customerLevelReaderAdapter) Exists(ctx context.Context, id string) (bool, error) {
	return a.repo.CustomerLevelExists(ctx, id)
}

func (a *customerLevelReaderAdapter) GetByIDs(ctx context.Context, ids []string) (map[string]domain.CustomerLevelSummary, error) {
	// Fetch via lookup with generous limit since customer_levels is a tiny master table.
	items, _, err := a.repo.GetCustomerLevelLookup(ctx, nil, resellerdomain.PageQuery{Page: 1, PerPage: 100, Offset: 0})
	if err != nil {
		return nil, err
	}
	wanted := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		wanted[id] = struct{}{}
	}
	out := make(map[string]domain.CustomerLevelSummary, len(items))
	for _, item := range items {
		if len(wanted) == 0 {
			out[item.ID] = domain.CustomerLevelSummary{ID: item.ID, Name: item.Name}
			continue
		}
		if _, ok := wanted[item.ID]; ok {
			out[item.ID] = domain.CustomerLevelSummary{ID: item.ID, Name: item.Name}
		}
	}
	return out, nil
}
