package usecase_test

import (
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/user/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/user/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/password"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
)

type mockTxManager struct{}

func (m *mockTxManager) Execute(ctx context.Context, fn func(txCtx context.Context) error) error {
	return fn(ctx)
}

type mockUserRepo struct {
	getByIDFn       func(ctx context.Context, id string) (*domain.User, error)
	getByIDsFn      func(ctx context.Context, ids []string) ([]*domain.User, error)
	getByUsernameFn func(ctx context.Context, username string) (*domain.User, error)
	getByEmailFn    func(ctx context.Context, email string) (*domain.User, error)
	listFn          func(ctx context.Context, filter domain.UserFilter, page domain.PageQuery) ([]*domain.User, int64, error)
	getLookupFn     func(ctx context.Context, filter domain.UserFilter, page domain.PageQuery) ([]*domain.UserLookup, int64, error)
	createFn        func(ctx context.Context, user *domain.User) error
	updateFn        func(ctx context.Context, user *domain.User) error
	deleteFn        func(ctx context.Context, id string) error
}

func (m *mockUserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, domain.ErrUserNotFound
}

func (m *mockUserRepo) GetByIDs(ctx context.Context, ids []string) ([]*domain.User, error) {
	if m.getByIDsFn != nil {
		return m.getByIDsFn(ctx, ids)
	}
	return nil, nil
}

func (m *mockUserRepo) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	if m.getByUsernameFn != nil {
		return m.getByUsernameFn(ctx, username)
	}
	return nil, domain.ErrUserNotFound
}

func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	if m.getByEmailFn != nil {
		return m.getByEmailFn(ctx, email)
	}
	return nil, domain.ErrUserNotFound
}

func (m *mockUserRepo) List(ctx context.Context, filter domain.UserFilter, page domain.PageQuery) ([]*domain.User, int64, error) {
	if m.listFn != nil {
		return m.listFn(ctx, filter, page)
	}
	return []*domain.User{}, 0, nil
}

func (m *mockUserRepo) GetLookup(ctx context.Context, filter domain.UserFilter, page domain.PageQuery) ([]*domain.UserLookup, int64, error) {
	if m.getLookupFn != nil {
		return m.getLookupFn(ctx, filter, page)
	}
	return []*domain.UserLookup{}, 0, nil
}

func (m *mockUserRepo) Create(ctx context.Context, user *domain.User) error {
	if m.createFn != nil {
		return m.createFn(ctx, user)
	}
	return nil
}

func (m *mockUserRepo) Update(ctx context.Context, user *domain.User) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, user)
	}
	return nil
}

func (m *mockUserRepo) Delete(ctx context.Context, id string) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func TestUserUsecase_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("success with client UUID and optional fields", func(t *testing.T) {
		clientID := uuid.NewString()
		var persisted *domain.User

		repo := &mockUserRepo{
			createFn: func(_ context.Context, u *domain.User) error {
				persisted = u
				return nil
			},
		}
		uc := usecase.NewUserUsecase(repo, &mockTxManager{}, newTestLogger())

		res, err := uc.Create(ctx, usecase.CreateUserInput{
			ID:       clientID,
			Username: "  kasir1 ",
			Name:     ptr.Ptr("Budi Kasir"),
			Email:    ptr.Ptr("Budi@MadePrinting.ID"),
			Password: "Password123!",
			PIN:      ptr.Ptr("1234"),
		})
		require.NoError(t, err)
		require.NotNil(t, persisted)

		assert.Equal(t, clientID, res.ID)
		assert.Equal(t, "kasir1", res.Username)
		assert.Equal(t, "Budi Kasir", *res.Name)
		assert.Equal(t, "budi@madeprinting.id", *res.Email)
		assert.Equal(t, domain.StatusActive, res.Status)

		assert.NoError(t, password.Compare(persisted.Password, "Password123!"))
		require.NotNil(t, persisted.Pin)
		assert.NoError(t, password.Compare(*persisted.Pin, "1234"))
	})

	t.Run("success without email and name (legacy compatible)", func(t *testing.T) {
		repo := &mockUserRepo{}
		uc := usecase.NewUserUsecase(repo, &mockTxManager{}, newTestLogger())

		res, err := uc.Create(ctx, usecase.CreateUserInput{
			Username: "designer1",
			Password: "Password123!",
		})
		require.NoError(t, err)
		assert.NotEmpty(t, res.ID)
		assert.Nil(t, res.Email)
		assert.Nil(t, res.Name)
		assert.Equal(t, domain.StatusActive, res.Status)
	})

	t.Run("duplicate username", func(t *testing.T) {
		repo := &mockUserRepo{
			getByUsernameFn: func(_ context.Context, username string) (*domain.User, error) {
				return &domain.User{ID: "existing-id", Username: username}, nil
			},
		}
		uc := usecase.NewUserUsecase(repo, &mockTxManager{}, newTestLogger())

		_, err := uc.Create(ctx, usecase.CreateUserInput{
			Username: "kasir1",
			Password: "Password123!",
		})
		assert.ErrorIs(t, err, domain.ErrUsernameAlreadyExists)
	})

	t.Run("duplicate email", func(t *testing.T) {
		repo := &mockUserRepo{
			getByEmailFn: func(_ context.Context, email string) (*domain.User, error) {
				return &domain.User{ID: "existing-id", Email: &email}, nil
			},
		}
		uc := usecase.NewUserUsecase(repo, &mockTxManager{}, newTestLogger())

		_, err := uc.Create(ctx, usecase.CreateUserInput{
			Username: "kasir2",
			Email:    ptr.Ptr("dup@madeprinting.id"),
			Password: "Password123!",
		})
		assert.ErrorIs(t, err, domain.ErrEmailAlreadyExists)
	})

	t.Run("invalid status", func(t *testing.T) {
		repo := &mockUserRepo{}
		uc := usecase.NewUserUsecase(repo, &mockTxManager{}, newTestLogger())

		_, err := uc.Create(ctx, usecase.CreateUserInput{
			Username: "kasir1",
			Password: "Password123!",
			Status:   "DELETED_BOGUS",
		})
		assert.ErrorIs(t, err, domain.ErrInvalidStatus)
	})

	t.Run("password too long", func(t *testing.T) {
		repo := &mockUserRepo{}
		uc := usecase.NewUserUsecase(repo, &mockTxManager{}, newTestLogger())

		_, err := uc.Create(ctx, usecase.CreateUserInput{
			Username: "kasir1",
			Password: strings.Repeat("a", 73),
		})
		assert.ErrorIs(t, err, domain.ErrPasswordTooLong)
	})
}

func TestUserUsecase_UpdateAndStatusAndPassword(t *testing.T) {
	ctx := context.Background()
	userID := uuid.NewString()

	t.Run("update profile fields", func(t *testing.T) {
		existing := &domain.User{
			ID:       userID,
			Username: "old_user",
			Status:   domain.StatusActive,
		}
		repo := &mockUserRepo{
			getByIDFn: func(_ context.Context, id string) (*domain.User, error) {
				if id == userID {
					return existing, nil
				}
				return nil, domain.ErrUserNotFound
			},
		}
		uc := usecase.NewUserUsecase(repo, &mockTxManager{}, newTestLogger())

		res, err := uc.Update(ctx, userID, usecase.UpdateUserInput{
			Username: ptr.Ptr("new_user"),
			Name:     ptr.Ptr("New Name"),
			Email:    ptr.Ptr("New@Example.com"),
		})
		require.NoError(t, err)
		assert.Equal(t, "new_user", res.Username)
		assert.Equal(t, "New Name", *res.Name)
		assert.Equal(t, "new@example.com", *res.Email)
	})

	t.Run("update status", func(t *testing.T) {
		existing := &domain.User{ID: userID, Username: "staff1", Status: domain.StatusActive}
		repo := &mockUserRepo{
			getByIDFn: func(_ context.Context, id string) (*domain.User, error) {
				return existing, nil
			},
		}
		uc := usecase.NewUserUsecase(repo, &mockTxManager{}, newTestLogger())

		res, err := uc.UpdateStatus(ctx, userID, "inactive")
		require.NoError(t, err)
		assert.Equal(t, domain.StatusInactive, res.Status)

		_, err = uc.UpdateStatus(ctx, userID, "invalid")
		assert.ErrorIs(t, err, domain.ErrInvalidStatus)
	})

	t.Run("change password", func(t *testing.T) {
		existing := &domain.User{ID: userID, Username: "staff1", Password: "old"}
		repo := &mockUserRepo{
			getByIDFn: func(_ context.Context, id string) (*domain.User, error) {
				return existing, nil
			},
		}
		uc := usecase.NewUserUsecase(repo, &mockTxManager{}, newTestLogger())

		err := uc.ChangePassword(ctx, userID, "NewStrongPass1!")
		require.NoError(t, err)
		assert.NoError(t, password.Compare(existing.Password, "NewStrongPass1!"))
	})

	t.Run("delete not found", func(t *testing.T) {
		repo := &mockUserRepo{}
		uc := usecase.NewUserUsecase(repo, &mockTxManager{}, newTestLogger())

		err := uc.Delete(ctx, uuid.NewString())
		assert.ErrorIs(t, err, domain.ErrUserNotFound)
	})
}

func TestUserUsecase_ListAndLookup(t *testing.T) {
	ctx := context.Background()

	t.Run("list invalid status filter", func(t *testing.T) {
		uc := usecase.NewUserUsecase(&mockUserRepo{}, &mockTxManager{}, newTestLogger())
		_, _, err := uc.List(ctx, domain.UserFilter{Status: ptr.Ptr("BAD")}, domain.PageQuery{Page: 1, PerPage: 20})
		assert.ErrorIs(t, err, domain.ErrInvalidStatus)
	})

	t.Run("get lookup forwards results", func(t *testing.T) {
		repo := &mockUserRepo{
			getLookupFn: func(_ context.Context, _ domain.UserFilter, _ domain.PageQuery) ([]*domain.UserLookup, int64, error) {
				return []*domain.UserLookup{
					{ID: "u-1", Name: "Budi", Username: "budi"},
				}, 1, nil
			},
		}
		uc := usecase.NewUserUsecase(repo, &mockTxManager{}, newTestLogger())

		items, total, err := uc.GetLookup(ctx, domain.UserFilter{}, domain.PageQuery{Page: 1, PerPage: 20})
		require.NoError(t, err)
		assert.Equal(t, int64(1), total)
		assert.Len(t, items, 1)
		assert.Equal(t, "Budi", items[0].Name)
	})
}
