package usecase_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
)

type mockAttributeRepo struct {
	byID   map[string]*domain.Attribute
	byCode map[string]*domain.Attribute
}

func newMockAttributeRepo() *mockAttributeRepo {
	return &mockAttributeRepo{
		byID:   make(map[string]*domain.Attribute),
		byCode: make(map[string]*domain.Attribute),
	}
}

func (m *mockAttributeRepo) List(_ context.Context, _ domain.AttributeFilter, _ domain.PageQuery) ([]*domain.Attribute, int64, error) {
	return nil, 0, nil
}
func (m *mockAttributeRepo) GetLookup(_ context.Context, _ domain.AttributeFilter, _ domain.PageQuery) ([]*domain.AttributeLookup, int64, error) {
	return nil, 0, nil
}
func (m *mockAttributeRepo) GetByID(_ context.Context, id string) (*domain.Attribute, error) {
	a, ok := m.byID[id]
	if !ok {
		return nil, domain.ErrAttributeNotFound
	}
	return a, nil
}
func (m *mockAttributeRepo) GetByIDs(_ context.Context, _ []string) ([]*domain.Attribute, error) {
	return nil, nil
}
func (m *mockAttributeRepo) GetByCode(_ context.Context, code string) (*domain.Attribute, error) {
	a, ok := m.byCode[code]
	if !ok {
		return nil, domain.ErrAttributeNotFound
	}
	return a, nil
}
func (m *mockAttributeRepo) Create(_ context.Context, attr *domain.Attribute) error {
	m.byID[attr.ID] = attr
	m.byCode[attr.Code] = attr
	return nil
}
func (m *mockAttributeRepo) Update(_ context.Context, attr *domain.Attribute) error {
	m.byID[attr.ID] = attr
	m.byCode[attr.Code] = attr
	return nil
}
func (m *mockAttributeRepo) ReplaceOptions(_ context.Context, attributeID string, options []domain.AttributeOption) error {
	if a, ok := m.byID[attributeID]; ok {
		a.Options = options
	}
	return nil
}
func (m *mockAttributeRepo) Delete(_ context.Context, id string) error {
	if a, ok := m.byID[id]; ok {
		delete(m.byCode, a.Code)
	}
	delete(m.byID, id)
	return nil
}

func TestAttributeUsecase_CreateUpdateAndOptionsValidation(t *testing.T) {
	repo := newMockAttributeRepo()
	uc := usecase.NewAttributeUsecase(repo, nil, slog.New(slog.DiscardHandler))

	// options value_type requires at least 1 option
	if _, err := uc.Create(context.Background(), usecase.CreateAttributeInput{
		Name:      "Gramasi",
		Code:      "gramasi",
		ValueType: domain.ValueTypeOptions,
	}); !errors.Is(err, domain.ErrOptionsRequired) {
		t.Fatalf("expected ErrOptionsRequired, got %v", err)
	}

	// duplicate option values rejected
	if _, err := uc.Create(context.Background(), usecase.CreateAttributeInput{
		Name:      "Gramasi",
		Code:      "gramasi",
		ValueType: domain.ValueTypeOptions,
		Options:   []usecase.AttributeOptionInput{{Value: "280gr"}, {Value: "280GR"}},
	}); !errors.Is(err, domain.ErrDuplicateOptionValue) {
		t.Fatalf("expected ErrDuplicateOptionValue, got %v", err)
	}

	// valid create
	created, err := uc.Create(context.Background(), usecase.CreateAttributeInput{
		Name:      "Gramasi",
		Code:      "GRAMASI",
		ValueType: domain.ValueTypeOptions,
		Options:   []usecase.AttributeOptionInput{{Value: "280gr"}, {Value: "340gr"}},
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if created.Code != "gramasi" || len(created.Options) != 2 {
		t.Fatalf("unexpected attribute created: code=%s opts=%d", created.Code, len(created.Options))
	}

	// duplicate code rejected
	if _, err := uc.Create(context.Background(), usecase.CreateAttributeInput{
		Name:      "Lain",
		Code:      "gramasi",
		ValueType: domain.ValueTypeText,
	}); !errors.Is(err, domain.ErrAttributeCodeAlreadyExists) {
		t.Fatalf("expected ErrAttributeCodeAlreadyExists, got %v", err)
	}

	// update preserving one option ID and switching or replacing options
	updated, err := uc.Update(context.Background(), created.ID, usecase.UpdateAttributeInput{
		Name: ptr.Ptr("Ketebalan Bahan"),
		Options: []usecase.AttributeOptionInput{
			{ID: created.Options[0].ID, Value: "280gr"},
			{Value: "440gr"},
		},
	})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.Name != "Ketebalan Bahan" || len(updated.Options) != 2 || updated.Options[0].ID != created.Options[0].ID {
		t.Fatalf("unexpected updated attribute: %+v", updated)
	}
}
