package rbac

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/infrastructure"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

// Register wires the RBAC module dependencies, mounts its HTTP routes, and returns the permission cache.
func Register(
	router fiber.Router,
	db *gorm.DB,
	jwtManager *jwt.Manager,
	txManager trx.Manager,
	log *slog.Logger,
) *usecase.RBACCache {
	repo := infrastructure.NewRBACRepository(db)
	cache := usecase.NewRBACCache(repo)
	uc := usecase.NewRBACUsecase(repo, txManager, cache, log)
	delivery.RegisterRBACRoutes(router, uc, jwtManager, cache, log)
	return cache
}
