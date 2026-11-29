package infrastructure

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/supplier/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/gormscope"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

const supplierSequenceLockKey int64 = 100004

type supplierRepository struct {
	db *gorm.DB
}

// NewSupplierRepository creates a GORM-backed domain.SupplierRepository.
func NewSupplierRepository(db *gorm.DB) domain.SupplierRepository {
	return &supplierRepository{db: db}
}

func (r *supplierRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *supplierRepository) List(ctx context.Context, filter domain.SupplierFilter, page domain.PageQuery) ([]*domain.Supplier, int64, error) {
	query := r.getDB(ctx).Model(&SupplierModel{})
	if filter.Search != nil && strings.TrimSpace(*filter.Search) != "" {
		pattern := "%" + strings.TrimSpace(*filter.Search) + "%"
		query = query.Where("name ILIKE ? OR contact_name ILIKE ? OR phone ILIKE ? OR email ILIKE ?", pattern, pattern, pattern, pattern)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []SupplierModel
	if err := query.Order("sequence ASC, name ASC").
		Limit(page.PerPage).
		Offset(page.Offset).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	out := make([]*domain.Supplier, len(models))
	for i := range models {
		out[i] = models[i].ToDomain()
	}
	return out, total, nil
}

func (r *supplierRepository) GetLookup(ctx context.Context, filter domain.SupplierFilter, page domain.PageQuery) ([]*domain.SupplierLookup, int64, error) {
	query := r.getDB(ctx).Model(&SupplierModel{})
	if filter.Search != nil && strings.TrimSpace(*filter.Search) != "" {
		query = query.Scopes(gormscope.FilterLike("name", *filter.Search))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []SupplierModel
	if err := query.Select("id", "name", "sequence").
		Order("sequence ASC, name ASC").
		Limit(page.PerPage).
		Offset(page.Offset).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	out := make([]*domain.SupplierLookup, len(models))
	for i := range models {
		out[i] = &domain.SupplierLookup{
			ID:       models[i].ID,
			Name:     models[i].Name,
			Sequence: models[i].Sequence,
		}
	}
	return out, total, nil
}

func (r *supplierRepository) GetByID(ctx context.Context, id string) (*domain.Supplier, error) {
	var model SupplierModel
	if err := r.getDB(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrSupplierNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *supplierRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.Supplier, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var models []SupplierModel
	if err := r.getDB(ctx).Where("id IN ?", ids).Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]*domain.Supplier, len(models))
	for i := range models {
		out[i] = models[i].ToDomain()
	}
	return out, nil
}

func (r *supplierRepository) Create(ctx context.Context, supplier *domain.Supplier) error {
	model := FromDomain(supplier)
	if err := r.getDB(ctx).Create(model).Error; err != nil {
		return err
	}
	supplier.CreatedAt = model.CreatedAt
	supplier.UpdatedAt = model.UpdatedAt
	return nil
}

func (r *supplierRepository) Update(ctx context.Context, supplier *domain.Supplier) error {
	res := r.getDB(ctx).Model(&SupplierModel{}).
		Where("id = ?", supplier.ID).
		Updates(map[string]any{
			"name":         supplier.Name,
			"contact_name": supplier.ContactName,
			"phone":        supplier.Phone,
			"email":        supplier.Email,
			"address":      supplier.Address,
			"sequence":     supplier.Sequence,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrSupplierNotFound
	}
	return nil
}

func (r *supplierRepository) AcquireSequenceLock(ctx context.Context) error {
	return r.getDB(ctx).Exec("SELECT pg_advisory_xact_lock(?)", supplierSequenceLockKey).Error
}

func (r *supplierRepository) GetMaxSequence(ctx context.Context) (int, error) {
	var maxSeq int
	err := r.getDB(ctx).Model(&SupplierModel{}).
		Select("COALESCE(MAX(sequence), 0)").
		Scan(&maxSeq).Error
	return maxSeq, err
}

func (r *supplierRepository) ShiftSequence(ctx context.Context, id string, oldSeq, newSeq int) error {
	if newSeq == oldSeq {
		return nil
	}
	db := r.getDB(ctx).Model(&SupplierModel{}).Where("id <> ?", id)
	if newSeq < oldSeq {
		return db.Where("sequence >= ? AND sequence < ?", newSeq, oldSeq).
			Update("sequence", gorm.Expr("sequence + 1")).Error
	}
	return db.Where("sequence > ? AND sequence <= ?", oldSeq, newSeq).
		Update("sequence", gorm.Expr("sequence - 1")).Error
}

func (r *supplierRepository) ShiftAfterDelete(ctx context.Context, deletedSeq int) error {
	return r.getDB(ctx).Model(&SupplierModel{}).
		Where("sequence > ?", deletedSeq).
		Update("sequence", gorm.Expr("sequence - 1")).Error
}

func (r *supplierRepository) BulkUpdateSequence(ctx context.Context, items []domain.ReorderItem) error {
	db := r.getDB(ctx)
	for _, item := range items {
		res := db.Model(&SupplierModel{}).
			Where("id = ?", item.ID).
			Update("sequence", item.Sequence)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.ErrSupplierNotFound
		}
	}
	return nil
}

func (r *supplierRepository) Delete(ctx context.Context, id string) error {
	db := r.getDB(ctx)
	if err := db.Model(&SupplierModel{}).Where("id = ?", id).Update("sequence", 0).Error; err != nil {
		return err
	}
	res := db.Where("id = ?", id).Delete(&SupplierModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrSupplierNotFound
	}
	return nil
}
