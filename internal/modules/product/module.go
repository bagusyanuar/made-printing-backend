package product

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	attrinfra "github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/infrastructure"
	catinfra "github.com/bagusyanuar/made-printing-backend/internal/modules/category/infrastructure"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/product/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/product/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/product/infrastructure"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/product/usecase"
	resellerinfra "github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/infrastructure"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

// Register wires the product module dependencies, mounts its HTTP routes, and returns its repository.
func Register(
	router fiber.Router,
	db *gorm.DB,
	jwtManager *jwt.Manager,
	txManager trx.Manager,
	checker middleware.PermissionChecker,
	log *slog.Logger,
) domain.ProductRepository {
	repo := infrastructure.NewProductRepository(db)
	catReader := infrastructure.NewCategoryReaderAdapter(catinfra.NewCategoryRepository(db))
	attrReader := infrastructure.NewAttributeReaderAdapter(attrinfra.NewAttributeRepository(db))
	levelReader := infrastructure.NewCustomerLevelReaderAdapter(resellerinfra.NewResellerRepository(db))

	uc := usecase.NewProductUsecase(repo, catReader, attrReader, levelReader, txManager, log)
	delivery.RegisterProductRoutes(router, uc, jwtManager, checker, log)
	return repo
}
