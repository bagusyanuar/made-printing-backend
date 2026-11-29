package usecase_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/category/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/category/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
)

type mockCategoryRepo struct {
	byID map[string]*domain.Category
}

func newMockCategoryRepo() *mockCategoryRepo {
	return &mockCategoryRepo{byID: make(map[string]*domain.Category)}
}

func (m *mockCategoryRepo) List(_ context.Context, _ domain.CategoryFilter, _ domain.PageQuery) ([]*domain.Category, int64, error) {
	return nil, 0, nil
}
func (m *mockCategoryRepo) GetLookup(_ context.Context, _ domain.CategoryFilter, _ domain.PageQuery) ([]*domain.CategoryLookup, int64, error) {
	return nil, 0, nil
}
func (m *mockCategoryRepo) GetByID(_ context.Context, id string) (*domain.Category, error) {
	c, ok := m.byID[id]
	if !ok {
		return nil, domain.ErrCategoryNotFound
	}
	return c, nil
}
func (m *mockCategoryRepo) GetByIDs(_ context.Context, _ []string) ([]*domain.Category, error) {
	return nil, nil
}
func (m *mockCategoryRepo) Create(_ context.Context, c *domain.Category) error {
	m.byID[c.ID] = c
	return nil
}
func (m *mockCategoryRepo) Update(_ context.Context, c *domain.Category) error {
	m.byID[c.ID] = c
	return nil
}
func (m *mockCategoryRepo) UpdateSPKCategory(_ context.Context, id string, spkCategoryID *string) error {
	c, ok := m.byID[id]
	if !ok {
		return domain.ErrCategoryNotFound
	}
	c.SPKCategoryID = spkCategoryID
	return nil
}
func (m *mockCategoryRepo) AcquireSequenceLock(_ context.Context) error {
	return nil
}
func (m *mockCategoryRepo) GetMaxSequence(_ context.Context) (int, error) {
	maxSeq := 0
	for _, c := range m.byID {
		if c.Sequence > maxSeq {
			maxSeq = c.Sequence
		}
	}
	return maxSeq, nil
}
func (m *mockCategoryRepo) ShiftSequence(_ context.Context, id string, oldSeq, newSeq int) error {
	for _, c := range m.byID {
		if c.ID == id {
			continue
		}
		if newSeq < oldSeq && c.Sequence >= newSeq && c.Sequence < oldSeq {
			c.Sequence++
		} else if newSeq > oldSeq && c.Sequence > oldSeq && c.Sequence <= newSeq {
			c.Sequence--
		}
	}
	return nil
}
func (m *mockCategoryRepo) ShiftAfterDelete(_ context.Context, deletedSeq int) error {
	for _, c := range m.byID {
		if c.Sequence > deletedSeq {
			c.Sequence--
		}
	}
	return nil
}
func (m *mockCategoryRepo) BulkUpdateSequence(_ context.Context, items []domain.ReorderItem) error {
	for _, it := range items {
		c, ok := m.byID[it.ID]
		if !ok {
			return domain.ErrCategoryNotFound
		}
		c.Sequence = it.Sequence
	}
	return nil
}
func (m *mockCategoryRepo) Delete(_ context.Context, id string) error {
	delete(m.byID, id)
	return nil
}

func TestCategoryUsecase_CreateAndSPKValidation(t *testing.T) {
	repo := newMockCategoryRepo()
	uc := usecase.NewCategoryUsecase(repo, nil, slog.New(slog.DiscardHandler))

	parent, err := uc.Create(context.Background(), usecase.CreateCategoryInput{
		ID:       "11111111-1111-4111-8111-111111111111",
		Name:     "Outdoor Banner",
		Sequence: ptr.Ptr(1),
	})
	if err != nil {
		t.Fatalf("Create parent failed: %v", err)
	}
	if !parent.IsProduction {
		t.Fatalf("expected default IsProduction=true")
	}

	// Self-referencing spk_category_id must fail
	if _, err := uc.SetSPKCategory(context.Background(), parent.ID, ptr.Ptr(parent.ID)); !errors.Is(err, domain.ErrSelfSPKCategory) {
		t.Fatalf("expected ErrSelfSPKCategory, got %v", err)
	}

	// Non-existent spk_category_id must fail
	if _, err := uc.SetSPKCategory(context.Background(), parent.ID, ptr.Ptr("99999999-9999-4999-8999-999999999999")); !errors.Is(err, domain.ErrInvalidSPKCategory) {
		t.Fatalf("expected ErrInvalidSPKCategory, got %v", err)
	}

	child, err := uc.Create(context.Background(), usecase.CreateCategoryInput{
		ID:            "22222222-2222-4222-8222-222222222222",
		Name:          "Flexy China",
		Sequence:      ptr.Ptr(2),
		SPKCategoryID: ptr.Ptr(parent.ID),
	})
	if err != nil {
		t.Fatalf("Create child failed: %v", err)
	}
	if child.SPKCategoryID == nil || *child.SPKCategoryID != parent.ID {
		t.Fatalf("expected SPKCategoryID=%s, got %v", parent.ID, child.SPKCategoryID)
	}

	// Reorder
	if err := uc.Reorder(context.Background(), []domain.ReorderItem{
		{ID: child.ID, Sequence: 1},
		{ID: parent.ID, Sequence: 2},
	}); err != nil {
		t.Fatalf("Reorder failed: %v", err)
	}
	if repo.byID[child.ID].Sequence != 1 || repo.byID[parent.ID].Sequence != 2 {
		t.Fatalf("unexpected sequences after reorder")
	}
}

func TestCategoryUsecase_AutoAppendShiftAndDelete(t *testing.T) {
	repo := newMockCategoryRepo()
	uc := usecase.NewCategoryUsecase(repo, nil, slog.New(slog.DiscardHandler))

	c1, _ := uc.Create(context.Background(), usecase.CreateCategoryInput{ID: "1", Name: "Cat 1"})
	c2, _ := uc.Create(context.Background(), usecase.CreateCategoryInput{ID: "2", Name: "Cat 2"})
	c3, _ := uc.Create(context.Background(), usecase.CreateCategoryInput{ID: "3", Name: "Cat 3"})
	c4, _ := uc.Create(context.Background(), usecase.CreateCategoryInput{ID: "4", Name: "Cat 4"})

	if c1.Sequence != 1 || c2.Sequence != 2 || c3.Sequence != 3 || c4.Sequence != 4 {
		t.Fatalf("expected auto-append 1..4, got %d,%d,%d,%d", c1.Sequence, c2.Sequence, c3.Sequence, c4.Sequence)
	}

	// Move Cat 4 -> 2 (Cat 2->3, Cat 3->4)
	if _, err := uc.SetSequence(context.Background(), "4", 2); err != nil {
		t.Fatalf("SetSequence up failed: %v", err)
	}
	if repo.byID["4"].Sequence != 2 || repo.byID["2"].Sequence != 3 || repo.byID["3"].Sequence != 4 || repo.byID["1"].Sequence != 1 {
		t.Fatalf("unexpected sequences after moving 4->2: 1=%d 2=%d 3=%d 4=%d",
			repo.byID["1"].Sequence, repo.byID["2"].Sequence, repo.byID["3"].Sequence, repo.byID["4"].Sequence)
	}

	// Bounds checks: moving row 1 up (0) or moving past maxSeq (99) must fail
	if _, err := uc.SetSequence(context.Background(), "1", 0); !errors.Is(err, domain.ErrInvalidSequence) {
		t.Fatalf("expected ErrInvalidSequence for sequence=0, got %v", err)
	}
	if _, err := uc.SetSequence(context.Background(), "1", 99); !errors.Is(err, domain.ErrSequenceOutOfBounds) {
		t.Fatalf("expected ErrSequenceOutOfBounds for sequence=99, got %v", err)
	}

	// Delete Cat 4 (at sequence 2) -> Cat 2 (3->2), Cat 3 (4->3)
	if err := uc.Delete(context.Background(), "4"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if repo.byID["1"].Sequence != 1 || repo.byID["2"].Sequence != 2 || repo.byID["3"].Sequence != 3 {
		t.Fatalf("unexpected sequences after delete: 1=%d 2=%d 3=%d",
			repo.byID["1"].Sequence, repo.byID["2"].Sequence, repo.byID["3"].Sequence)
	}
}
