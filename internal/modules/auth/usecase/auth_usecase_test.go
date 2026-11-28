package usecase_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authdomain "github.com/bagusyanuar/made-printing-backend/internal/modules/auth/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/auth/usecase"
	userdomain "github.com/bagusyanuar/made-printing-backend/internal/modules/user/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/limiter"
	"github.com/bagusyanuar/made-printing-backend/pkg/password"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
)

type mockUserRepo struct {
	getByIDFn       func(ctx context.Context, id string) (*userdomain.User, error)
	getByUsernameFn func(ctx context.Context, username string) (*userdomain.User, error)
	updateFn        func(ctx context.Context, user *userdomain.User) error
}

func (m *mockUserRepo) GetByID(ctx context.Context, id string) (*userdomain.User, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, userdomain.ErrUserNotFound
}

func (m *mockUserRepo) GetByIDs(context.Context, []string) ([]*userdomain.User, error) {
	return nil, nil
}

func (m *mockUserRepo) GetByUsername(ctx context.Context, username string) (*userdomain.User, error) {
	if m.getByUsernameFn != nil {
		return m.getByUsernameFn(ctx, username)
	}
	return nil, userdomain.ErrUserNotFound
}

func (m *mockUserRepo) GetByEmail(context.Context, string) (*userdomain.User, error) {
	return nil, userdomain.ErrUserNotFound
}

func (m *mockUserRepo) List(context.Context, userdomain.UserFilter, userdomain.PageQuery) ([]*userdomain.User, int64, error) {
	return nil, 0, nil
}

func (m *mockUserRepo) GetLookup(context.Context, userdomain.UserFilter, userdomain.PageQuery) ([]*userdomain.UserLookup, int64, error) {
	return nil, 0, nil
}

func (m *mockUserRepo) Create(context.Context, *userdomain.User) error { return nil }

func (m *mockUserRepo) Update(ctx context.Context, user *userdomain.User) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, user)
	}
	return nil
}

func (m *mockUserRepo) Delete(context.Context, string) error { return nil }

func newTestJWTManager(t *testing.T) *jwt.Manager {
	t.Helper()
	priv, pub, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	return jwt.NewRSAManager(priv, pub, "made-printing-test", "made-printing-test")
}

func TestAuthUsecase_Login(t *testing.T) {
	ctx := context.Background()
	hashedPass, err := password.Hash("SecretPass123!")
	require.NoError(t, err)

	activeUser := &userdomain.User{
		ID:       uuid.NewString(),
		Username: "kasir1",
		Name:     ptr.Ptr("Kasir Satu"),
		Password: hashedPass,
		Status:   userdomain.StatusActive,
	}

	t.Run("success login with username", func(t *testing.T) {
		repo := &mockUserRepo{
			getByUsernameFn: func(_ context.Context, username string) (*userdomain.User, error) {
				if username == "kasir1" {
					return activeUser, nil
				}
				return nil, userdomain.ErrUserNotFound
			},
		}
		jwtMgr := newTestJWTManager(t)
		uc := usecase.NewAuthUsecase(repo, jwtMgr, limiter.NewMemoryRateLimiter(), usecase.AuthOptions{}, slog.New(slog.DiscardHandler))

		res, err := uc.Login(ctx, usecase.LoginInput{
			Identifier: "kasir1",
			Password:   "SecretPass123!",
		})
		require.NoError(t, err)
		assert.Equal(t, activeUser.ID, res.User.ID)
		assert.Equal(t, "kasir1", res.User.Username)
		assert.NotEmpty(t, res.Tokens.AccessToken)
		assert.NotEmpty(t, res.Tokens.RefreshToken)
		assert.Equal(t, "Bearer", res.Tokens.TokenType)
	})

	t.Run("inactive user returns ErrAccountInactive", func(t *testing.T) {
		inactiveUser := *activeUser
		inactiveUser.Status = userdomain.StatusInactive
		repo := &mockUserRepo{
			getByUsernameFn: func(_ context.Context, _ string) (*userdomain.User, error) {
				return &inactiveUser, nil
			},
		}
		uc := usecase.NewAuthUsecase(repo, newTestJWTManager(t), limiter.NewMemoryRateLimiter(), usecase.AuthOptions{}, slog.New(slog.DiscardHandler))

		_, err := uc.Login(ctx, usecase.LoginInput{Identifier: "kasir1", Password: "SecretPass123!"})
		assert.ErrorIs(t, err, authdomain.ErrAccountInactive)
	})

	t.Run("repeated wrong passwords trigger lockout", func(t *testing.T) {
		repo := &mockUserRepo{
			getByUsernameFn: func(_ context.Context, _ string) (*userdomain.User, error) {
				return activeUser, nil
			},
		}
		uc := usecase.NewAuthUsecase(repo, newTestJWTManager(t), limiter.NewMemoryRateLimiter(), usecase.AuthOptions{
			MaxAttempts:  2,
			LockDuration: time.Minute,
		}, slog.New(slog.DiscardHandler))

		_, err1 := uc.Login(ctx, usecase.LoginInput{Identifier: "kasir1", Password: "wrong"})
		assert.ErrorIs(t, err1, authdomain.ErrInvalidCredentials)

		_, err2 := uc.Login(ctx, usecase.LoginInput{Identifier: "kasir1", Password: "wrong"})
		assert.ErrorIs(t, err2, authdomain.ErrTooManyAttempts)

		_, err3 := uc.Login(ctx, usecase.LoginInput{Identifier: "kasir1", Password: "SecretPass123!"})
		assert.ErrorIs(t, err3, authdomain.ErrTooManyAttempts)
	})
}

func TestAuthUsecase_RefreshMeAndChangePassword(t *testing.T) {
	ctx := context.Background()
	hashedPass, err := password.Hash("OldPass123!")
	require.NoError(t, err)

	userID := uuid.NewString()
	u := &userdomain.User{
		ID:       userID,
		Username: "admin1",
		Password: hashedPass,
		Status:   userdomain.StatusActive,
	}

	repo := &mockUserRepo{
		getByIDFn: func(_ context.Context, id string) (*userdomain.User, error) {
			if id == userID {
				return u, nil
			}
			return nil, userdomain.ErrUserNotFound
		},
		getByUsernameFn: func(_ context.Context, username string) (*userdomain.User, error) {
			if username == "admin1" {
				return u, nil
			}
			return nil, userdomain.ErrUserNotFound
		},
	}

	jwtMgr := newTestJWTManager(t)
	uc := usecase.NewAuthUsecase(repo, jwtMgr, limiter.NewMemoryRateLimiter(), usecase.AuthOptions{}, slog.New(slog.DiscardHandler))

	loginRes, err := uc.Login(ctx, usecase.LoginInput{Identifier: "admin1", Password: "OldPass123!"})
	require.NoError(t, err)

	t.Run("refresh token rotates tokens", func(t *testing.T) {
		tokens, err := uc.RefreshToken(ctx, loginRes.Tokens.RefreshToken)
		require.NoError(t, err)
		assert.NotEmpty(t, tokens.AccessToken)
		assert.NotEmpty(t, tokens.RefreshToken)
	})

	t.Run("me returns profile", func(t *testing.T) {
		profile, err := uc.Me(ctx, userID)
		require.NoError(t, err)
		assert.Equal(t, "admin1", profile.Username)
	})

	t.Run("change password validates current and updates hash", func(t *testing.T) {
		errWrong := uc.ChangePassword(ctx, usecase.ChangePasswordInput{
			UserID:          userID,
			CurrentPassword: "wrong",
			NewPassword:     "NewPass123!",
		})
		assert.ErrorIs(t, errWrong, authdomain.ErrCurrentPasswordMismatch)

		errSame := uc.ChangePassword(ctx, usecase.ChangePasswordInput{
			UserID:          userID,
			CurrentPassword: "OldPass123!",
			NewPassword:     "OldPass123!",
		})
		assert.ErrorIs(t, errSame, authdomain.ErrSamePassword)

		errOK := uc.ChangePassword(ctx, usecase.ChangePasswordInput{
			UserID:          userID,
			CurrentPassword: "OldPass123!",
			NewPassword:     "NewPass123!",
		})
		require.NoError(t, errOK)
		assert.NoError(t, password.Compare(u.Password, "NewPass123!"))
	})
}
