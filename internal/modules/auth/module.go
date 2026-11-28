package auth

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/config"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/auth/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/auth/usecase"
	userinfra "github.com/bagusyanuar/made-printing-backend/internal/modules/user/infrastructure"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/limiter"
)

// Register wires the auth module dependencies and mounts its HTTP routes.
func Register(
	router fiber.Router,
	db *gorm.DB,
	jwtManager *jwt.Manager,
	rateLimiter limiter.RateLimiter,
	cfg *config.Config,
	log *slog.Logger,
) {
	userRepo := userinfra.NewUserRepository(db)
	uc := usecase.NewAuthUsecase(userRepo, jwtManager, rateLimiter, usecase.AuthOptions{
		AccessDuration:  cfg.JWTExpiration,
		RefreshDuration: cfg.JWTRefreshExpiration,
		MaxAttempts:     cfg.AuthMaxLoginAttempts,
		LockDuration:    cfg.AuthLockoutDuration,
	}, log)

	delivery.RegisterAuthRoutes(router, uc, jwtManager, delivery.CookieConfig{
		Name:        cfg.RefreshTokenCookieName,
		Secure:      cfg.CookieSecure(),
		SameSite:    cfg.CookieSameSite(),
		Partitioned: cfg.CookiePartitioned(),
		MaxAge:      cfg.JWTRefreshExpiration,
	}, log)
}
