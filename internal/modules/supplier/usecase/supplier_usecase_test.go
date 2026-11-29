package usecase_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/supplier/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/supplier/usecase"
)

type mockSupplierRepo struct {
	byID map[string]*domain.Supplier
}

func newMockSupplierRepo() *mockSupplierRepo {
	return &mockSupplierRepo{byID: make(map[string]*domain.Supplier)}
}

func (m *mockSupplierRepo) List(_ context.Context, _ domain.SupplierFilter, _ domain.PageQuery) ([]*domain.Supplier, int64, error) {
	return nil, 0, nil
}
func (m *mockSupplierRepo) GetLookup(_ context.Context, _ domain.SupplierFilter, _ domain.PageQuery) ([]*domain.SupplierLookup, int64, error) {
	return nil, 0, nil
}
func (m *mockSupplierRepo) GetByID(_ context.Context, id string) (*domain.Supplier, error) {
	s, ok := m.byID[id]
	if !ok {
		return nil, domain.ErrSupplierNotFound
	}
	return s, nil
}
func (m *mockSupplierRepo) GetByIDs(_ context.Context, _ []string) ([]*domain.Supplier, error) {
	return nil, nil
}
func (m *mockSupplierRepo) Create(_ context.Context, s *domain.Supplier) error {
	m.byID[s.ID] = s
	return nil
}
func (m *mockSupplierRepo) Update(_ context.Context, s *domain.Supplier) error {
	m.byID[s.ID] = s
	return nil
}
func (m *mockSupplierRepo) AcquireSequenceLock(_ context.Context) error {
	return nil
}
func (m *mockSupplierRepo) GetMaxSequence(_ context.Context) (int, error) {
	maxSeq := 0
	for _, s := range m.byID {
		if s.Sequence > maxSeq {
			maxSeq = s.Sequence
		}
	}
	return maxSeq, nil
}
func (m *mockSupplierRepo) ShiftSequence(_ context.Context, id string, oldSeq, newSeq int) error {
	for _, s := range m.byID {
		if s.ID == id {
			continue
		}
		if newSeq < oldSeq && s.Sequence >= newSeq && s.Sequence < oldSeq {
			s.Sequence++
		} else if newSeq > oldSeq && s.Sequence > oldSeq && s.Sequence <= newSeq {
			s.Sequence--
		}
	}
	return nil
}
func (m *mockSupplierRepo) ShiftAfterDelete(_ context.Context, deletedSeq int) error {
	for _, s := range m.byID {
		if s.Sequence > deletedSeq {
			s.Sequence--
		}
	}
	return nil
}
func (m *mockSupplierRepo) BulkUpdateSequence(_ context.Context, items []domain.ReorderItem) error {
	for _, it := range items {
		s, ok := m.byID[it.ID]
		if !ok {
			return domain.ErrSupplierNotFound
		}
		s.Sequence = it.Sequence
	}
	return nil
}
func (m *mockSupplierRepo) Delete(_ context.Context, id string) error {
	delete(m.byID, id)
	return nil
}

func TestSupplierUsecase_AutoAppendShiftBoundsAndDelete(t *testing.T) {
	repo := newMockSupplierRepo()
	uc := usecase.NewSupplierUsecase(repo, nil, slog.New(slog.DiscardHandler))

	s1, _ := uc.Create(context.Background(), usecase.CreateSupplierInput{ID: "1", Name: "Supplier A"})
	s2, _ := uc.Create(context.Background(), usecase.CreateSupplierInput{ID: "2", Name: "Supplier B"})
	s3, _ := uc.Create(context.Background(), usecase.CreateSupplierInput{ID: "3", Name: "Supplier C"})
	if s1.Sequence != 1 || s2.Sequence != 2 || s3.Sequence != 3 {
		t.Fatalf("expected auto-append 1..3, got %d,%d,%d", s1.Sequence, s2.Sequence, s3.Sequence)
	}

	if _, err := uc.SetSequence(context.Background(), "1", 0); !errors.Is(err, domain.ErrInvalidSequence) {
		t.Fatalf("expected ErrInvalidSequence, got %v", err)
	}
	if _, err := uc.SetSequence(context.Background(), "1", 10); !errors.Is(err, domain.ErrSequenceOutOfBounds) {
		t.Fatalf("expected ErrSequenceOutOfBounds, got %v", err)
	}

	if _, err := uc.SetSequence(context.Background(), "3", 1); err != nil {
		t.Fatalf("SetSequence(3->1) failed: %v", err)
	}
	if repo.byID["3"].Sequence != 1 || repo.byID["1"].Sequence != 2 || repo.byID["2"].Sequence != 3 {
		t.Fatalf("unexpected sequences after move 3->1: 1=%d 2=%d 3=%d",
			repo.byID["1"].Sequence, repo.byID["2"].Sequence, repo.byID["3"].Sequence)
	}

	if err := uc.Delete(context.Background(), "3"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if repo.byID["1"].Sequence != 1 || repo.byID["2"].Sequence != 2 {
		t.Fatalf("unexpected sequences after delete: 1=%d 2=%d", repo.byID["1"].Sequence, repo.byID["2"].Sequence)
	}
}
