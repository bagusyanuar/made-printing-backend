package supplier

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/supplier/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/supplier/infrastructure"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/supplier/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

// Register wires the supplier module dependencies and mounts its HTTP routes.
func Register(
	router fiber.Router,
	db *gorm.DB,
	jwtManager *jwt.Manager,
	txManager trx.Manager,
	checker middleware.PermissionChecker,
	log *slog.Logger,
) {
	repo := infrastructure.NewSupplierRepository(db)
	uc := usecase.NewSupplierUsecase(repo, txManager, log)
	delivery.RegisterSupplierRoutes(router, uc, jwtManager, checker, log)
}
