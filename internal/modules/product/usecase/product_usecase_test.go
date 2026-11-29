package usecase

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/product/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/money"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
)

type mockProductRepo struct {
	products map[string]*domain.Product
	bySKU    map[string]*domain.Product
	maxSeq   int
}

func newMockProductRepo() *mockProductRepo {
	return &mockProductRepo{
		products: make(map[string]*domain.Product),
		bySKU:    make(map[string]*domain.Product),
	}
}

func (m *mockProductRepo) List(_ context.Context, _ domain.ProductFilter, _ domain.PageQuery) ([]*domain.Product, int64, error) {
	out := make([]*domain.Product, 0, len(m.products))
	for _, p := range m.products {
		out = append(out, p)
	}
	return out, int64(len(out)), nil
}

func (m *mockProductRepo) GetLookup(_ context.Context, _ domain.ProductFilter, _ domain.PageQuery) ([]*domain.ProductLookup, int64, error) {
	out := make([]*domain.ProductLookup, 0, len(m.products))
	for _, p := range m.products {
		out = append(out, &domain.ProductLookup{
			ID:         p.ID,
			CategoryID: p.CategoryID,
			Name:       p.Name,
			SKU:        p.SKU,
			UOM:        p.UOM,
			Sequence:   p.Sequence,
		})
	}
	return out, int64(len(out)), nil
}

func (m *mockProductRepo) GetByID(_ context.Context, id string) (*domain.Product, error) {
	p, ok := m.products[id]
	if !ok {
		return nil, domain.ErrProductNotFound
	}
	return p, nil
}

func (m *mockProductRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.Product, error) {
	out := make([]*domain.Product, 0, len(ids))
	for _, id := range ids {
		if p, ok := m.products[id]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

func (m *mockProductRepo) GetBySKU(_ context.Context, sku string) (*domain.Product, error) {
	p, ok := m.bySKU[sku]
	if !ok {
		return nil, domain.ErrProductNotFound
	}
	return p, nil
}

func (m *mockProductRepo) Create(_ context.Context, p *domain.Product) error {
	m.products[p.ID] = p
	m.bySKU[p.SKU] = p
	if p.Sequence > m.maxSeq {
		m.maxSeq = p.Sequence
	}
	return nil
}

func (m *mockProductRepo) Update(_ context.Context, p *domain.Product) error {
	if _, ok := m.products[p.ID]; !ok {
		return domain.ErrProductNotFound
	}
	m.products[p.ID] = p
	m.bySKU[p.SKU] = p
	return nil
}

func (m *mockProductRepo) ReplaceVariants(_ context.Context, productID string, variants []domain.ProductVariant) error {
	p, ok := m.products[productID]
	if !ok {
		return domain.ErrProductNotFound
	}
	p.Variants = variants
	return nil
}

func (m *mockProductRepo) Delete(_ context.Context, id string) error {
	p, ok := m.products[id]
	if !ok {
		return domain.ErrProductNotFound
	}
	delete(m.bySKU, p.SKU)
	delete(m.products, id)
	return nil
}

func (m *mockProductRepo) AcquireSequenceLock(_ context.Context) error { return nil }
func (m *mockProductRepo) GetMaxSequence(_ context.Context) (int, error) { return m.maxSeq, nil }
func (m *mockProductRepo) ShiftSequence(_ context.Context, _ string, _, _ int) error { return nil }
func (m *mockProductRepo) Reorder(_ context.Context, items []domain.ReorderItem) error {
	for _, item := range items {
		p, ok := m.products[item.ID]
		if !ok {
			return domain.ErrProductNotFound
		}
		p.Sequence = item.Sequence
	}
	return nil
}

func (m *mockProductRepo) GetVariantByID(_ context.Context, productID, variantID string) (*domain.ProductVariant, error) {
	p, ok := m.products[productID]
	if !ok {
		return nil, domain.ErrVariantNotFound
	}
	for i := range p.Variants {
		if p.Variants[i].ID == variantID {
			v := p.Variants[i]
			return &v, nil
		}
	}
	return nil, domain.ErrVariantNotFound
}

func (m *mockProductRepo) CreateVariant(_ context.Context, variant *domain.ProductVariant) error {
	p, ok := m.products[variant.ProductID]
	if !ok {
		return domain.ErrProductNotFound
	}
	p.Variants = append(p.Variants, *variant)
	return nil
}

func (m *mockProductRepo) UpdateVariant(_ context.Context, variant *domain.ProductVariant) error {
	p, ok := m.products[variant.ProductID]
	if !ok {
		return domain.ErrProductNotFound
	}
	for i := range p.Variants {
		if p.Variants[i].ID == variant.ID {
			p.Variants[i] = *variant
			return nil
		}
	}
	return domain.ErrVariantNotFound
}

func (m *mockProductRepo) DeleteVariant(_ context.Context, productID, variantID string) error {
	p, ok := m.products[productID]
	if !ok {
		return domain.ErrProductNotFound
	}
	for i := range p.Variants {
		if p.Variants[i].ID == variantID {
			p.Variants = append(p.Variants[:i], p.Variants[i+1:]...)
			return nil
		}
	}
	return domain.ErrVariantNotFound
}

func (m *mockProductRepo) ClearDefaultVariants(_ context.Context, productID, exceptVariantID string) error {
	p, ok := m.products[productID]
	if !ok {
		return nil
	}
	for i := range p.Variants {
		if p.Variants[i].ID != exceptVariantID {
			p.Variants[i].IsDefault = false
		}
	}
	return nil
}

func (m *mockProductRepo) FindMatchingPriceTier(_ context.Context, variantID, customerLevelID string, qty int) (*domain.PriceTier, *domain.ProductVariant, error) {
	for _, p := range m.products {
		for i := range p.Variants {
			v := &p.Variants[i]
			if v.ID != variantID {
				continue
			}
			for j := range v.PriceTiers {
				t := &v.PriceTiers[j]
				if t.CustomerLevelID == customerLevelID && t.MinQty <= qty && (t.MaxQty == nil || *t.MaxQty >= qty) {
					return t, v, nil
				}
			}
			return nil, nil, domain.ErrPriceTierNotFound
		}
	}
	return nil, nil, domain.ErrVariantNotFound
}

func (m *mockProductRepo) FindActiveProductsByOptionIDs(_ context.Context, _ []string) ([]domain.AffectedProductRef, error) {
	return nil, nil
}
func (m *mockProductRepo) CascadeSoftDeleteByOptionIDs(_ context.Context, _ []string) error { return nil }
func (m *mockProductRepo) SyncAttributeOptionValues(_ context.Context, _ map[string]string) error {
	return nil
}

type mockCatReader struct{ exists bool }

func (m mockCatReader) Exists(_ context.Context, _ string) (bool, error) { return m.exists, nil }
func (m mockCatReader) GetByIDs(_ context.Context, ids []string) (map[string]domain.CategorySummary, error) {
	out := make(map[string]domain.CategorySummary, len(ids))
	for _, id := range ids {
		out[id] = domain.CategorySummary{ID: id, Name: "Print A3+"}
	}
	return out, nil
}

type mockAttrReader struct {
	data map[string]domain.AttributeSummary
}

func (m mockAttrReader) GetByIDs(_ context.Context, _ []string) (map[string]domain.AttributeSummary, error) {
	return m.data, nil
}

type mockLevelReader struct {
	exists bool
	data   map[string]domain.CustomerLevelSummary
}

func (m mockLevelReader) Exists(_ context.Context, _ string) (bool, error) { return m.exists, nil }
func (m mockLevelReader) GetByIDs(_ context.Context, _ []string) (map[string]domain.CustomerLevelSummary, error) {
	return m.data, nil
}

func TestProductUsecase_CreateAndCheckPrice(t *testing.T) {
	repo := newMockProductRepo()
	attrID := "11111111-1111-4111-8111-111111111111"
	optID := "22222222-2222-4222-8222-222222222222"
	levelID := "33333333-3333-4333-8333-333333333333"
	catID := "44444444-4444-4444-8444-444444444444"

	uc := NewProductUsecase(
		repo,
		mockCatReader{exists: true},
		mockAttrReader{data: map[string]domain.AttributeSummary{
			attrID: {
				ID:        attrID,
				Name:      "Bahan",
				Code:      "bahan",
				ValueType: "options",
				Options: map[string]domain.AttributeOptionSummary{
					optID: {ID: optID, Value: "Art Paper 260gr"},
				},
			},
		}},
		mockLevelReader{
			exists: true,
			data: map[string]domain.CustomerLevelSummary{
				levelID: {ID: levelID, Name: "End User"},
			},
		},
		nil,
		slog.New(slog.DiscardHandler),
	)

	res, err := uc.Create(context.Background(), CreateProductInput{
		CategoryID: catID,
		Name:       "Stiker A3+",
		SKU:        "STK-A3",
		UOM:        "pcs",
		Variants: []VariantInput{
			{
				VariantName: "Art Paper 260gr",
				Attributes: []AttributeValueInput{
					{AttributeID: attrID, AttributeOptionID: ptr.Ptr(optID), Value: "ignored"},
				},
				PriceTiers: []PriceTierInput{
					{CustomerLevelID: levelID, MinQty: 1, MaxQty: ptr.Ptr(10), PricePerUnit: 5000},
					{CustomerLevelID: levelID, MinQty: 11, MaxQty: nil, PricePerUnit: 4000},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(res.Variants) != 1 || !res.Variants[0].IsDefault {
		t.Fatalf("expected 1 default variant, got %+v", res.Variants)
	}
	if res.Variants[0].Attributes[0].Value != "Art Paper 260gr" {
		t.Fatalf("expected canonical option value, got %q", res.Variants[0].Attributes[0].Value)
	}

	price, err := uc.CheckPrice(context.Background(), CheckPriceInput{
		VariantID:       res.Variants[0].ID,
		CustomerLevelID: levelID,
		Qty:             15,
	})
	if err != nil {
		t.Fatalf("expected price check success, got %v", err)
	}
	if price.UnitPrice != 4000 {
		t.Fatalf("expected unit price 4000, got %d", price.UnitPrice)
	}
}

func TestProductUsecase_OverlappingPriceTiers(t *testing.T) {
	repo := newMockProductRepo()
	levelID := "33333333-3333-4333-8333-333333333333"
	catID := "44444444-4444-4444-8444-444444444444"

	uc := NewProductUsecase(
		repo,
		mockCatReader{exists: true},
		mockAttrReader{data: map[string]domain.AttributeSummary{}},
		mockLevelReader{exists: true, data: map[string]domain.CustomerLevelSummary{levelID: {ID: levelID, Name: "End User"}}},
		nil,
		slog.New(slog.DiscardHandler),
	)

	_, err := uc.Create(context.Background(), CreateProductInput{
		CategoryID: catID,
		Name:       "Banner",
		SKU:        "BNR-1",
		UOM:        "m2",
		Variants: []VariantInput{
			{
				VariantName: "Default",
				PriceTiers: []PriceTierInput{
					{CustomerLevelID: levelID, MinQty: 1, MaxQty: ptr.Ptr(10), PricePerUnit: 25000},
					{CustomerLevelID: levelID, MinQty: 10, MaxQty: ptr.Ptr(20), PricePerUnit: 20000},
				},
			},
		},
	})
	if !errors.Is(err, domain.ErrPriceTierOverlap) {
		t.Fatalf("expected ErrPriceTierOverlap, got %v", err)
	}
}

func TestProductUsecase_DeleteLastVariantBlocked(t *testing.T) {
	repo := newMockProductRepo()
	p := domain.NewProduct("p1", "c1", "Poster", "PST-1", "pcs", money.IDR(0), 1)
	v := *domain.NewProductVariant("v1", "p1", "Default", money.IDR(0), true)
	p.Variants = []domain.ProductVariant{v}
	_ = repo.Create(context.Background(), p)

	uc := NewProductUsecase(repo, mockCatReader{exists: true}, nil, nil, nil, nil)
	err := uc.DeleteVariant(context.Background(), "p1", "v1")
	if !errors.Is(err, domain.ErrAtLeastOneVariantRequired) {
		t.Fatalf("expected ErrAtLeastOneVariantRequired, got %v", err)
	}
}
