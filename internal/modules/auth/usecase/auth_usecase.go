package usecase

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	authdomain "github.com/bagusyanuar/made-printing-backend/internal/modules/auth/domain"
	userdomain "github.com/bagusyanuar/made-printing-backend/internal/modules/user/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/limiter"
	"github.com/bagusyanuar/made-printing-backend/pkg/password"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
)

const (
	defaultMaxLoginAttempts = 5
	defaultLockoutDuration  = 15 * time.Minute
	defaultAccessDuration   = 8 * time.Hour
	defaultRefreshDuration  = 7 * 24 * time.Hour
)

// AuthUsecase orchestrates login, token refresh, profile retrieval, and self-service password updates.
type AuthUsecase interface {
	Login(ctx context.Context, input LoginInput) (*AuthOutput, error)
	RefreshToken(ctx context.Context, refreshToken string) (*authdomain.TokenPair, error)
	Me(ctx context.Context, userID string) (*UserProfileOutput, error)
	ChangePassword(ctx context.Context, input ChangePasswordInput) error
}

// AuthOptions configures token lifetimes and brute-force lockout thresholds.
type AuthOptions struct {
	AccessDuration  time.Duration
	RefreshDuration time.Duration
	MaxAttempts     int
	LockDuration    time.Duration
}

type authUsecase struct {
	userRepo        userdomain.UserRepository
	jwtManager      *jwt.Manager
	rateLimiter     limiter.RateLimiter
	accessDuration  time.Duration
	refreshDuration time.Duration
	maxAttempts     int
	lockDuration    time.Duration
	log             *slog.Logger
}

// NewAuthUsecase creates a new AuthUsecase instance with brute-force protection.
func NewAuthUsecase(
	userRepo userdomain.UserRepository,
	jwtManager *jwt.Manager,
	rateLimiter limiter.RateLimiter,
	opts AuthOptions,
	log *slog.Logger,
) AuthUsecase {
	if opts.AccessDuration <= 0 {
		opts.AccessDuration = defaultAccessDuration
	}
	if opts.RefreshDuration <= 0 {
		opts.RefreshDuration = defaultRefreshDuration
	}
	if opts.MaxAttempts <= 0 {
		opts.MaxAttempts = defaultMaxLoginAttempts
	}
	if opts.LockDuration <= 0 {
		opts.LockDuration = defaultLockoutDuration
	}
	if rateLimiter == nil {
		rateLimiter = limiter.NewMemoryRateLimiter()
	}
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}

	return &authUsecase{
		userRepo:        userRepo,
		jwtManager:      jwtManager,
		rateLimiter:     rateLimiter,
		accessDuration:  opts.AccessDuration,
		refreshDuration: opts.RefreshDuration,
		maxAttempts:     opts.MaxAttempts,
		lockDuration:    opts.LockDuration,
		log:             log,
	}
}

func (u *authUsecase) Login(ctx context.Context, input LoginInput) (*AuthOutput, error) {
	identifier := strings.TrimSpace(input.Identifier)
	if identifier == "" || input.Password == "" {
		return nil, authdomain.ErrInvalidCredentials
	}

	rateLimitKey := "auth:login:" + strings.ToLower(identifier)
	if isLocked, lockedUntil, err := u.rateLimiter.CheckLockout(ctx, rateLimitKey); err == nil && isLocked {
		u.log.WarnContext(ctx, "login rejected: account temporarily locked",
			slog.String("identifier", identifier),
			slog.Any("locked_until", lockedUntil),
		)
		return nil, authdomain.ErrTooManyAttempts
	}

	// Phase 1: username-anchored lookup (Phase 2 will also route email identifiers here).
	user, err := u.userRepo.GetByUsername(ctx, identifier)
	if err != nil {
		if !errors.Is(err, userdomain.ErrUserNotFound) {
			u.log.ErrorContext(ctx, "login failed: repository error", slog.Any("error", err))
			return nil, err
		}
		u.log.WarnContext(ctx, "login failed: user not found", slog.String("identifier", identifier))
		return nil, u.recordFailure(ctx, rateLimitKey)
	}

	if err := password.Compare(user.Password, input.Password); err != nil {
		u.log.WarnContext(ctx, "login failed: invalid password", slog.String("user_id", user.ID))
		return nil, u.recordFailure(ctx, rateLimitKey)
	}

	if !strings.EqualFold(user.Status, userdomain.StatusActive) {
		return nil, authdomain.ErrAccountInactive
	}

	_ = u.rateLimiter.Reset(ctx, rateLimitKey)

	tokenPair, err := u.generateTokenPair(user)
	if err != nil {
		u.log.ErrorContext(ctx, "failed to generate token pair", slog.String("user_id", user.ID), slog.Any("error", err))
		return nil, err
	}

	u.log.InfoContext(ctx, "user logged in", slog.String("user_id", user.ID), slog.String("username", user.Username))
	return &AuthOutput{
		User:   toUserOutput(user),
		Tokens: *tokenPair,
	}, nil
}

func (u *authUsecase) RefreshToken(ctx context.Context, refreshToken string) (*authdomain.TokenPair, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return nil, authdomain.ErrInvalidToken
	}

	claims, err := u.jwtManager.ParseToken(refreshToken)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, authdomain.ErrTokenExpired
		}
		return nil, authdomain.ErrInvalidToken
	}

	user, err := u.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, authdomain.ErrInvalidToken
	}

	if !strings.EqualFold(user.Status, userdomain.StatusActive) {
		return nil, authdomain.ErrAccountInactive
	}

	return u.generateTokenPair(user)
}

func (u *authUsecase) Me(ctx context.Context, userID string) (*UserProfileOutput, error) {
	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &UserProfileOutput{
		ID:        user.ID,
		Username:  user.Username,
		Name:      user.Name,
		Email:     user.Email,
		Status:    user.Status,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (u *authUsecase) ChangePassword(ctx context.Context, input ChangePasswordInput) error {
	user, err := u.userRepo.GetByID(ctx, input.UserID)
	if err != nil {
		return err
	}

	if !strings.EqualFold(user.Status, userdomain.StatusActive) {
		return authdomain.ErrAccountInactive
	}

	if err := password.Compare(user.Password, input.CurrentPassword); err != nil {
		return authdomain.ErrCurrentPasswordMismatch
	}

	if err := password.Compare(user.Password, input.NewPassword); err == nil {
		return authdomain.ErrSamePassword
	}

	hashed, err := password.Hash(input.NewPassword)
	if err != nil {
		if errors.Is(err, password.ErrPasswordTooLong) {
			return authdomain.ErrPasswordTooLong
		}
		u.log.ErrorContext(ctx, "failed to hash new password", slog.String("user_id", user.ID), slog.Any("error", err))
		return err
	}

	user.Password = hashed
	user.UpdatedAt = time.Now().UTC()

	if err := u.userRepo.Update(ctx, user); err != nil {
		u.log.ErrorContext(ctx, "failed to update password", slog.String("user_id", user.ID), slog.Any("error", err))
		return err
	}

	_ = u.rateLimiter.Reset(ctx, "auth:login:"+strings.ToLower(user.Username))
	if user.Email != nil && *user.Email != "" {
		_ = u.rateLimiter.Reset(ctx, "auth:login:"+strings.ToLower(*user.Email))
	}

	u.log.InfoContext(ctx, "user password updated", slog.String("user_id", user.ID))
	return nil
}

func (u *authUsecase) recordFailure(ctx context.Context, rateLimitKey string) error {
	if _, _, lockedUntil, _ := u.rateLimiter.RecordFailedAttempt(ctx, rateLimitKey, u.maxAttempts, u.lockDuration); lockedUntil != nil {
		u.log.WarnContext(ctx, "account locked due to repeated failed login attempts", slog.Any("locked_until", lockedUntil))
		return authdomain.ErrTooManyAttempts
	}
	return authdomain.ErrInvalidCredentials
}

func (u *authUsecase) generateTokenPair(user *userdomain.User) (*authdomain.TokenPair, error) {
	now := time.Now()
	accessExpiresAt := now.Add(u.accessDuration)

	accessToken, err := u.jwtManager.GenerateToken(jwt.TokenPayload{
		UserID:   user.ID,
		Email:    ptr.ValOrDefault(user.Email, ""),
		Name:     user.DisplayName(),
		Duration: u.accessDuration,
	})
	if err != nil {
		return nil, err
	}

	refreshToken, err := u.jwtManager.GenerateToken(jwt.TokenPayload{
		UserID:   user.ID,
		Email:    ptr.ValOrDefault(user.Email, ""),
		Name:     user.DisplayName(),
		Duration: u.refreshDuration,
	})
	if err != nil {
		return nil, err
	}

	return &authdomain.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(u.accessDuration.Seconds()),
		ExpiresAt:    accessExpiresAt,
	}, nil
}

func toUserOutput(user *userdomain.User) UserOutput {
	return UserOutput{
		ID:       user.ID,
		Username: user.Username,
		Name:     user.Name,
		Email:    user.Email,
		Status:   user.Status,
	}
}
