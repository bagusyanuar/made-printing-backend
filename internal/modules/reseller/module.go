package reseller

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/infrastructure"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
)

// Register wires the reseller module dependencies and mounts its HTTP routes.
func Register(
	router fiber.Router,
	db *gorm.DB,
	jwtManager *jwt.Manager,
	checker middleware.PermissionChecker,
	log *slog.Logger,
) {
	repo := infrastructure.NewResellerRepository(db)
	uc := usecase.NewResellerUsecase(repo, log)
	delivery.RegisterResellerRoutes(router, uc, jwtManager, checker, log)
}
