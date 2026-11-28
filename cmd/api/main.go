package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/made-printing-backend/internal/bootstrap"
	"github.com/bagusyanuar/made-printing-backend/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", slog.Any("error", err))
		os.Exit(1)
	}

	log := initLogger(cfg)
	slog.SetDefault(log)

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

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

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

func initLogger(cfg *config.Config) *slog.Logger {
	var level slog.Level
	switch strings.ToLower(strings.TrimSpace(cfg.LogLevel)) {
	case "debug":
		level = slog.LevelDebug
	case "warn", "warning":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: level}
	if strings.EqualFold(strings.TrimSpace(cfg.LogFormat), "text") {
		return slog.New(slog.NewTextHandler(os.Stdout, opts))
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, opts))
}
