package infrastructure

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/gormscope"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

type resellerRepository struct {
	db *gorm.DB
}

// NewResellerRepository creates a GORM-backed domain.ResellerRepository.
func NewResellerRepository(db *gorm.DB) domain.ResellerRepository {
	return &resellerRepository{db: db}
}

func (r *resellerRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *resellerRepository) List(ctx context.Context, filter domain.ResellerFilter, page domain.PageQuery) ([]*domain.Reseller, int64, error) {
	query := r.applyFilter(r.getDB(ctx).Model(&ResellerModel{}), filter, true)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []ResellerModel
	if err := query.Order("name ASC").
		Limit(page.PerPage).
		Offset(page.Offset).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	out := make([]*domain.Reseller, len(models))
	for i := range models {
		out[i] = models[i].ToDomain()
	}
	return out, total, nil
}

func (r *resellerRepository) GetLookup(ctx context.Context, filter domain.ResellerFilter, page domain.PageQuery) ([]*domain.ResellerLookup, int64, error) {
	query := r.applyFilter(r.getDB(ctx).Model(&ResellerModel{}), filter, false)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []ResellerModel
	if err := query.Select("id", "name", "customer_level_id").
		Order("name ASC").
		Limit(page.PerPage).
		Offset(page.Offset).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	out := make([]*domain.ResellerLookup, len(models))
	for i := range models {
		out[i] = &domain.ResellerLookup{
			ID:              models[i].ID,
			Name:            models[i].Name,
			CustomerLevelID: models[i].CustomerLevelID,
		}
	}
	return out, total, nil
}

func (r *resellerRepository) applyFilter(query *gorm.DB, filter domain.ResellerFilter, searchContact bool) *gorm.DB {
	if filter.CustomerLevelID != nil && strings.TrimSpace(*filter.CustomerLevelID) != "" {
		query = query.Where("customer_level_id = ?", strings.TrimSpace(*filter.CustomerLevelID))
	}
	if filter.Search != nil && strings.TrimSpace(*filter.Search) != "" {
		if searchContact {
			pattern := "%" + strings.TrimSpace(*filter.Search) + "%"
			query = query.Where("name ILIKE ? OR email ILIKE ? OR phone ILIKE ?", pattern, pattern, pattern)
		} else {
			query = query.Scopes(gormscope.FilterLike("name", *filter.Search))
		}
	}
	return query
}

func (r *resellerRepository) GetByID(ctx context.Context, id string) (*domain.Reseller, error) {
	var model ResellerModel
	if err := r.getDB(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrResellerNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *resellerRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.Reseller, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var models []ResellerModel
	if err := r.getDB(ctx).Where("id IN ?", ids).Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]*domain.Reseller, len(models))
	for i := range models {
		out[i] = models[i].ToDomain()
	}
	return out, nil
}

func (r *resellerRepository) GetByEmail(ctx context.Context, email string) (*domain.Reseller, error) {
	var model ResellerModel
	if err := r.getDB(ctx).Where("LOWER(email) = LOWER(?)", strings.TrimSpace(email)).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrResellerNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *resellerRepository) Create(ctx context.Context, reseller *domain.Reseller) error {
	model := FromDomain(reseller)
	if err := r.getDB(ctx).Create(model).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(err.Error(), "uq_resellers_email") {
			return domain.ErrEmailAlreadyExists
		}
		return err
	}
	reseller.CreatedAt = model.CreatedAt
	reseller.UpdatedAt = model.UpdatedAt
	return nil
}

func (r *resellerRepository) Update(ctx context.Context, reseller *domain.Reseller) error {
	currency := reseller.CreditLimit.Currency()
	if currency == "" {
		currency = "IDR"
	}
	res := r.getDB(ctx).Model(&ResellerModel{}).
		Where("id = ?", reseller.ID).
		Updates(map[string]any{
			"customer_level_id":     reseller.CustomerLevelID,
			"name":                  reseller.Name,
			"email":                 reseller.Email,
			"phone":                 reseller.Phone,
			"address":               reseller.Address,
			"credit_limit":          reseller.CreditLimit.Amount(),
			"credit_limit_currency": currency,
		})
	if res.Error != nil {
		if errors.Is(res.Error, gorm.ErrDuplicatedKey) || strings.Contains(res.Error.Error(), "uq_resellers_email") {
			return domain.ErrEmailAlreadyExists
		}
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrResellerNotFound
	}
	return nil
}

func (r *resellerRepository) Delete(ctx context.Context, id string) error {
	res := r.getDB(ctx).Where("id = ?", id).Delete(&ResellerModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrResellerNotFound
	}
	return nil
}

func (r *resellerRepository) CustomerLevelExists(ctx context.Context, id string) (bool, error) {
	var count int64
	if err := r.getDB(ctx).Model(&CustomerLevelModel{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *resellerRepository) GetCustomerLevelLookup(ctx context.Context, search *string, page domain.PageQuery) ([]*domain.CustomerLevelLookup, int64, error) {
	query := r.getDB(ctx).Model(&CustomerLevelModel{})
	if search != nil && strings.TrimSpace(*search) != "" {
		query = query.Scopes(gormscope.FilterLike("name", *search))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []CustomerLevelModel
	if err := query.Select("id", "name").
		Order("name ASC").
		Limit(page.PerPage).
		Offset(page.Offset).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	out := make([]*domain.CustomerLevelLookup, len(models))
	for i := range models {
		out[i] = &domain.CustomerLevelLookup{
			ID:   models[i].ID,
			Name: models[i].Name,
		}
	}
	return out, total, nil
}
