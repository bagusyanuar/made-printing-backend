package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/config"
)

type seederTask struct {
	name string
	run  func(ctx context.Context, db *gorm.DB, log *slog.Logger) error
}

func main() {
	onlyFlag := flag.String("only", "", "comma-separated list of seeders to run (e.g. users,categories); empty runs all")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", slog.Any("error", err))
		os.Exit(1)
	}

	log := initSeedLogger(cfg)
	slog.SetDefault(log)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := config.ConnectDatabase(ctx, cfg, log)
	if err != nil {
		log.ErrorContext(ctx, "failed to connect database for seeding", slog.Any("error", err))
		os.Exit(1)
	}
	defer func() {
		if sqlDB, dbErr := db.DB(); dbErr == nil {
			_ = sqlDB.Close()
		}
	}()

	tasks := []seederTask{
		{name: "users", run: seedUsers},
		{name: "rbac", run: seedRBAC},
		{name: "customer_levels", run: seedCustomerLevels},
	}

	selected := parseSelectedSeeders(*onlyFlag)
	ranCount := 0

	for _, task := range tasks {
		if len(selected) > 0 && !selected[task.name] {
			continue
		}
		log.InfoContext(ctx, "running seeder", slog.String("seeder", task.name))
		if err := task.run(ctx, db, log); err != nil {
			log.ErrorContext(ctx, "seeder failed", slog.String("seeder", task.name), slog.Any("error", err))
			os.Exit(1)
		}
		ranCount++
	}

	if ranCount == 0 {
		fmt.Fprintf(os.Stderr, "no matching seeder found for -only=%q\n", *onlyFlag)
		os.Exit(1)
	}

	log.InfoContext(ctx, "seeding completed successfully", slog.Int("seeders_run", ranCount))
}

func parseSelectedSeeders(raw string) map[string]bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	selected := make(map[string]bool)
	for _, part := range strings.Split(raw, ",") {
		if name := strings.ToLower(strings.TrimSpace(part)); name != "" {
			selected[name] = true
		}
	}
	return selected
}

func initSeedLogger(cfg *config.Config) *slog.Logger {
	level := slog.LevelInfo
	if strings.EqualFold(strings.TrimSpace(cfg.LogLevel), "debug") {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
}
