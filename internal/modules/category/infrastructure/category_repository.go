package infrastructure

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/category/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/gormscope"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

type categoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository creates a GORM-backed domain.CategoryRepository.
func NewCategoryRepository(db *gorm.DB) domain.CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *categoryRepository) List(ctx context.Context, filter domain.CategoryFilter, page domain.PageQuery) ([]*domain.Category, int64, error) {
	query := r.applyFilter(r.getDB(ctx).Model(&CategoryModel{}), filter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []CategoryModel
	if err := query.Order("sequence ASC, name ASC").
		Limit(page.PerPage).
		Offset(page.Offset).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	out := make([]*domain.Category, len(models))
	for i := range models {
		out[i] = models[i].ToDomain()
	}
	return out, total, nil
}

func (r *categoryRepository) GetLookup(ctx context.Context, filter domain.CategoryFilter, page domain.PageQuery) ([]*domain.CategoryLookup, int64, error) {
	query := r.applyFilter(r.getDB(ctx).Model(&CategoryModel{}), filter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []CategoryModel
	if err := query.Select("id", "name", "sequence", "is_production", "spk_category_id").
		Order("sequence ASC, name ASC").
		Limit(page.PerPage).
		Offset(page.Offset).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	out := make([]*domain.CategoryLookup, len(models))
	for i := range models {
		out[i] = &domain.CategoryLookup{
			ID:            models[i].ID,
			Name:          models[i].Name,
			Sequence:      models[i].Sequence,
			IsProduction:  models[i].IsProduction,
			SPKCategoryID: models[i].SPKCategoryID,
		}
	}
	return out, total, nil
}

func (r *categoryRepository) applyFilter(query *gorm.DB, filter domain.CategoryFilter) *gorm.DB {
	if filter.IsProduction != nil {
		query = query.Where("is_production = ?", *filter.IsProduction)
	}
	if filter.Search != nil && strings.TrimSpace(*filter.Search) != "" {
		query = query.Scopes(gormscope.FilterLike("name", *filter.Search))
	}
	return query
}

func (r *categoryRepository) GetByID(ctx context.Context, id string) (*domain.Category, error) {
	var model CategoryModel
	if err := r.getDB(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrCategoryNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *categoryRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.Category, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var models []CategoryModel
	if err := r.getDB(ctx).Where("id IN ?", ids).Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]*domain.Category, len(models))
	for i := range models {
		out[i] = models[i].ToDomain()
	}
	return out, nil
}

func (r *categoryRepository) Create(ctx context.Context, category *domain.Category) error {
	model := FromDomain(category)
	if err := r.getDB(ctx).Create(model).Error; err != nil {
		return err
	}
	category.CreatedAt = model.CreatedAt
	category.UpdatedAt = model.UpdatedAt
	return nil
}

func (r *categoryRepository) Update(ctx context.Context, category *domain.Category) error {
	res := r.getDB(ctx).Model(&CategoryModel{}).
		Where("id = ?", category.ID).
		Updates(map[string]any{
			"name":            category.Name,
			"sequence":        category.Sequence,
			"spk_category_id": category.SPKCategoryID,
			"is_production":   category.IsProduction,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrCategoryNotFound
	}
	return nil
}

func (r *categoryRepository) UpdateSPKCategory(ctx context.Context, id string, spkCategoryID *string) error {
	res := r.getDB(ctx).Model(&CategoryModel{}).
		Where("id = ?", id).
		Update("spk_category_id", spkCategoryID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrCategoryNotFound
	}
	return nil
}

const categorySequenceLockKey int64 = 100003

func (r *categoryRepository) AcquireSequenceLock(ctx context.Context) error {
	return r.getDB(ctx).Exec("SELECT pg_advisory_xact_lock(?)", categorySequenceLockKey).Error
}

func (r *categoryRepository) GetMaxSequence(ctx context.Context) (int, error) {
	var maxSeq int
	err := r.getDB(ctx).Model(&CategoryModel{}).
		Select("COALESCE(MAX(sequence), 0)").
		Scan(&maxSeq).Error
	return maxSeq, err
}

func (r *categoryRepository) ShiftSequence(ctx context.Context, id string, oldSeq, newSeq int) error {
	if newSeq == oldSeq {
		return nil
	}
	db := r.getDB(ctx).Model(&CategoryModel{}).Where("id <> ?", id)
	if newSeq < oldSeq {
		return db.Where("sequence >= ? AND sequence < ?", newSeq, oldSeq).
			Update("sequence", gorm.Expr("sequence + 1")).Error
	}
	return db.Where("sequence > ? AND sequence <= ?", oldSeq, newSeq).
		Update("sequence", gorm.Expr("sequence - 1")).Error
}

func (r *categoryRepository) ShiftAfterDelete(ctx context.Context, deletedSeq int) error {
	return r.getDB(ctx).Model(&CategoryModel{}).
		Where("sequence > ?", deletedSeq).
		Update("sequence", gorm.Expr("sequence - 1")).Error
}

func (r *categoryRepository) BulkUpdateSequence(ctx context.Context, items []domain.ReorderItem) error {
	db := r.getDB(ctx)
	for _, item := range items {
		res := db.Model(&CategoryModel{}).
			Where("id = ?", item.ID).
			Update("sequence", item.Sequence)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.ErrCategoryNotFound
		}
	}
	return nil
}

func (r *categoryRepository) Delete(ctx context.Context, id string) error {
	db := r.getDB(ctx)
	if err := db.Model(&CategoryModel{}).Where("id = ?", id).Update("sequence", 0).Error; err != nil {
		return err
	}
	res := db.Where("id = ?", id).Delete(&CategoryModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrCategoryNotFound
	}
	return nil
}
