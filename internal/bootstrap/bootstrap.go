package bootstrap

import (
	"context"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/config"
	usermodule "github.com/bagusyanuar/made-printing-backend/internal/modules/user"
	"github.com/bagusyanuar/made-printing-backend/pkg/response"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

const readinessPingTimeout = 2 * time.Second

// SetupApp initializes and configures the Fiber application, global middlewares, health probes, and module routes.
func SetupApp(cfg *config.Config, db *gorm.DB, log *slog.Logger) *fiber.App {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}

	app := fiber.New(fiber.Config{
		AppName: cfg.AppName,
	})

	app.Use(recover.New())

	app.Get("/", func(c fiber.Ctx) error {
		return response.Success(c, fiber.StatusOK, "welcome to made-printing-backend", fiber.Map{
			"name":    cfg.AppName,
			"version": cfg.AppVersion,
			"env":     cfg.AppEnv,
		})
	})

	app.Get("/health/live", func(c fiber.Ctx) error {
		return response.Success(c, fiber.StatusOK, "service is alive", fiber.Map{
			"status":  "alive",
			"app":     cfg.AppName,
			"version": cfg.AppVersion,
			"env":     cfg.AppEnv,
		})
	})

	app.Get("/health/ready", func(c fiber.Ctx) error {
		if db == nil {
			return response.Fail(c, fiber.StatusServiceUnavailable, "DEPENDENCY_FAILURE", "database is not initialized")
		}

		sqlDB, err := db.DB()
		if err != nil {
			return response.Fail(c, fiber.StatusServiceUnavailable, "DEPENDENCY_FAILURE", "database connection unavailable")
		}

		pingCtx, cancel := context.WithTimeout(c.Context(), readinessPingTimeout)
		defer cancel()

		if err := sqlDB.PingContext(pingCtx); err != nil {
			return response.Fail(c, fiber.StatusServiceUnavailable, "DEPENDENCY_FAILURE", "database ping failed")
		}

		return response.Success(c, fiber.StatusOK, "service is ready", fiber.Map{
			"status":   "ready",
			"database": "up",
		})
	})

	if db != nil {
		v1 := app.Group("/api/v1")
		txManager := trx.NewGormManager(db)
		usermodule.Register(v1, db, txManager, log)
	}

	return app
}
