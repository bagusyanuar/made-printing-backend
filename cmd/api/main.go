package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/made-printing-backend/internal/bootstrap"
	"github.com/bagusyanuar/made-printing-backend/internal/config"
	"github.com/bagusyanuar/made-printing-backend/internal/telemetry"
)

// @title           Made Printing ERP & POS API
// @version         1.0
// @description     Digital Printing ERP & Offline-First POS Backend built with Go, Fiber v3, GORM, OpenTelemetry, and PowerSync.
// @license.name    Proprietary

// @host            localhost:8080
// @BasePath        /api/v1

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Type "Bearer" followed by a space and your JWT token.
func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", slog.Any("error", err))
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	otelProviders, otelErr := telemetry.Init(ctx, cfg)
	log := telemetry.NewLogger(cfg, otelProviders)
	slog.SetDefault(log)

	if otelErr != nil {
		log.Warn("failed to initialize OpenTelemetry; continuing without OTLP export", slog.Any("error", otelErr))
	} else if cfg.OTelEnabled {
		log.Info("OpenTelemetry initialized",
			slog.String("otel_service_name", cfg.OTelServiceName),
			slog.String("otel_endpoint", cfg.OTelEndpoint),
			slog.String("otel_org", cfg.OTelOrg),
		)
	}

	log.Info("configuration loaded",
		slog.String("app_name", cfg.AppName),
		slog.String("app_version", cfg.AppVersion),
		slog.String("app_env", cfg.AppEnv),
		slog.String("app_port", cfg.AppPort),
		slog.String("db_host", cfg.DBHost),
		slog.Int("db_port", cfg.DBPort),
		slog.String("db_name", cfg.DBName),
		slog.Bool("otel_enabled", cfg.OTelEnabled),
		slog.Int("cors_origins_count", len(cfg.CORSAllowedOrigins)),
	)

	db, err := config.ConnectDatabase(ctx, cfg, log)
	if err != nil {
		log.ErrorContext(ctx, "failed to initialize database", slog.Any("error", err))
		os.Exit(1)
	}

	app, err := bootstrap.SetupApp(cfg, db, log)
	if err != nil {
		log.ErrorContext(ctx, "failed to initialize application", slog.Any("error", err))
		os.Exit(1)
	}

	app.Hooks().OnPreShutdown(func() error {
		log.Info("shutdown signal received, draining in-flight requests")
		return nil
	})
	app.Hooks().OnPostShutdown(func(shutdownErr error) error {
		if shutdownErr != nil {
			log.Error("graceful shutdown finished with error", slog.Any("error", shutdownErr))
		}
		if sqlDB, dbErr := db.DB(); dbErr == nil {
			if closeErr := sqlDB.Close(); closeErr != nil {
				log.Error("failed to close database connection", slog.Any("error", closeErr))
			} else {
				log.Info("database connection closed")
			}
		}
		if otelProviders != nil {
			flushCtx, flushCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer flushCancel()
			if otelErr := otelProviders.Shutdown(flushCtx); otelErr != nil {
				log.Warn("failed to flush OpenTelemetry providers", slog.Any("error", otelErr))
			}
		}
		return nil
	})

	log.Info("starting HTTP server",
		slog.String("address", cfg.Address()),
		slog.String("env", cfg.AppEnv),
	)

	if err := app.Listen(cfg.Address(), fiber.ListenConfig{
		GracefulContext: ctx,
		ShutdownTimeout: 10 * time.Second,
	}); err != nil {
		log.Error("server stopped unexpectedly", slog.Any("error", err))
		os.Exit(1)
	}

	log.Info("server shut down gracefully")
}
