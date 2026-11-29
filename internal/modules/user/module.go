package user

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/user/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/user/infrastructure"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/user/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

// Register wires the user module dependencies and mounts its HTTP routes.
func Register(
	router fiber.Router,
	db *gorm.DB,
	jwtManager *jwt.Manager,
	txManager trx.Manager,
	checker middleware.PermissionChecker,
	log *slog.Logger,
) {
	repo := infrastructure.NewUserRepository(db)
	uc := usecase.NewUserUsecase(repo, txManager, log)
	delivery.RegisterUserRoutes(router, uc, jwtManager, checker, log)
}
