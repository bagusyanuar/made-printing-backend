package attribute

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/infrastructure"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

// Register wires the attribute module dependencies and mounts its HTTP routes.
func Register(
	router fiber.Router,
	db *gorm.DB,
	jwtManager *jwt.Manager,
	txManager trx.Manager,
	checker middleware.PermissionChecker,
	log *slog.Logger,
) {
	RegisterWithSync(router, db, jwtManager, txManager, checker, nil, log)
}

// RegisterWithSync wires the attribute module with a product catalog OptionSyncHook.
func RegisterWithSync(
	router fiber.Router,
	db *gorm.DB,
	jwtManager *jwt.Manager,
	txManager trx.Manager,
	checker middleware.PermissionChecker,
	syncHook domain.OptionSyncHook,
	log *slog.Logger,
) {
	repo := infrastructure.NewAttributeRepository(db)
	uc := usecase.NewAttributeUsecaseWithSync(repo, syncHook, txManager, log)
	delivery.RegisterAttributeRoutes(router, uc, jwtManager, checker, log)
}
