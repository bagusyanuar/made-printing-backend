package usecase_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
)

type mockResellerRepo struct {
	byID   map[string]*domain.Reseller
	levels map[string]bool
}

func newMockResellerRepo() *mockResellerRepo {
	return &mockResellerRepo{
		byID: make(map[string]*domain.Reseller),
		levels: map[string]bool{
			domain.DefaultEndUserLevelID:  true,
			domain.DefaultResellerLevelID: true,
		},
	}
}

func (m *mockResellerRepo) List(_ context.Context, _ domain.ResellerFilter, _ domain.PageQuery) ([]*domain.Reseller, int64, error) {
	return nil, 0, nil
}
func (m *mockResellerRepo) GetLookup(_ context.Context, _ domain.ResellerFilter, _ domain.PageQuery) ([]*domain.ResellerLookup, int64, error) {
	return nil, 0, nil
}
func (m *mockResellerRepo) GetByID(_ context.Context, id string) (*domain.Reseller, error) {
	r, ok := m.byID[id]
	if !ok {
		return nil, domain.ErrResellerNotFound
	}
	return r, nil
}
func (m *mockResellerRepo) GetByIDs(_ context.Context, _ []string) ([]*domain.Reseller, error) {
	return nil, nil
}
func (m *mockResellerRepo) GetByEmail(_ context.Context, email string) (*domain.Reseller, error) {
	for _, r := range m.byID {
		if r.Email != nil && *r.Email == email {
			return r, nil
		}
	}
	return nil, domain.ErrResellerNotFound
}
func (m *mockResellerRepo) Create(_ context.Context, r *domain.Reseller) error {
	m.byID[r.ID] = r
	return nil
}
func (m *mockResellerRepo) Update(_ context.Context, r *domain.Reseller) error {
	m.byID[r.ID] = r
	return nil
}
func (m *mockResellerRepo) Delete(_ context.Context, id string) error {
	delete(m.byID, id)
	return nil
}
func (m *mockResellerRepo) CustomerLevelExists(_ context.Context, id string) (bool, error) {
	return m.levels[id], nil
}
func (m *mockResellerRepo) GetCustomerLevelLookup(_ context.Context, _ *string, _ domain.PageQuery) ([]*domain.CustomerLevelLookup, int64, error) {
	return nil, 0, nil
}

func TestResellerUsecase_CreateAndValidation(t *testing.T) {
	repo := newMockResellerRepo()
	uc := usecase.NewResellerUsecase(repo, slog.New(slog.DiscardHandler))

	// Invalid customer level
	if _, err := uc.Create(context.Background(), usecase.CreateResellerInput{
		Name:            "Biro A",
		CustomerLevelID: ptr.Ptr("99999999-9999-4999-8999-999999999999"),
	}); !errors.Is(err, domain.ErrInvalidCustomerLevel) {
		t.Fatalf("expected ErrInvalidCustomerLevel, got %v", err)
	}

	// Negative credit limit
	if _, err := uc.Create(context.Background(), usecase.CreateResellerInput{
		Name:        "Biro A",
		CreditLimit: ptr.Ptr(int64(-100)),
	}); !errors.Is(err, domain.ErrNegativeCreditLimit) {
		t.Fatalf("expected ErrNegativeCreditLimit, got %v", err)
	}

	// Valid create
	created, err := uc.Create(context.Background(), usecase.CreateResellerInput{
		Name:            "Biro Maju Jaya",
		CustomerLevelID: ptr.Ptr(domain.DefaultResellerLevelID),
		Email:           ptr.Ptr("Maju@Example.COM"),
		CreditLimit:     ptr.Ptr(int64(5000000)),
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if created.CreditLimit != 5000000 || created.CreditLimitCurrency != "IDR" {
		t.Fatalf("unexpected credit limit: %d %s", created.CreditLimit, created.CreditLimitCurrency)
	}
	if created.Email == nil || *created.Email != "maju@example.com" {
		t.Fatalf("expected normalized lowercase email, got %v", created.Email)
	}

	// Duplicate email
	if _, err := uc.Create(context.Background(), usecase.CreateResellerInput{
		Name:  "Biro Lain",
		Email: ptr.Ptr("maju@example.com"),
	}); !errors.Is(err, domain.ErrEmailAlreadyExists) {
		t.Fatalf("expected ErrEmailAlreadyExists, got %v", err)
	}
}
