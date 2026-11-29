package infrastructure

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

type attributeRepository struct {
	db *gorm.DB
}

// NewAttributeRepository creates a GORM-backed domain.AttributeRepository.
func NewAttributeRepository(db *gorm.DB) domain.AttributeRepository {
	return &attributeRepository{db: db}
}

func (r *attributeRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *attributeRepository) List(ctx context.Context, filter domain.AttributeFilter, page domain.PageQuery) ([]*domain.Attribute, int64, error) {
	query := r.applyFilter(r.getDB(ctx).Model(&AttributeModel{}), filter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []AttributeModel
	if err := query.Order("name ASC").
		Limit(page.PerPage).
		Offset(page.Offset).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	optsByAttr, err := r.fetchOptionsByAttributeIDs(ctx, extractAttributeIDs(models))
	if err != nil {
		return nil, 0, err
	}

	out := make([]*domain.Attribute, len(models))
	for i := range models {
		out[i] = models[i].ToDomain(optsByAttr[models[i].ID])
	}
	return out, total, nil
}

func (r *attributeRepository) GetLookup(ctx context.Context, filter domain.AttributeFilter, page domain.PageQuery) ([]*domain.AttributeLookup, int64, error) {
	query := r.applyFilter(r.getDB(ctx).Model(&AttributeModel{}), filter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []AttributeModel
	if err := query.Select("id", "name", "code", "value_type").
		Order("name ASC").
		Limit(page.PerPage).
		Offset(page.Offset).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	optsByAttr, err := r.fetchOptionsByAttributeIDs(ctx, extractAttributeIDs(models))
	if err != nil {
		return nil, 0, err
	}

	out := make([]*domain.AttributeLookup, len(models))
	for i := range models {
		opts := optsByAttr[models[i].ID]
		optLookups := make([]domain.AttributeOptionLookup, len(opts))
		for j, opt := range opts {
			optLookups[j] = domain.AttributeOptionLookup{
				ID:    opt.ID,
				Value: opt.Value,
			}
		}
		out[i] = &domain.AttributeLookup{
			ID:        models[i].ID,
			Name:      models[i].Name,
			Code:      models[i].Code,
			ValueType: models[i].ValueType,
			Options:   optLookups,
		}
	}
	return out, total, nil
}

func (r *attributeRepository) applyFilter(query *gorm.DB, filter domain.AttributeFilter) *gorm.DB {
	if filter.ValueType != nil && strings.TrimSpace(*filter.ValueType) != "" {
		query = query.Where("value_type = ?", strings.ToLower(strings.TrimSpace(*filter.ValueType)))
	}
	if filter.Search != nil && strings.TrimSpace(*filter.Search) != "" {
		pattern := "%" + strings.TrimSpace(*filter.Search) + "%"
		query = query.Where("name ILIKE ? OR code ILIKE ?", pattern, pattern)
	}
	return query
}

func (r *attributeRepository) GetByID(ctx context.Context, id string) (*domain.Attribute, error) {
	var model AttributeModel
	if err := r.getDB(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrAttributeNotFound
		}
		return nil, err
	}

	optsByAttr, err := r.fetchOptionsByAttributeIDs(ctx, []string{model.ID})
	if err != nil {
		return nil, err
	}
	return model.ToDomain(optsByAttr[model.ID]), nil
}

func (r *attributeRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.Attribute, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var models []AttributeModel
	if err := r.getDB(ctx).Where("id IN ?", ids).Find(&models).Error; err != nil {
		return nil, err
	}

	optsByAttr, err := r.fetchOptionsByAttributeIDs(ctx, extractAttributeIDs(models))
	if err != nil {
		return nil, err
	}

	out := make([]*domain.Attribute, len(models))
	for i := range models {
		out[i] = models[i].ToDomain(optsByAttr[models[i].ID])
	}
	return out, nil
}

func (r *attributeRepository) GetByCode(ctx context.Context, code string) (*domain.Attribute, error) {
	var model AttributeModel
	if err := r.getDB(ctx).Where("code = ?", strings.ToLower(strings.TrimSpace(code))).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrAttributeNotFound
		}
		return nil, err
	}
	return model.ToDomain(nil), nil
}

func (r *attributeRepository) Create(ctx context.Context, attr *domain.Attribute) error {
	db := r.getDB(ctx)
	model := FromDomain(attr)
	if err := db.Create(model).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(err.Error(), "uq_attributes_code") {
			return domain.ErrAttributeCodeAlreadyExists
		}
		return err
	}
	attr.CreatedAt = model.CreatedAt
	attr.UpdatedAt = model.UpdatedAt

	if len(attr.Options) > 0 {
		optModels := make([]AttributeOptionModel, len(attr.Options))
		for i, opt := range attr.Options {
			optModels[i] = AttributeOptionModel{
				ID:          opt.ID,
				AttributeID: attr.ID,
				Value:       opt.Value,
			}
		}
		if err := db.Create(&optModels).Error; err != nil {
			return err
		}
		for i := range optModels {
			attr.Options[i].CreatedAt = optModels[i].CreatedAt
			attr.Options[i].UpdatedAt = optModels[i].UpdatedAt
		}
	}

	return nil
}

func (r *attributeRepository) Update(ctx context.Context, attr *domain.Attribute) error {
	res := r.getDB(ctx).Model(&AttributeModel{}).
		Where("id = ?", attr.ID).
		Updates(map[string]any{
			"name":       attr.Name,
			"code":       attr.Code,
			"value_type": attr.ValueType,
		})
	if res.Error != nil {
		if errors.Is(res.Error, gorm.ErrDuplicatedKey) || strings.Contains(res.Error.Error(), "uq_attributes_code") {
			return domain.ErrAttributeCodeAlreadyExists
		}
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrAttributeNotFound
	}
	return nil
}

func (r *attributeRepository) ReplaceOptions(ctx context.Context, attributeID string, options []domain.AttributeOption) error {
	db := r.getDB(ctx)

	keepIDs := make([]string, 0, len(options))
	for _, opt := range options {
		keepIDs = append(keepIDs, opt.ID)
	}

	delQuery := db.Where("attribute_id = ?", attributeID)
	if len(keepIDs) > 0 {
		delQuery = delQuery.Where("id NOT IN ?", keepIDs)
	}
	if err := delQuery.Delete(&AttributeOptionModel{}).Error; err != nil {
		return err
	}
	if len(options) == 0 {
		return nil
	}

	optModels := make([]AttributeOptionModel, len(options))
	for i, opt := range options {
		optModels[i] = AttributeOptionModel{
			ID:          opt.ID,
			AttributeID: attributeID,
			Value:       opt.Value,
		}
	}
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "deleted_at", "updated_at"}),
	}).Create(&optModels).Error
}

func (r *attributeRepository) Delete(ctx context.Context, id string) error {
	db := r.getDB(ctx)
	if err := db.Where("attribute_id = ?", id).Delete(&AttributeOptionModel{}).Error; err != nil {
		return err
	}
	res := db.Where("id = ?", id).Delete(&AttributeModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrAttributeNotFound
	}
	return nil
}

func (r *attributeRepository) fetchOptionsByAttributeIDs(ctx context.Context, ids []string) (map[string][]domain.AttributeOption, error) {
	result := make(map[string][]domain.AttributeOption, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	var models []AttributeOptionModel
	if err := r.getDB(ctx).
		Where("attribute_id IN ?", ids).
		Order("created_at ASC, value ASC").
		Find(&models).Error; err != nil {
		return nil, err
	}

	for i := range models {
		result[models[i].AttributeID] = append(result[models[i].AttributeID], models[i].ToDomain())
	}
	return result, nil
}

func extractAttributeIDs(models []AttributeModel) []string {
	ids := make([]string, len(models))
	for i := range models {
		ids[i] = models[i].ID
	}
	return ids
}
