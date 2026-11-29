package category

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/category/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/category/infrastructure"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/category/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

// Register wires the category module dependencies and mounts its HTTP routes.
func Register(
	router fiber.Router,
	db *gorm.DB,
	jwtManager *jwt.Manager,
	txManager trx.Manager,
	checker middleware.PermissionChecker,
	log *slog.Logger,
) {
	repo := infrastructure.NewCategoryRepository(db)
	uc := usecase.NewCategoryUsecase(repo, txManager, log)
	delivery.RegisterCategoryRoutes(router, uc, jwtManager, checker, log)
}
