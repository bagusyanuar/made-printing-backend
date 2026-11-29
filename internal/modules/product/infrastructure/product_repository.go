package infrastructure

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/product/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

const productSequenceLockKey int64 = 100005

type productRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a GORM-backed domain.ProductRepository.
func NewProductRepository(db *gorm.DB) domain.ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *productRepository) applyFilter(query *gorm.DB, filter domain.ProductFilter) *gorm.DB {
	if filter.CategoryID != nil && strings.TrimSpace(*filter.CategoryID) != "" {
		query = query.Where("products.category_id = ?", strings.TrimSpace(*filter.CategoryID))
	}
	if filter.IsProduction != nil {
		query = query.Joins("JOIN categories ON categories.id = products.category_id AND categories.deleted_at IS NULL").
			Where("categories.is_production = ?", *filter.IsProduction)
	}
	if filter.Search != nil && strings.TrimSpace(*filter.Search) != "" {
		term := "%" + strings.TrimSpace(*filter.Search) + "%"
		query = query.Where("(products.name ILIKE ? OR products.sku ILIKE ?)", term, term)
	}
	return query
}

func (r *productRepository) List(ctx context.Context, filter domain.ProductFilter, page domain.PageQuery) ([]*domain.Product, int64, error) {
	query := r.applyFilter(r.getDB(ctx).Model(&ProductModel{}), filter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []ProductModel
	if err := query.Order("products.sequence ASC, products.name ASC").
		Limit(page.PerPage).
		Offset(page.Offset).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	out, err := r.hydrateProducts(ctx, models)
	if err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (r *productRepository) GetLookup(ctx context.Context, filter domain.ProductFilter, page domain.PageQuery) ([]*domain.ProductLookup, int64, error) {
	query := r.applyFilter(r.getDB(ctx).Model(&ProductModel{}), filter)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []ProductModel
	if err := query.Select("products.id", "products.category_id", "products.name", "products.sku", "products.uom", "products.sequence").
		Order("products.sequence ASC, products.name ASC").
		Limit(page.PerPage).
		Offset(page.Offset).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	products, err := r.hydrateProducts(ctx, models)
	if err != nil {
		return nil, 0, err
	}

	out := make([]*domain.ProductLookup, len(products))
	for i, p := range products {
		variants := make([]domain.ProductLookupVariant, len(p.Variants))
		for j, v := range p.Variants {
			attrs := make([]domain.ProductLookupAttribute, len(v.Attributes))
			for k, a := range v.Attributes {
				attrs[k] = domain.ProductLookupAttribute{
					AttributeID:       a.AttributeID,
					AttributeOptionID: a.AttributeOptionID,
					Value:             a.Value,
				}
			}
			variants[j] = domain.ProductLookupVariant{
				ID:             v.ID,
				VariantName:    v.VariantName,
				AdditionalCost: v.AdditionalCost.Amount(),
				IsDefault:      v.IsDefault,
				Attributes:     attrs,
			}
		}
		out[i] = &domain.ProductLookup{
			ID:         p.ID,
			CategoryID: p.CategoryID,
			Name:       p.Name,
			SKU:        p.SKU,
			UOM:        p.UOM,
			Sequence:   p.Sequence,
			Variants:   variants,
		}
	}
	return out, total, nil
}

func (r *productRepository) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	var model ProductModel
	if err := r.getDB(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}
	items, err := r.hydrateProducts(ctx, []ProductModel{model})
	if err != nil {
		return nil, err
	}
	return items[0], nil
}

func (r *productRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.Product, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var models []ProductModel
	if err := r.getDB(ctx).Where("id IN ?", ids).Find(&models).Error; err != nil {
		return nil, err
	}
	return r.hydrateProducts(ctx, models)
}

func (r *productRepository) GetBySKU(ctx context.Context, sku string) (*domain.Product, error) {
	var model ProductModel
	if err := r.getDB(ctx).Where("sku = ?", strings.TrimSpace(sku)).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}
	return model.ToDomain(nil), nil
}

func (r *productRepository) Create(ctx context.Context, product *domain.Product) error {
	db := r.getDB(ctx)
	model := FromProductDomain(product)
	if err := db.Create(model).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(err.Error(), "uq_products_sku") {
			return domain.ErrProductSKUAlreadyExists
		}
		return err
	}
	product.CreatedAt = model.CreatedAt
	product.UpdatedAt = model.UpdatedAt

	for i := range product.Variants {
		if err := r.insertVariantWithChildren(db, &product.Variants[i]); err != nil {
			return err
		}
	}
	return nil
}

func (r *productRepository) Update(ctx context.Context, product *domain.Product) error {
	res := r.getDB(ctx).Model(&ProductModel{}).
		Where("id = ?", product.ID).
		Updates(map[string]any{
			"category_id":         product.CategoryID,
			"name":                product.Name,
			"sku":                 product.SKU,
			"uom":                 product.UOM,
			"base_price":          product.BasePrice.Amount(),
			"base_price_currency": product.BasePrice.Currency(),
			"sequence":            product.Sequence,
		})
	if res.Error != nil {
		if errors.Is(res.Error, gorm.ErrDuplicatedKey) || strings.Contains(res.Error.Error(), "uq_products_sku") {
			return domain.ErrProductSKUAlreadyExists
		}
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrProductNotFound
	}
	return nil
}

func (r *productRepository) ReplaceVariants(ctx context.Context, productID string, variants []domain.ProductVariant) error {
	db := r.getDB(ctx)

	var existing []ProductVariantModel
	if err := db.Where("product_id = ?", productID).Find(&existing).Error; err != nil {
		return err
	}

	existingMap := make(map[string]struct{}, len(existing))
	for _, e := range existing {
		existingMap[e.ID] = struct{}{}
	}

	incomingMap := make(map[string]struct{}, len(variants))
	for _, v := range variants {
		incomingMap[v.ID] = struct{}{}
	}

	removedIDs := make([]string, 0)
	for id := range existingMap {
		if _, keep := incomingMap[id]; !keep {
			removedIDs = append(removedIDs, id)
		}
	}
	if len(removedIDs) > 0 {
		if err := r.softDeleteVariantsByIDs(db, removedIDs); err != nil {
			return err
		}
	}

	for i := range variants {
		v := &variants[i]
		v.ProductID = productID
		if _, exists := existingMap[v.ID]; exists {
			if err := db.Model(&ProductVariantModel{}).
				Where("id = ? AND product_id = ?", v.ID, productID).
				Updates(map[string]any{
					"variant_name":             v.VariantName,
					"additional_cost":          v.AdditionalCost.Amount(),
					"additional_cost_currency": v.AdditionalCost.Currency(),
					"is_default":               v.IsDefault,
				}).Error; err != nil {
				return err
			}
			if err := r.replaceVariantChildren(db, v); err != nil {
				return err
			}
		} else {
			if err := r.insertVariantWithChildren(db, v); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *productRepository) Delete(ctx context.Context, id string) error {
	db := r.getDB(ctx)

	var variantIDs []string
	if err := db.Model(&ProductVariantModel{}).Where("product_id = ?", id).Pluck("id", &variantIDs).Error; err != nil {
		return err
	}
	if len(variantIDs) > 0 {
		if err := r.softDeleteVariantsByIDs(db, variantIDs); err != nil {
			return err
		}
	}

	res := db.Where("id = ?", id).Delete(&ProductModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrProductNotFound
	}
	return nil
}

func (r *productRepository) AcquireSequenceLock(ctx context.Context) error {
	return r.getDB(ctx).Exec("SELECT pg_advisory_xact_lock(?)", productSequenceLockKey).Error
}

func (r *productRepository) GetMaxSequence(ctx context.Context) (int, error) {
	var maxSeq int
	err := r.getDB(ctx).Model(&ProductModel{}).
		Select("COALESCE(MAX(sequence), 0)").
		Scan(&maxSeq).Error
	return maxSeq, err
}

func (r *productRepository) ShiftSequence(ctx context.Context, id string, oldSeq, newSeq int) error {
	if newSeq == oldSeq {
		return nil
	}
	db := r.getDB(ctx).Model(&ProductModel{}).Where("id <> ?", id)
	if newSeq < oldSeq {
		return db.Where("sequence >= ? AND sequence < ?", newSeq, oldSeq).
			Update("sequence", gorm.Expr("sequence + 1")).Error
	}
	return db.Where("sequence > ? AND sequence <= ?", oldSeq, newSeq).
		Update("sequence", gorm.Expr("sequence - 1")).Error
}

func (r *productRepository) Reorder(ctx context.Context, items []domain.ReorderItem) error {
	db := r.getDB(ctx)
	for _, item := range items {
		res := db.Model(&ProductModel{}).Where("id = ?", item.ID).Update("sequence", item.Sequence)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.ErrProductNotFound
		}
	}
	return nil
}

func (r *productRepository) GetVariantByID(ctx context.Context, productID, variantID string) (*domain.ProductVariant, error) {
	var model ProductVariantModel
	query := r.getDB(ctx).Where("id = ?", variantID)
	if productID != "" {
		query = query.Where("product_id = ?", productID)
	}
	if err := query.First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrVariantNotFound
		}
		return nil, err
	}
	hydrated, err := r.hydrateVariants(ctx, []ProductVariantModel{model})
	if err != nil {
		return nil, err
	}
	v := hydrated[0]
	return &v, nil
}

func (r *productRepository) CreateVariant(ctx context.Context, variant *domain.ProductVariant) error {
	return r.insertVariantWithChildren(r.getDB(ctx), variant)
}

func (r *productRepository) UpdateVariant(ctx context.Context, variant *domain.ProductVariant) error {
	db := r.getDB(ctx)
	res := db.Model(&ProductVariantModel{}).
		Where("id = ? AND product_id = ?", variant.ID, variant.ProductID).
		Updates(map[string]any{
			"variant_name":             variant.VariantName,
			"additional_cost":          variant.AdditionalCost.Amount(),
			"additional_cost_currency": variant.AdditionalCost.Currency(),
			"is_default":               variant.IsDefault,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrVariantNotFound
	}
	return r.replaceVariantChildren(db, variant)
}

func (r *productRepository) DeleteVariant(ctx context.Context, productID, variantID string) error {
	db := r.getDB(ctx)
	var count int64
	if err := db.Model(&ProductVariantModel{}).
		Where("id = ? AND product_id = ?", variantID, productID).
		Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return domain.ErrVariantNotFound
	}
	return r.softDeleteVariantsByIDs(db, []string{variantID})
}

func (r *productRepository) ClearDefaultVariants(ctx context.Context, productID, exceptVariantID string) error {
	query := r.getDB(ctx).Model(&ProductVariantModel{}).
		Where("product_id = ? AND is_default = ?", productID, true)
	if exceptVariantID != "" {
		query = query.Where("id <> ?", exceptVariantID)
	}
	return query.Update("is_default", false).Error
}

func (r *productRepository) FindMatchingPriceTier(ctx context.Context, variantID, customerLevelID string, qty int) (*domain.PriceTier, *domain.ProductVariant, error) {
	db := r.getDB(ctx)

	var variantModel ProductVariantModel
	if err := db.Where("id = ?", variantID).First(&variantModel).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, domain.ErrVariantNotFound
		}
		return nil, nil, err
	}

	var tierModel PriceTierModel
	err := db.Where("product_variant_id = ? AND customer_level_id = ? AND min_qty <= ? AND (max_qty >= ? OR max_qty IS NULL)",
		variantID, customerLevelID, qty, qty).
		Order("min_qty DESC").
		First(&tierModel).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, domain.ErrPriceTierNotFound
		}
		return nil, nil, err
	}

	tier := tierModel.ToDomain()
	variant := variantModel.ToDomain(nil, nil)
	return &tier, &variant, nil
}

func (r *productRepository) FindActiveProductsByOptionIDs(ctx context.Context, optionIDs []string) ([]domain.AffectedProductRef, error) {
	if len(optionIDs) == 0 {
		return nil, nil
	}
	var refs []domain.AffectedProductRef
	err := r.getDB(ctx).
		Table("product_attribute_values AS pav").
		Select("DISTINCT pav.attribute_option_id AS option_id, p.id AS product_id, p.name AS product_name, pv.id AS variant_id, pv.variant_name AS variant_name").
		Joins("JOIN product_variants AS pv ON pv.id = pav.product_variant_id AND pv.deleted_at IS NULL").
		Joins("JOIN products AS p ON p.id = pv.product_id AND p.deleted_at IS NULL").
		Where("pav.deleted_at IS NULL AND pav.attribute_option_id IN ?", optionIDs).
		Scan(&refs).Error
	return refs, err
}

func (r *productRepository) CascadeSoftDeleteByOptionIDs(ctx context.Context, optionIDs []string) error {
	if len(optionIDs) == 0 {
		return nil
	}
	db := r.getDB(ctx)
	var variantIDs []string
	if err := db.Table("product_attribute_values AS pav").
		Select("DISTINCT pav.product_variant_id").
		Joins("JOIN product_variants AS pv ON pv.id = pav.product_variant_id AND pv.deleted_at IS NULL").
		Where("pav.deleted_at IS NULL AND pav.attribute_option_id IN ?", optionIDs).
		Pluck("pav.product_variant_id", &variantIDs).Error; err != nil {
		return err
	}
	if len(variantIDs) == 0 {
		return nil
	}
	return r.softDeleteVariantsByIDs(db, variantIDs)
}

func (r *productRepository) SyncAttributeOptionValues(ctx context.Context, optionValues map[string]string) error {
	if len(optionValues) == 0 {
		return nil
	}
	db := r.getDB(ctx)
	for optionID, newValue := range optionValues {
		if err := db.Model(&ProductAttributeValueModel{}).
			Where("attribute_option_id = ?", optionID).
			Update("value", newValue).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *productRepository) insertVariantWithChildren(db *gorm.DB, v *domain.ProductVariant) error {
	vModel := FromVariantDomain(v)
	if err := db.Create(vModel).Error; err != nil {
		return err
	}
	v.CreatedAt = vModel.CreatedAt
	v.UpdatedAt = vModel.UpdatedAt

	if len(v.Attributes) > 0 {
		attrModels := make([]ProductAttributeValueModel, len(v.Attributes))
		for i := range v.Attributes {
			v.Attributes[i].ProductVariantID = v.ID
			attrModels[i] = *FromAttributeValueDomain(&v.Attributes[i])
		}
		if err := db.Create(&attrModels).Error; err != nil {
			return err
		}
		for i := range attrModels {
			v.Attributes[i].CreatedAt = attrModels[i].CreatedAt
			v.Attributes[i].UpdatedAt = attrModels[i].UpdatedAt
		}
	}

	if len(v.PriceTiers) > 0 {
		tierModels := make([]PriceTierModel, len(v.PriceTiers))
		for i := range v.PriceTiers {
			v.PriceTiers[i].ProductVariantID = v.ID
			tierModels[i] = *FromPriceTierDomain(&v.PriceTiers[i])
		}
		if err := db.Create(&tierModels).Error; err != nil {
			return err
		}
		for i := range tierModels {
			v.PriceTiers[i].CreatedAt = tierModels[i].CreatedAt
			v.PriceTiers[i].UpdatedAt = tierModels[i].UpdatedAt
		}
	}
	return nil
}

func (r *productRepository) replaceVariantChildren(db *gorm.DB, v *domain.ProductVariant) error {
	if err := db.Where("product_variant_id = ?", v.ID).Delete(&ProductAttributeValueModel{}).Error; err != nil {
		return err
	}
	if len(v.Attributes) > 0 {
		attrModels := make([]ProductAttributeValueModel, len(v.Attributes))
		for i := range v.Attributes {
			v.Attributes[i].ProductVariantID = v.ID
			attrModels[i] = *FromAttributeValueDomain(&v.Attributes[i])
		}
		if err := db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{"attribute_id", "attribute_option_id", "value", "deleted_at", "updated_at"}),
		}).Create(&attrModels).Error; err != nil {
			return err
		}
	}

	if err := db.Where("product_variant_id = ?", v.ID).Delete(&PriceTierModel{}).Error; err != nil {
		return err
	}
	if len(v.PriceTiers) > 0 {
		tierModels := make([]PriceTierModel, len(v.PriceTiers))
		for i := range v.PriceTiers {
			v.PriceTiers[i].ProductVariantID = v.ID
			tierModels[i] = *FromPriceTierDomain(&v.PriceTiers[i])
		}
		if err := db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{"customer_level_id", "min_qty", "max_qty", "price_per_unit", "price_per_unit_currency", "deleted_at", "updated_at"}),
		}).Create(&tierModels).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *productRepository) softDeleteVariantsByIDs(db *gorm.DB, variantIDs []string) error {
	if len(variantIDs) == 0 {
		return nil
	}
	if err := db.Where("product_variant_id IN ?", variantIDs).Delete(&ProductAttributeValueModel{}).Error; err != nil {
		return err
	}
	if err := db.Where("product_variant_id IN ?", variantIDs).Delete(&PriceTierModel{}).Error; err != nil {
		return err
	}
	return db.Where("id IN ?", variantIDs).Delete(&ProductVariantModel{}).Error
}

func (r *productRepository) hydrateProducts(ctx context.Context, models []ProductModel) ([]*domain.Product, error) {
	out := make([]*domain.Product, len(models))
	if len(models) == 0 {
		return out, nil
	}

	productIDs := make([]string, len(models))
	for i, m := range models {
		productIDs[i] = m.ID
	}

	var variantModels []ProductVariantModel
	if err := r.getDB(ctx).
		Where("product_id IN ?", productIDs).
		Order("is_default DESC, created_at ASC").
		Find(&variantModels).Error; err != nil {
		return nil, err
	}

	variants, err := r.hydrateVariants(ctx, variantModels)
	if err != nil {
		return nil, err
	}

	variantsByProduct := make(map[string][]domain.ProductVariant, len(models))
	for _, v := range variants {
		variantsByProduct[v.ProductID] = append(variantsByProduct[v.ProductID], v)
	}

	for i := range models {
		out[i] = models[i].ToDomain(variantsByProduct[models[i].ID])
	}
	return out, nil
}

func (r *productRepository) hydrateVariants(ctx context.Context, models []ProductVariantModel) ([]domain.ProductVariant, error) {
	out := make([]domain.ProductVariant, len(models))
	if len(models) == 0 {
		return out, nil
	}

	variantIDs := make([]string, len(models))
	for i, m := range models {
		variantIDs[i] = m.ID
	}

	db := r.getDB(ctx)

	var attrModels []ProductAttributeValueModel
	if err := db.Where("product_variant_id IN ?", variantIDs).Order("created_at ASC").Find(&attrModels).Error; err != nil {
		return nil, err
	}
	attrsByVariant := make(map[string][]domain.ProductAttributeValue, len(models))
	for i := range attrModels {
		a := attrModels[i].ToDomain()
		attrsByVariant[a.ProductVariantID] = append(attrsByVariant[a.ProductVariantID], a)
	}

	var tierModels []PriceTierModel
	if err := db.Where("product_variant_id IN ?", variantIDs).Order("customer_level_id ASC, min_qty ASC").Find(&tierModels).Error; err != nil {
		return nil, err
	}
	tiersByVariant := make(map[string][]domain.PriceTier, len(models))
	for i := range tierModels {
		t := tierModels[i].ToDomain()
		tiersByVariant[t.ProductVariantID] = append(tiersByVariant[t.ProductVariantID], t)
	}

	for i := range models {
		out[i] = models[i].ToDomain(attrsByVariant[models[i].ID], tiersByVariant[models[i].ID])
	}
	return out, nil
}
