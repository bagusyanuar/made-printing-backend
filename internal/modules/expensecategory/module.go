package expensecategory

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	catinfra "github.com/bagusyanuar/made-printing-backend/internal/modules/category/infrastructure"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/expensecategory/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/expensecategory/infrastructure"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/expensecategory/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

// Register wires the expensecategory module dependencies and mounts its HTTP routes.
func Register(
	router fiber.Router,
	db *gorm.DB,
	jwtManager *jwt.Manager,
	txManager trx.Manager,
	checker middleware.PermissionChecker,
	log *slog.Logger,
) {
	repo := infrastructure.NewExpenseCategoryRepository(db)
	catReader := infrastructure.NewProductCategoryReaderAdapter(catinfra.NewCategoryRepository(db))
	uc := usecase.NewExpenseCategoryUsecase(repo, catReader, txManager, log)
	delivery.RegisterExpenseCategoryRoutes(router, uc, jwtManager, checker, log)
}
