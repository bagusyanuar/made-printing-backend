package config

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
	"gorm.io/plugin/opentelemetry/tracing"
)

const (
	dbConnectPingTimeout = 5 * time.Second
	dbSlowQueryThreshold = 200 * time.Millisecond
)

// ConnectDatabase opens a PostgreSQL connection pool using GORM, configures pooling,
// registers otelgorm when OpenTelemetry is enabled, and verifies connectivity.
func ConnectDatabase(ctx context.Context, cfg *Config, log *slog.Logger) (*gorm.DB, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config: nil configuration provided")
	}
	if log == nil {
		log = slog.Default()
	}

	gormLogLevel := gormlogger.Warn
	if !cfg.IsProduction() {
		gormLogLevel = gormlogger.Info
	}

	gLogger := gormlogger.New(
		slog.NewLogLogger(log.Handler(), slog.LevelInfo),
		gormlogger.Config{
			SlowThreshold:             dbSlowQueryThreshold,
			LogLevel:                  gormLogLevel,
			IgnoreRecordNotFoundError: true,
			ParameterizedQueries:      true,
			Colorful:                  false,
		},
	)

	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger:      gLogger,
		PrepareStmt: true,
	})
	if err != nil {
		return nil, fmt.Errorf("config: failed to open database connection: %w", err)
	}

	if cfg.OTelEnabled {
		if err := db.Use(tracing.NewPlugin(
			tracing.WithDBSystem("postgresql"),
			tracing.WithoutQueryVariables(),
		)); err != nil {
			return nil, fmt.Errorf("config: failed to register otelgorm plugin: %w", err)
		}
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("config: failed to unwrap sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.DBConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.DBConnMaxIdleTime)

	pingCtx, cancel := context.WithTimeout(ctx, dbConnectPingTimeout)
	defer cancel()

	if err := sqlDB.PingContext(pingCtx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("config: failed to ping database: %w", err)
	}

	log.InfoContext(ctx, "database connected successfully",
		slog.String("host", cfg.DBHost),
		slog.Int("port", cfg.DBPort),
		slog.String("database", cfg.DBName),
	)

	return db, nil
}
