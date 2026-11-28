package config_test

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/bagusyanuar/made-printing-backend/internal/config"
)

func TestConnectDatabase_NilConfigReturnsError(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := config.ConnectDatabase(context.Background(), nil, logger); err == nil {
		t.Fatal("expected error when config is nil, got nil")
	}
}
