package infrastructure

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/expensecategory/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/gormscope"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

const expenseCategorySequenceLockKey int64 = 100006

type expenseCategoryRepository struct {
	db *gorm.DB
}

// NewExpenseCategoryRepository creates a GORM-backed domain.ExpenseCategoryRepository.
func NewExpenseCategoryRepository(db *gorm.DB) domain.ExpenseCategoryRepository {
	return &expenseCategoryRepository{db: db}
}

func (r *expenseCategoryRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *expenseCategoryRepository) applyFilter(query *gorm.DB, filter domain.ExpenseCategoryFilter) *gorm.DB {
	if filter.Group != nil && strings.TrimSpace(*filter.Group) != "" {
		query = query.Where(`"group" = ?`, strings.ToUpper(strings.TrimSpace(*filter.Group)))
	}
	if filter.Search != nil && strings.TrimSpace(*filter.Search) != "" {
		query = query.Scopes(gormscope.FilterLike("name", *filter.Search))
	}
	return query
}

func (r *expenseCategoryRepository) List(ctx context.Context, filter domain.ExpenseCategoryFilter, page domain.PageQuery) ([]*domain.ExpenseCategory, int64, error) {
	query := r.applyFilter(r.getDB(ctx).Model(&ExpenseCategoryModel{}), filter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []ExpenseCategoryModel
	if err := query.Order("sequence ASC, name ASC").
		Limit(page.PerPage).
		Offset(page.Offset).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	out := make([]*domain.ExpenseCategory, len(models))
	for i := range models {
		out[i] = models[i].ToDomain()
	}
	return out, total, nil
}

func (r *expenseCategoryRepository) GetLookup(ctx context.Context, filter domain.ExpenseCategoryFilter, page domain.PageQuery) ([]*domain.ExpenseCategoryLookup, int64, error) {
	query := r.applyFilter(r.getDB(ctx).Model(&ExpenseCategoryModel{}), filter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []ExpenseCategoryModel
	if err := query.Select("id", "name", `"group"`, "product_category_id", "sequence").
		Order("sequence ASC, name ASC").
		Limit(page.PerPage).
		Offset(page.Offset).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	out := make([]*domain.ExpenseCategoryLookup, len(models))
	for i, m := range models {
		out[i] = &domain.ExpenseCategoryLookup{
			ID:                m.ID,
			Name:              m.Name,
			Group:             m.Group,
			ProductCategoryID: m.ProductCategoryID,
			Sequence:          m.Sequence,
		}
	}
	return out, total, nil
}

func (r *expenseCategoryRepository) GetByID(ctx context.Context, id string) (*domain.ExpenseCategory, error) {
	var model ExpenseCategoryModel
	if err := r.getDB(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrExpenseCategoryNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *expenseCategoryRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.ExpenseCategory, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var models []ExpenseCategoryModel
	if err := r.getDB(ctx).Where("id IN ?", ids).Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]*domain.ExpenseCategory, len(models))
	for i := range models {
		out[i] = models[i].ToDomain()
	}
	return out, nil
}

func (r *expenseCategoryRepository) Create(ctx context.Context, ec *domain.ExpenseCategory) error {
	model := FromDomain(ec)
	if err := r.getDB(ctx).Create(model).Error; err != nil {
		return err
	}
	ec.CreatedAt = model.CreatedAt
	ec.UpdatedAt = model.UpdatedAt
	return nil
}

func (r *expenseCategoryRepository) Update(ctx context.Context, ec *domain.ExpenseCategory) error {
	res := r.getDB(ctx).Model(&ExpenseCategoryModel{}).
		Where("id = ?", ec.ID).
		Updates(map[string]any{
			"name":                ec.Name,
			"group":               ec.Group,
			"product_category_id": ec.ProductCategoryID,
			"sequence":            ec.Sequence,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrExpenseCategoryNotFound
	}
	return nil
}

func (r *expenseCategoryRepository) Delete(ctx context.Context, id string) error {
	res := r.getDB(ctx).Where("id = ?", id).Delete(&ExpenseCategoryModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrExpenseCategoryNotFound
	}
	return nil
}

func (r *expenseCategoryRepository) AcquireSequenceLock(ctx context.Context) error {
	return r.getDB(ctx).Exec("SELECT pg_advisory_xact_lock(?)", expenseCategorySequenceLockKey).Error
}

func (r *expenseCategoryRepository) GetMaxSequence(ctx context.Context) (int, error) {
	var maxSeq int
	err := r.getDB(ctx).Model(&ExpenseCategoryModel{}).
		Select("COALESCE(MAX(sequence), 0)").
		Scan(&maxSeq).Error
	return maxSeq, err
}

func (r *expenseCategoryRepository) ShiftSequence(ctx context.Context, id string, oldSeq, newSeq int) error {
	if newSeq == oldSeq {
		return nil
	}
	db := r.getDB(ctx).Model(&ExpenseCategoryModel{}).Where("id <> ?", id)
	if newSeq < oldSeq {
		return db.Where("sequence >= ? AND sequence < ?", newSeq, oldSeq).
			Update("sequence", gorm.Expr("sequence + 1")).Error
	}
	return db.Where("sequence > ? AND sequence <= ?", oldSeq, newSeq).
		Update("sequence", gorm.Expr("sequence - 1")).Error
}

func (r *expenseCategoryRepository) Reorder(ctx context.Context, items []domain.ReorderItem) error {
	db := r.getDB(ctx)
	for _, item := range items {
		res := db.Model(&ExpenseCategoryModel{}).Where("id = ?", item.ID).Update("sequence", item.Sequence)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.ErrExpenseCategoryNotFound
		}
	}
	return nil
}
