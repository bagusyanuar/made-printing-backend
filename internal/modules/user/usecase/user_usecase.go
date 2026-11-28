package usecase

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/user/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/password"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

// UserUsecase orchestrates single-tenant user lifecycle operations.
type UserUsecase interface {
	List(ctx context.Context, filter domain.UserFilter, page domain.PageQuery) ([]*UserResponse, int64, error)
	GetLookup(ctx context.Context, filter domain.UserFilter, page domain.PageQuery) ([]*domain.UserLookup, int64, error)
	GetByID(ctx context.Context, id string) (*UserResponse, error)
	Create(ctx context.Context, input CreateUserInput) (*UserResponse, error)
	Update(ctx context.Context, id string, input UpdateUserInput) (*UserResponse, error)
	UpdateStatus(ctx context.Context, id string, status string) (*UserResponse, error)
	ChangePassword(ctx context.Context, id string, newPassword string) error
	Delete(ctx context.Context, id string) error
}

type userUsecase struct {
	userRepo  domain.UserRepository
	txManager trx.Manager
	log       *slog.Logger
}

// NewUserUsecase creates a new UserUsecase instance.
func NewUserUsecase(userRepo domain.UserRepository, txManager trx.Manager, log *slog.Logger) UserUsecase {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &userUsecase{
		userRepo:  userRepo,
		txManager: txManager,
		log:       log,
	}
}

func (u *userUsecase) List(ctx context.Context, filter domain.UserFilter, page domain.PageQuery) ([]*UserResponse, int64, error) {
	if filter.Status != nil && strings.TrimSpace(*filter.Status) != "" {
		st := strings.ToUpper(strings.TrimSpace(*filter.Status))
		if !domain.IsValidStatus(st) {
			return nil, 0, domain.ErrInvalidStatus
		}
		filter.Status = &st
	}

	users, total, err := u.userRepo.List(ctx, filter, page)
	if err != nil {
		u.log.ErrorContext(ctx, "failed to list users", slog.Any("error", err))
		return nil, 0, err
	}

	return ToUserResponses(users), total, nil
}

func (u *userUsecase) GetLookup(ctx context.Context, filter domain.UserFilter, page domain.PageQuery) ([]*domain.UserLookup, int64, error) {
	lookups, total, err := u.userRepo.GetLookup(ctx, filter, page)
	if err != nil {
		u.log.ErrorContext(ctx, "failed to fetch user lookup", slog.Any("error", err))
		return nil, 0, err
	}
	return lookups, total, nil
}

func (u *userUsecase) GetByID(ctx context.Context, id string) (*UserResponse, error) {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return ToUserResponse(user), nil
}

func (u *userUsecase) Create(ctx context.Context, input CreateUserInput) (*UserResponse, error) {
	username := strings.TrimSpace(input.Username)
	name := normalizeOptionalString(input.Name)
	email := normalizeOptionalEmail(input.Email)

	status := strings.ToUpper(strings.TrimSpace(input.Status))
	if status == "" {
		status = domain.StatusActive
	}
	if !domain.IsValidStatus(status) {
		return nil, domain.ErrInvalidStatus
	}

	if existing, err := u.userRepo.GetByUsername(ctx, username); err == nil && existing != nil {
		return nil, domain.ErrUsernameAlreadyExists
	} else if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
		u.log.ErrorContext(ctx, "failed to check username uniqueness", slog.Any("error", err))
		return nil, err
	}

	if email != nil {
		if existing, err := u.userRepo.GetByEmail(ctx, *email); err == nil && existing != nil {
			return nil, domain.ErrEmailAlreadyExists
		} else if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
			u.log.ErrorContext(ctx, "failed to check email uniqueness", slog.Any("error", err))
			return nil, err
		}
	}

	hashedPassword, err := hashSecret(input.Password)
	if err != nil {
		if !errors.Is(err, domain.ErrPasswordTooLong) {
			u.log.ErrorContext(ctx, "failed to hash user password", slog.Any("error", err))
		}
		return nil, err
	}

	var hashedPIN *string
	if pin := normalizeOptionalString(input.PIN); pin != nil {
		hPin, err := hashSecret(*pin)
		if err != nil {
			u.log.ErrorContext(ctx, "failed to hash user PIN", slog.Any("error", err))
			return nil, err
		}
		hashedPIN = &hPin
	}

	newUser := domain.NewUser(input.ID, username, name, email, hashedPassword, hashedPIN, status)

	if err := u.userRepo.Create(ctx, newUser); err != nil {
		if !errors.Is(err, domain.ErrUsernameAlreadyExists) && !errors.Is(err, domain.ErrEmailAlreadyExists) {
			u.log.ErrorContext(ctx, "failed to create user", slog.Any("error", err))
		}
		return nil, err
	}

	u.log.InfoContext(ctx, "user created", slog.String("user_id", newUser.ID), slog.String("username", newUser.Username))
	return ToUserResponse(newUser), nil
}

func (u *userUsecase) Update(ctx context.Context, id string, input UpdateUserInput) (*UserResponse, error) {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Username != nil {
		newUsername := strings.TrimSpace(*input.Username)
		if newUsername != "" && !strings.EqualFold(newUsername, user.Username) {
			existing, err := u.userRepo.GetByUsername(ctx, newUsername)
			if err == nil && existing != nil && existing.ID != user.ID {
				return nil, domain.ErrUsernameAlreadyExists
			}
			if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
				u.log.ErrorContext(ctx, "failed to check username uniqueness on update", slog.Any("error", err))
				return nil, err
			}
			user.Username = newUsername
		}
	}

	if input.Name != nil {
		user.Name = normalizeOptionalString(input.Name)
	}

	if input.Email != nil {
		newEmail := normalizeOptionalEmail(input.Email)
		if newEmail == nil {
			user.Email = nil
		} else if user.Email == nil || !strings.EqualFold(*newEmail, *user.Email) {
			existing, err := u.userRepo.GetByEmail(ctx, *newEmail)
			if err == nil && existing != nil && existing.ID != user.ID {
				return nil, domain.ErrEmailAlreadyExists
			}
			if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
				u.log.ErrorContext(ctx, "failed to check email uniqueness on update", slog.Any("error", err))
				return nil, err
			}
			user.Email = newEmail
		}
	}

	if input.PIN != nil {
		if pin := normalizeOptionalString(input.PIN); pin != nil {
			hashedPIN, err := hashSecret(*pin)
			if err != nil {
				u.log.ErrorContext(ctx, "failed to hash user PIN on update", slog.Any("error", err))
				return nil, err
			}
			user.Pin = &hashedPIN
		} else {
			user.Pin = nil
		}
	}

	if input.Status != nil && strings.TrimSpace(*input.Status) != "" {
		st := strings.ToUpper(strings.TrimSpace(*input.Status))
		if !domain.IsValidStatus(st) {
			return nil, domain.ErrInvalidStatus
		}
		user.Status = st
	}

	user.UpdatedAt = time.Now().UTC()
	if err := u.userRepo.Update(ctx, user); err != nil {
		if !errors.Is(err, domain.ErrUsernameAlreadyExists) && !errors.Is(err, domain.ErrEmailAlreadyExists) {
			u.log.ErrorContext(ctx, "failed to update user", slog.String("user_id", id), slog.Any("error", err))
		}
		return nil, err
	}

	return ToUserResponse(user), nil
}

func (u *userUsecase) UpdateStatus(ctx context.Context, id string, status string) (*UserResponse, error) {
	st := strings.ToUpper(strings.TrimSpace(status))
	if !domain.IsValidStatus(st) {
		return nil, domain.ErrInvalidStatus
	}

	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	user.Status = st
	user.UpdatedAt = time.Now().UTC()
	if err := u.userRepo.Update(ctx, user); err != nil {
		u.log.ErrorContext(ctx, "failed to update user status", slog.String("user_id", id), slog.Any("error", err))
		return nil, err
	}

	u.log.InfoContext(ctx, "user status updated", slog.String("user_id", id), slog.String("status", st))
	return ToUserResponse(user), nil
}

func (u *userUsecase) ChangePassword(ctx context.Context, id string, newPassword string) error {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	hashed, err := hashSecret(newPassword)
	if err != nil {
		if !errors.Is(err, domain.ErrPasswordTooLong) {
			u.log.ErrorContext(ctx, "failed to hash new password", slog.String("user_id", id), slog.Any("error", err))
		}
		return err
	}

	user.Password = hashed
	user.UpdatedAt = time.Now().UTC()
	if err := u.userRepo.Update(ctx, user); err != nil {
		u.log.ErrorContext(ctx, "failed to persist changed password", slog.String("user_id", id), slog.Any("error", err))
		return err
	}

	u.log.InfoContext(ctx, "user password changed", slog.String("user_id", id))
	return nil
}

func (u *userUsecase) Delete(ctx context.Context, id string) error {
	if _, err := u.userRepo.GetByID(ctx, id); err != nil {
		return err
	}

	if err := u.userRepo.Delete(ctx, id); err != nil {
		if !errors.Is(err, domain.ErrUserNotFound) {
			u.log.ErrorContext(ctx, "failed to delete user", slog.String("user_id", id), slog.Any("error", err))
		}
		return err
	}

	u.log.InfoContext(ctx, "user soft-deleted", slog.String("user_id", id))
	return nil
}

func hashSecret(plain string) (string, error) {
	hashed, err := password.Hash(plain)
	if err != nil {
		if errors.Is(err, password.ErrPasswordTooLong) {
			return "", domain.ErrPasswordTooLong
		}
		return "", err
	}
	return hashed, nil
}

func normalizeOptionalString(val *string) *string {
	if val == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*val)
	if trimmed == "" {
		return nil
	}
	return ptr.Ptr(trimmed)
}

func normalizeOptionalEmail(val *string) *string {
	trimmed := normalizeOptionalString(val)
	if trimmed == nil {
		return nil
	}
	lower := strings.ToLower(*trimmed)
	return &lower
}
