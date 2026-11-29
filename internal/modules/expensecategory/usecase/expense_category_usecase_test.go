package usecase

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/expensecategory/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
)

type mockExpenseCategoryRepo struct {
	items  map[string]*domain.ExpenseCategory
	maxSeq int
}

func newMockExpenseCategoryRepo() *mockExpenseCategoryRepo {
	return &mockExpenseCategoryRepo{items: make(map[string]*domain.ExpenseCategory)}
}

func (m *mockExpenseCategoryRepo) List(_ context.Context, _ domain.ExpenseCategoryFilter, _ domain.PageQuery) ([]*domain.ExpenseCategory, int64, error) {
	out := make([]*domain.ExpenseCategory, 0, len(m.items))
	for _, item := range m.items {
		out = append(out, item)
	}
	return out, int64(len(out)), nil
}
func (m *mockExpenseCategoryRepo) GetLookup(_ context.Context, _ domain.ExpenseCategoryFilter, _ domain.PageQuery) ([]*domain.ExpenseCategoryLookup, int64, error) {
	return nil, 0, nil
}
func (m *mockExpenseCategoryRepo) GetByID(_ context.Context, id string) (*domain.ExpenseCategory, error) {
	item, ok := m.items[id]
	if !ok {
		return nil, domain.ErrExpenseCategoryNotFound
	}
	return item, nil
}
func (m *mockExpenseCategoryRepo) GetByIDs(_ context.Context, ids []string) ([]*domain.ExpenseCategory, error) {
	return nil, nil
}
func (m *mockExpenseCategoryRepo) Create(_ context.Context, ec *domain.ExpenseCategory) error {
	m.items[ec.ID] = ec
	if ec.Sequence > m.maxSeq {
		m.maxSeq = ec.Sequence
	}
	return nil
}
func (m *mockExpenseCategoryRepo) Update(_ context.Context, ec *domain.ExpenseCategory) error {
	m.items[ec.ID] = ec
	return nil
}
func (m *mockExpenseCategoryRepo) Delete(_ context.Context, id string) error {
	delete(m.items, id)
	return nil
}
func (m *mockExpenseCategoryRepo) AcquireSequenceLock(_ context.Context) error           { return nil }
func (m *mockExpenseCategoryRepo) GetMaxSequence(_ context.Context) (int, error)         { return m.maxSeq, nil }
func (m *mockExpenseCategoryRepo) ShiftSequence(_ context.Context, _ string, _, _ int) error { return nil }
func (m *mockExpenseCategoryRepo) Reorder(_ context.Context, items []domain.ReorderItem) error {
	for _, it := range items {
		if item, ok := m.items[it.ID]; ok {
			item.Sequence = it.Sequence
		}
	}
	return nil
}

type mockProdCatReader struct{ exists bool }

func (m mockProdCatReader) Exists(_ context.Context, _ string) (bool, error) { return m.exists, nil }
func (m mockProdCatReader) GetByIDs(_ context.Context, ids []string) (map[string]domain.ProductCategorySummary, error) {
	out := make(map[string]domain.ProductCategorySummary, len(ids))
	for _, id := range ids {
		out[id] = domain.ProductCategorySummary{ID: id, Name: "Outdoor Banner"}
	}
	return out, nil
}

func TestExpenseCategoryUsecase_Create(t *testing.T) {
	repo := newMockExpenseCategoryRepo()
	uc := NewExpenseCategoryUsecase(repo, mockProdCatReader{exists: true}, nil, slog.New(slog.DiscardHandler))

	// PRODUCTION without product_category_id (optional) -> allowed
	res1, err := uc.Create(context.Background(), CreateExpenseCategoryInput{
		Name:  "Tinta",
		Group: "production",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if res1.Group != domain.GroupProduction || res1.Sequence != 1 {
		t.Fatalf("unexpected result: %+v", res1)
	}

	// OPERATIONAL with product_category_id -> cleared to nil
	res2, err := uc.Create(context.Background(), CreateExpenseCategoryInput{
		Name:              "Listrik",
		Group:             "OPERATIONAL",
		ProductCategoryID: ptr.Ptr("11111111-1111-4111-8111-111111111111"),
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if res2.ProductCategoryID != nil {
		t.Fatalf("expected product_category_id nil for OPERATIONAL, got %v", *res2.ProductCategoryID)
	}
}

func TestExpenseCategoryUsecase_InvalidGroup(t *testing.T) {
	repo := newMockExpenseCategoryRepo()
	uc := NewExpenseCategoryUsecase(repo, mockProdCatReader{exists: true}, nil, nil)

	_, err := uc.Create(context.Background(), CreateExpenseCategoryInput{
		Name:  "Other",
		Group: "INVALID",
	})
	if !errors.Is(err, domain.ErrInvalidGroup) {
		t.Fatalf("expected ErrInvalidGroup, got %v", err)
	}
}
