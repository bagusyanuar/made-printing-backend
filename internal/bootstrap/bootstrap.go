package bootstrap

import (
	"context"
	"crypto/rsa"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/config"
	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	authmodule "github.com/bagusyanuar/made-printing-backend/internal/modules/auth"
	usermodule "github.com/bagusyanuar/made-printing-backend/internal/modules/user"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/limiter"
	"github.com/bagusyanuar/made-printing-backend/pkg/response"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

const readinessPingTimeout = 2 * time.Second

// SetupApp initializes and configures the Fiber application, global middlewares, health probes, and module routes.
func SetupApp(cfg *config.Config, db *gorm.DB, log *slog.Logger) (*fiber.App, error) {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}

	app := fiber.New(fiber.Config{
		AppName: cfg.AppName,
	})

	app.Use(recover.New())
	app.Use(middleware.CORS(cfg.CORSAllowedOrigins))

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

	jwtManager, err := initJWTManager(cfg, log)
	if err != nil {
		return nil, err
	}

	if db != nil {
		v1 := app.Group("/api/v1")
		txManager := trx.NewGormManager(db)
		rateLimiter := limiter.NewMemoryRateLimiter()

		authmodule.Register(v1, db, jwtManager, rateLimiter, cfg, log)
		usermodule.Register(v1, db, jwtManager, txManager, log)
	}

	return app, nil
}

func initJWTManager(cfg *config.Config, log *slog.Logger) (*jwt.Manager, error) {
	var privKey *rsa.PrivateKey
	var pubKey *rsa.PublicKey

	if cfg.JWTPrivateKeyPath != "" && cfg.JWTPublicKeyPath != "" {
		privBytes, err := os.ReadFile(cfg.JWTPrivateKeyPath)
		if err != nil {
			return nil, fmt.Errorf("bootstrap: failed to read JWT private key: %w", err)
		}
		pubBytes, err := os.ReadFile(cfg.JWTPublicKeyPath)
		if err != nil {
			return nil, fmt.Errorf("bootstrap: failed to read JWT public key: %w", err)
		}

		privKey, err = jwt.ParsePrivateKeyFromPEM(privBytes)
		if err != nil {
			return nil, fmt.Errorf("bootstrap: failed to parse JWT private key: %w", err)
		}
		pubKey, err = jwt.ParsePublicKeyFromPEM(pubBytes)
		if err != nil {
			return nil, fmt.Errorf("bootstrap: failed to parse JWT public key: %w", err)
		}

		return jwt.NewRSAManager(privKey, pubKey, cfg.JWTIssuer, cfg.JWTAudience), nil
	}

	if cfg.IsProduction() {
		return nil, fmt.Errorf("bootstrap: JWT_PRIVATE_KEY_PATH and JWT_PUBLIC_KEY_PATH are required in production")
	}

	log.Warn("no RSA keypair configured on disk; generating ephemeral 2048-bit RSA keypair", slog.String("env", cfg.AppEnv))
	privKey, pubKey, err := jwt.GenerateRSAKeyPair(2048)
	if err != nil {
		return nil, fmt.Errorf("bootstrap: failed to generate ephemeral RSA keypair: %w", err)
	}

	return jwt.NewRSAManager(privKey, pubKey, cfg.JWTIssuer, cfg.JWTAudience), nil
}
