package bootstrap

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"log/slog"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"gorm.io/gorm"

	apidocs "github.com/bagusyanuar/made-printing-backend/docs/api"
	"github.com/bagusyanuar/made-printing-backend/internal/config"
	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	attributemodule "github.com/bagusyanuar/made-printing-backend/internal/modules/attribute"
	attrdomain "github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/domain"
	authmodule "github.com/bagusyanuar/made-printing-backend/internal/modules/auth"
	categorymodule "github.com/bagusyanuar/made-printing-backend/internal/modules/category"
	expensecategorymodule "github.com/bagusyanuar/made-printing-backend/internal/modules/expensecategory"
	productmodule "github.com/bagusyanuar/made-printing-backend/internal/modules/product"
	productdomain "github.com/bagusyanuar/made-printing-backend/internal/modules/product/domain"
	rbacmodule "github.com/bagusyanuar/made-printing-backend/internal/modules/rbac"
	resellermodule "github.com/bagusyanuar/made-printing-backend/internal/modules/reseller"
	suppliermodule "github.com/bagusyanuar/made-printing-backend/internal/modules/supplier"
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
	if cfg.OTelEnabled {
		app.Use(middleware.OTelWithOptions(cfg.OTelServiceName, log, middleware.OTelOptions{
			LogAllPayloads: !cfg.IsProduction() || cfg.OTelLogPayload,
		}))
	}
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

	if !cfg.IsProduction() {
		registerDocsRoutes(app, cfg.AppName)
	}

	jwtManager, err := initJWTManager(cfg, log)
	if err != nil {
		return nil, err
	}

	if db != nil {
		v1 := app.Group("/api/v1")
		txManager := trx.NewGormManager(db)
		rateLimiter := limiter.NewMemoryRateLimiter()

		authmodule.Register(v1, db, jwtManager, rateLimiter, cfg, log)
		rbacCache := rbacmodule.Register(v1, db, jwtManager, txManager, log)
		usermodule.Register(v1, db, jwtManager, txManager, rbacCache, log)
		categorymodule.Register(v1, db, jwtManager, txManager, rbacCache, log)
		resellermodule.Register(v1, db, jwtManager, rbacCache, log)
		suppliermodule.Register(v1, db, jwtManager, txManager, rbacCache, log)
		productRepo := productmodule.Register(v1, db, jwtManager, txManager, rbacCache, log)
		attributemodule.RegisterWithSync(v1, db, jwtManager, txManager, rbacCache, &productOptionSyncAdapter{repo: productRepo}, log)
		expensecategorymodule.Register(v1, db, jwtManager, txManager, rbacCache, log)
	}

	return app, nil
}

type scalarSource struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

func registerDocsRoutes(app *fiber.App, appName string) {
	matches, _ := fs.Glob(apidocs.Specs, "*/*_swagger.json")
	sort.Strings(matches)

	specsByDomain := make(map[string][]byte, len(matches))
	sources := make([]scalarSource, 0, len(matches))
	for _, match := range matches {
		parts := strings.SplitN(match, "/", 2)
		if len(parts) != 2 {
			continue
		}
		domainName := parts[0]
		data, err := fs.ReadFile(apidocs.Specs, match)
		if err != nil {
			continue
		}
		specsByDomain[domainName] = data
		sources = append(sources, scalarSource{
			Title: strings.ToUpper(domainName[:1]) + domainName[1:],
			URL:   fmt.Sprintf("/docs/specs/%s.json", domainName),
		})
	}

	app.Get("/docs/specs/:file", func(c fiber.Ctx) error {
		domainName := strings.TrimSuffix(c.Params("file"), ".json")
		data, ok := specsByDomain[domainName]
		if !ok {
			return response.Fail(c, fiber.StatusNotFound, "DOCS_NOT_FOUND", "openapi specification not found")
		}
		c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)
		return c.Send(data)
	})

	sourcesJSON, err := json.Marshal(sources)
	if err != nil {
		sourcesJSON = []byte("[]")
	}

	scalarHTML := fmt.Sprintf(`<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>%s - API Reference</title>
  </head>
  <body>
    <div id="app"></div>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
    <script>
      Scalar.createApiReference('#app', {
        sources: %s,
        persistAuth: true
      })
    </script>
  </body>
</html>`, html.EscapeString(appName), string(sourcesJSON))

	app.Get("/docs", func(c fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
		return c.SendString(scalarHTML)
	})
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

type productOptionSyncAdapter struct {
	repo productdomain.ProductRepository
}

func (a *productOptionSyncAdapter) FindActiveProductsByOptionIDs(ctx context.Context, optionIDs []string) ([]attrdomain.AffectedProductRef, error) {
	refs, err := a.repo.FindActiveProductsByOptionIDs(ctx, optionIDs)
	if err != nil {
		return nil, err
	}
	out := make([]attrdomain.AffectedProductRef, len(refs))
	for i, r := range refs {
		out[i] = attrdomain.AffectedProductRef{
			OptionID:    r.OptionID,
			ProductID:   r.ProductID,
			ProductName: r.ProductName,
			VariantID:   r.VariantID,
			VariantName: r.VariantName,
		}
	}
	return out, nil
}

func (a *productOptionSyncAdapter) CascadeSoftDeleteByOptionIDs(ctx context.Context, optionIDs []string) error {
	return a.repo.CascadeSoftDeleteByOptionIDs(ctx, optionIDs)
}

func (a *productOptionSyncAdapter) SyncOptionValues(ctx context.Context, optionValues map[string]string) error {
	return a.repo.SyncAttributeOptionValues(ctx, optionValues)
}
