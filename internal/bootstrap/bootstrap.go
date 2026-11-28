package bootstrap

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"github.com/bagusyanuar/made-printing-backend/internal/config"
	"github.com/bagusyanuar/made-printing-backend/pkg/response"
)

// SetupApp initializes and configures the Fiber application, global middlewares, and base routes.
func SetupApp(cfg *config.Config) *fiber.App {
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

	return app
}
