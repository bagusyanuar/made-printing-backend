package usecase

import (
	"context"
	"log/slog"
	"sort"
	"strings"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/product/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/money"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

// ProductUsecase defines application business rules for products, variants, and price tiers.
type ProductUsecase interface {
	List(ctx context.Context, filter domain.ProductFilter, page domain.PageQuery) ([]*ProductResponse, int64, error)
	GetLookup(ctx context.Context, filter domain.ProductFilter, page domain.PageQuery) ([]*domain.ProductLookup, int64, error)
	GetByID(ctx context.Context, id string) (*ProductResponse, error)
	Create(ctx context.Context, input CreateProductInput) (*ProductResponse, error)
	Update(ctx context.Context, id string, input UpdateProductInput) (*ProductResponse, error)
	Delete(ctx context.Context, id string) error
	SetSequence(ctx context.Context, id string, sequence int) (*ProductResponse, error)
	Reorder(ctx context.Context, items []domain.ReorderItem) error

	CreateVariant(ctx context.Context, productID string, input VariantInput) (*ProductVariantResponse, error)
	UpdateVariant(ctx context.Context, productID, variantID string, input VariantInput) (*ProductVariantResponse, error)
	DeleteVariant(ctx context.Context, productID, variantID string) error

	CheckPrice(ctx context.Context, input CheckPriceInput) (*CheckPriceResponse, error)
}

type productUsecase struct {
	repo           domain.ProductRepository
	categoryReader domain.CategoryReader
	attrReader     domain.AttributeReader
	levelReader    domain.CustomerLevelReader
	txManager      trx.Manager
	log            *slog.Logger
}

// NewProductUsecase constructs a ProductUsecase.
func NewProductUsecase(
	repo domain.ProductRepository,
	categoryReader domain.CategoryReader,
	attrReader domain.AttributeReader,
	levelReader domain.CustomerLevelReader,
	txManager trx.Manager,
	log *slog.Logger,
) ProductUsecase {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &productUsecase{
		repo:           repo,
		categoryReader: categoryReader,
		attrReader:     attrReader,
		levelReader:    levelReader,
		txManager:      txManager,
		log:            log,
	}
}

func (u *productUsecase) List(ctx context.Context, filter domain.ProductFilter, page domain.PageQuery) ([]*ProductResponse, int64, error) {
	items, total, err := u.repo.List(ctx, filter, page)
	if err != nil {
		return nil, 0, err
	}
	categories, attrs, levels, err := u.loadSummaries(ctx, items)
	if err != nil {
		return nil, 0, err
	}
	out := make([]*ProductResponse, len(items))
	for i, item := range items {
		out[i] = ToProductResponse(item, categories, attrs, levels)
	}
	return out, total, nil
}

func (u *productUsecase) GetLookup(ctx context.Context, filter domain.ProductFilter, page domain.PageQuery) ([]*domain.ProductLookup, int64, error) {
	return u.repo.GetLookup(ctx, filter, page)
}

func (u *productUsecase) GetByID(ctx context.Context, id string) (*ProductResponse, error) {
	item, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	categories, attrs, levels, err := u.loadSummaries(ctx, []*domain.Product{item})
	if err != nil {
		return nil, err
	}
	return ToProductResponse(item, categories, attrs, levels), nil
}

func (u *productUsecase) Create(ctx context.Context, input CreateProductInput) (*ProductResponse, error) {
	uom := strings.ToLower(strings.TrimSpace(input.UOM))
	if !domain.IsValidUOM(uom) {
		return nil, domain.ErrInvalidUOM
	}

	exists, err := u.categoryReader.Exists(ctx, input.CategoryID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, domain.ErrCategoryNotFound
	}

	sku := strings.TrimSpace(input.SKU)
	if _, err := u.repo.GetBySKU(ctx, sku); err == nil {
		return nil, domain.ErrProductSKUAlreadyExists
	}

	var basePriceAmount int64
	if input.BasePrice != nil {
		basePriceAmount = *input.BasePrice
	}
	basePrice, err := money.New(basePriceAmount, "IDR")
	if err != nil {
		return nil, domain.ErrInvalidPriceAmount
	}

	if len(input.Variants) == 0 {
		return nil, domain.ErrAtLeastOneVariantRequired
	}

	product := domain.NewProduct(input.ID, input.CategoryID, input.Name, sku, uom, basePrice, 0)
	variants, err := u.buildAndValidateVariants(ctx, product.ID, input.Variants)
	if err != nil {
		return nil, err
	}
	product.Variants = variants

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
				if err := u.repo.ShiftSequence(txCtx, product.ID, maxSeq+1, *input.Sequence); err != nil {
					return err
				}
			}
			seq = *input.Sequence
		}
		product.Sequence = seq
		return u.repo.Create(txCtx, product)
	}); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "product created", slog.String("product_id", product.ID), slog.String("sku", product.SKU))
	return u.GetByID(ctx, product.ID)
}

func (u *productUsecase) Update(ctx context.Context, id string, input UpdateProductInput) (*ProductResponse, error) {
	var updatedVariants []domain.ProductVariant

	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if input.Sequence != nil {
			if err := u.repo.AcquireSequenceLock(txCtx); err != nil {
				return err
			}
		}

		product, err := u.repo.GetByID(txCtx, id)
		if err != nil {
			return err
		}

		if input.CategoryID != nil {
			catID := strings.TrimSpace(*input.CategoryID)
			exists, err := u.categoryReader.Exists(txCtx, catID)
			if err != nil {
				return err
			}
			if !exists {
				return domain.ErrCategoryNotFound
			}
			product.CategoryID = catID
		}

		if input.Name != nil {
			product.Name = strings.TrimSpace(*input.Name)
		}

		if input.SKU != nil {
			sku := strings.TrimSpace(*input.SKU)
			if sku != product.SKU {
				if existing, err := u.repo.GetBySKU(txCtx, sku); err == nil && existing != nil && existing.ID != product.ID {
					return domain.ErrProductSKUAlreadyExists
				}
				product.SKU = sku
			}
		}

		if input.UOM != nil {
			uom := strings.ToLower(strings.TrimSpace(*input.UOM))
			if !domain.IsValidUOM(uom) {
				return domain.ErrInvalidUOM
			}
			product.UOM = uom
		}

		if input.BasePrice != nil {
			bp, err := money.New(*input.BasePrice, "IDR")
			if err != nil {
				return domain.ErrInvalidPriceAmount
			}
			product.BasePrice = bp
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
			if newSeq != product.Sequence {
				if err := u.repo.ShiftSequence(txCtx, product.ID, product.Sequence, newSeq); err != nil {
					return err
				}
				product.Sequence = newSeq
			}
		}

		if input.Variants != nil {
			if len(input.Variants) == 0 {
				return domain.ErrAtLeastOneVariantRequired
			}
			updatedVariants, err = u.buildAndValidateVariants(txCtx, product.ID, input.Variants)
			if err != nil {
				return err
			}
		}

		if err := u.repo.Update(txCtx, product); err != nil {
			return err
		}
		if input.Variants != nil {
			if err := u.repo.ReplaceVariants(txCtx, product.ID, updatedVariants); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "product updated", slog.String("product_id", id))
	return u.GetByID(ctx, id)
}

func (u *productUsecase) Delete(ctx context.Context, id string) error {
	if _, err := u.repo.GetByID(ctx, id); err != nil {
		return err
	}
	if err := u.runTx(ctx, func(txCtx context.Context) error {
		return u.repo.Delete(txCtx, id)
	}); err != nil {
		return err
	}
	u.log.InfoContext(ctx, "product deleted", slog.String("product_id", id))
	return nil
}

func (u *productUsecase) SetSequence(ctx context.Context, id string, sequence int) (*ProductResponse, error) {
	if sequence < 1 {
		return nil, domain.ErrInvalidSequence
	}

	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if err := u.repo.AcquireSequenceLock(txCtx); err != nil {
			return err
		}
		product, err := u.repo.GetByID(txCtx, id)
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
		if newSeq == product.Sequence {
			return nil
		}
		if err := u.repo.ShiftSequence(txCtx, product.ID, product.Sequence, newSeq); err != nil {
			return err
		}
		product.Sequence = newSeq
		return u.repo.Update(txCtx, product)
	}); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "product sequence updated", slog.String("product_id", id), slog.Int("sequence", sequence))
	return u.GetByID(ctx, id)
}

func (u *productUsecase) Reorder(ctx context.Context, items []domain.ReorderItem) error {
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
	u.log.InfoContext(ctx, "products reordered", slog.Int("count", len(items)))
	return nil
}

func (u *productUsecase) CreateVariant(ctx context.Context, productID string, input VariantInput) (*ProductVariantResponse, error) {
	if _, err := u.repo.GetByID(ctx, productID); err != nil {
		return nil, err
	}

	variants, err := u.buildAndValidateVariants(ctx, productID, []VariantInput{input})
	if err != nil {
		return nil, err
	}
	variant := variants[0]
	// Preserve caller's explicit IsDefault on single-variant creation.
	variant.IsDefault = input.IsDefault

	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if variant.IsDefault {
			if err := u.repo.ClearDefaultVariants(txCtx, productID, variant.ID); err != nil {
				return err
			}
		}
		return u.repo.CreateVariant(txCtx, &variant)
	}); err != nil {
		return nil, err
	}

	created, err := u.repo.GetVariantByID(ctx, productID, variant.ID)
	if err != nil {
		return nil, err
	}
	_, attrs, levels, err := u.loadVariantSummaries(ctx, []domain.ProductVariant{*created})
	if err != nil {
		return nil, err
	}
	resp := ToVariantResponse(created, attrs, levels)
	return &resp, nil
}

func (u *productUsecase) UpdateVariant(ctx context.Context, productID, variantID string, input VariantInput) (*ProductVariantResponse, error) {
	if _, err := u.repo.GetVariantByID(ctx, productID, variantID); err != nil {
		return nil, err
	}

	input.ID = variantID
	variants, err := u.buildAndValidateVariants(ctx, productID, []VariantInput{input})
	if err != nil {
		return nil, err
	}
	variant := variants[0]
	variant.IsDefault = input.IsDefault

	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if variant.IsDefault {
			if err := u.repo.ClearDefaultVariants(txCtx, productID, variant.ID); err != nil {
				return err
			}
		}
		return u.repo.UpdateVariant(txCtx, &variant)
	}); err != nil {
		return nil, err
	}

	updated, err := u.repo.GetVariantByID(ctx, productID, variant.ID)
	if err != nil {
		return nil, err
	}
	_, attrs, levels, err := u.loadVariantSummaries(ctx, []domain.ProductVariant{*updated})
	if err != nil {
		return nil, err
	}
	resp := ToVariantResponse(updated, attrs, levels)
	return &resp, nil
}

func (u *productUsecase) DeleteVariant(ctx context.Context, productID, variantID string) error {
	product, err := u.repo.GetByID(ctx, productID)
	if err != nil {
		return err
	}
	if len(product.Variants) <= 1 {
		return domain.ErrAtLeastOneVariantRequired
	}
	if err := u.runTx(ctx, func(txCtx context.Context) error {
		return u.repo.DeleteVariant(txCtx, productID, variantID)
	}); err != nil {
		return err
	}
	u.log.InfoContext(ctx, "product variant deleted", slog.String("product_id", productID), slog.String("variant_id", variantID))
	return nil
}

func (u *productUsecase) CheckPrice(ctx context.Context, input CheckPriceInput) (*CheckPriceResponse, error) {
	if input.Qty < 1 {
		return nil, domain.ErrInvalidPriceTierRange
	}
	exists, err := u.levelReader.Exists(ctx, input.CustomerLevelID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, domain.ErrCustomerLevelNotFound
	}

	tier, variant, err := u.repo.FindMatchingPriceTier(ctx, input.VariantID, input.CustomerLevelID, input.Qty)
	if err != nil {
		return nil, err
	}

	unitPrice, err := tier.PricePerUnit.Add(variant.AdditionalCost)
	if err != nil {
		return nil, err
	}

	return &CheckPriceResponse{
		ProductVariantID: variant.ID,
		CustomerLevelID:  input.CustomerLevelID,
		Qty:              input.Qty,
		TierPrice:        tier.PricePerUnit.Amount(),
		AdditionalCost:   variant.AdditionalCost.Amount(),
		UnitPrice:        unitPrice.Amount(),
		Currency:         unitPrice.Currency(),
	}, nil
}

func (u *productUsecase) buildAndValidateVariants(ctx context.Context, productID string, inputs []VariantInput) ([]domain.ProductVariant, error) {
	attrIDs := make([]string, 0)
	levelIDs := make([]string, 0)
	defaultCount := 0

	for _, v := range inputs {
		if v.IsDefault {
			defaultCount++
		}
		for _, a := range v.Attributes {
			if strings.TrimSpace(a.AttributeID) != "" {
				attrIDs = append(attrIDs, strings.TrimSpace(a.AttributeID))
			}
		}
		for _, t := range v.PriceTiers {
			if strings.TrimSpace(t.CustomerLevelID) != "" {
				levelIDs = append(levelIDs, strings.TrimSpace(t.CustomerLevelID))
			}
		}
	}

	if defaultCount > 1 {
		return nil, domain.ErrMultipleDefaultVariants
	}

	attrSummaries := map[string]domain.AttributeSummary{}
	if len(attrIDs) > 0 && u.attrReader != nil {
		var err error
		attrSummaries, err = u.attrReader.GetByIDs(ctx, uniqueStrings(attrIDs))
		if err != nil {
			return nil, err
		}
	}

	levelSummaries := map[string]domain.CustomerLevelSummary{}
	if len(levelIDs) > 0 && u.levelReader != nil {
		var err error
		levelSummaries, err = u.levelReader.GetByIDs(ctx, uniqueStrings(levelIDs))
		if err != nil {
			return nil, err
		}
	}

	out := make([]domain.ProductVariant, len(inputs))
	for i, vIn := range inputs {
		var addCostAmount int64
		if vIn.AdditionalCost != nil {
			addCostAmount = *vIn.AdditionalCost
		}
		addCost, err := money.New(addCostAmount, "IDR")
		if err != nil {
			return nil, domain.ErrInvalidPriceAmount
		}

		isDefault := vIn.IsDefault
		if defaultCount == 0 && i == 0 {
			isDefault = true
		}

		variant := domain.NewProductVariant(vIn.ID, productID, vIn.VariantName, addCost, isDefault)

		attrs := make([]domain.ProductAttributeValue, len(vIn.Attributes))
		for j, aIn := range vIn.Attributes {
			attrID := strings.TrimSpace(aIn.AttributeID)
			summary, ok := attrSummaries[attrID]
			if !ok {
				return nil, domain.ErrInvalidAttribute
			}

			val := strings.TrimSpace(aIn.Value)
			var optID *string
			if summary.ValueType == "options" {
				if aIn.AttributeOptionID == nil || strings.TrimSpace(*aIn.AttributeOptionID) == "" {
					return nil, domain.ErrInvalidAttributeOption
				}
				cleanOptID := strings.TrimSpace(*aIn.AttributeOptionID)
				optSummary, optOK := summary.Options[cleanOptID]
				if !optOK {
					return nil, domain.ErrInvalidAttributeOption
				}
				optID = &cleanOptID
				val = optSummary.Value
			} else if val == "" {
				return nil, domain.ErrAttributeValueRequired
			}

			attrs[j] = *domain.NewProductAttributeValue(aIn.ID, variant.ID, attrID, optID, val)
		}
		variant.Attributes = attrs

		tiers := make([]domain.PriceTier, len(vIn.PriceTiers))
		tiersByLevel := make(map[string][]domain.PriceTier)
		for j, tIn := range vIn.PriceTiers {
			lvlID := strings.TrimSpace(tIn.CustomerLevelID)
			if _, ok := levelSummaries[lvlID]; !ok {
				return nil, domain.ErrCustomerLevelNotFound
			}
			if tIn.MinQty < 1 || (tIn.MaxQty != nil && *tIn.MaxQty < tIn.MinQty) {
				return nil, domain.ErrInvalidPriceTierRange
			}
			pricePerUnit, err := money.New(tIn.PricePerUnit, "IDR")
			if err != nil {
				return nil, domain.ErrInvalidPriceAmount
			}

			tier := *domain.NewPriceTier(tIn.ID, variant.ID, lvlID, tIn.MinQty, tIn.MaxQty, pricePerUnit)
			tiers[j] = tier
			tiersByLevel[lvlID] = append(tiersByLevel[lvlID], tier)
		}

		for _, lvlTiers := range tiersByLevel {
			if hasOverlappingTiers(lvlTiers) {
				return nil, domain.ErrPriceTierOverlap
			}
		}

		variant.PriceTiers = tiers
		out[i] = *variant
	}

	return out, nil
}

func hasOverlappingTiers(tiers []domain.PriceTier) bool {
	if len(tiers) <= 1 {
		return false
	}
	sorted := make([]domain.PriceTier, len(tiers))
	copy(sorted, tiers)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].MinQty < sorted[j].MinQty
	})
	for i := 0; i < len(sorted)-1; i++ {
		curr := sorted[i]
		next := sorted[i+1]
		if curr.MaxQty == nil || *curr.MaxQty >= next.MinQty {
			return true
		}
	}
	return false
}

func (u *productUsecase) loadSummaries(ctx context.Context, products []*domain.Product) (
	map[string]domain.CategorySummary,
	map[string]domain.AttributeSummary,
	map[string]domain.CustomerLevelSummary,
	error,
) {
	catIDs := make([]string, 0, len(products))
	allVariants := make([]domain.ProductVariant, 0)
	for _, p := range products {
		catIDs = append(catIDs, p.CategoryID)
		allVariants = append(allVariants, p.Variants...)
	}

	categories := map[string]domain.CategorySummary{}
	if len(catIDs) > 0 && u.categoryReader != nil {
		var err error
		categories, err = u.categoryReader.GetByIDs(ctx, uniqueStrings(catIDs))
		if err != nil {
			return nil, nil, nil, err
		}
	}

	_, attrs, levels, err := u.loadVariantSummaries(ctx, allVariants)
	if err != nil {
		return nil, nil, nil, err
	}
	return categories, attrs, levels, nil
}

func (u *productUsecase) loadVariantSummaries(ctx context.Context, variants []domain.ProductVariant) (
	map[string]domain.CategorySummary,
	map[string]domain.AttributeSummary,
	map[string]domain.CustomerLevelSummary,
	error,
) {
	attrIDs := make([]string, 0)
	levelIDs := make([]string, 0)
	for _, v := range variants {
		for _, a := range v.Attributes {
			attrIDs = append(attrIDs, a.AttributeID)
		}
		for _, t := range v.PriceTiers {
			levelIDs = append(levelIDs, t.CustomerLevelID)
		}
	}

	attrs := map[string]domain.AttributeSummary{}
	if len(attrIDs) > 0 && u.attrReader != nil {
		var err error
		attrs, err = u.attrReader.GetByIDs(ctx, uniqueStrings(attrIDs))
		if err != nil {
			return nil, nil, nil, err
		}
	}

	levels := map[string]domain.CustomerLevelSummary{}
	if len(levelIDs) > 0 && u.levelReader != nil {
		var err error
		levels, err = u.levelReader.GetByIDs(ctx, uniqueStrings(levelIDs))
		if err != nil {
			return nil, nil, nil, err
		}
	}

	return nil, attrs, levels, nil
}

func uniqueStrings(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			out = append(out, s)
		}
	}
	return out
}

func (u *productUsecase) runTx(ctx context.Context, fn func(context.Context) error) error {
	if u.txManager == nil {
		return fn(ctx)
	}
	return u.txManager.Execute(ctx, fn)
}
