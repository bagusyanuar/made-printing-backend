package config_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bagusyanuar/made-printing-backend/internal/config"
)

func TestLoad_Defaults(t *testing.T) {
	dir := t.TempDir()

	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cfg == nil {
		t.Fatal("expected non-nil config")
	}

	if cfg.AppName != "made-printing-backend" {
		t.Errorf("expected AppName=made-printing-backend, got %q", cfg.AppName)
	}
	if cfg.AppPort != "8080" {
		t.Errorf("expected AppPort=8080, got %q", cfg.AppPort)
	}
	if cfg.DBHost != "localhost" || cfg.DBPort != 5432 {
		t.Errorf("unexpected DB defaults: host=%q port=%d", cfg.DBHost, cfg.DBPort)
	}
	if cfg.DBTimeZone != "Asia/Jakarta" {
		t.Errorf("expected DBTimeZone=Asia/Jakarta, got %q", cfg.DBTimeZone)
	}
	if cfg.JWTExpiration != 8*time.Hour {
		t.Errorf("expected JWTExpiration=8h, got %v", cfg.JWTExpiration)
	}
	if cfg.IsProduction() {
		t.Error("expected IsProduction()=false in default development env")
	}
}

func TestLoad_DotEnvFile(t *testing.T) {
	dir := t.TempDir()
	envContent := `APP_NAME=custom-printing-api
APP_PORT=9090
APP_ENV=production
DB_HOST=127.0.0.1
DB_PORT=5433
DB_NAME=printing_prod
DB_USER=printing_user
DB_PASSWORD=secret
OTEL_ENABLED=true
OTEL_EXPORTER_OTLP_ENDPOINT=http://openobserve:5080/
OTEL_ORG=made_printing
CORS_ALLOWED_ORIGINS=https://pos.madeprinting.id, https://admin.madeprinting.id
`
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(envContent), 0o600); err != nil {
		t.Fatalf("failed to write temp .env: %v", err)
	}

	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.AppName != "custom-printing-api" {
		t.Errorf("expected AppName=custom-printing-api, got %q", cfg.AppName)
	}
	if cfg.Address() != ":9090" {
		t.Errorf("expected Address=:9090, got %q", cfg.Address())
	}
	if !cfg.IsProduction() {
		t.Error("expected IsProduction()=true")
	}
	if cfg.DBPort != 5433 || cfg.DBName != "printing_prod" {
		t.Errorf("unexpected DB config: port=%d name=%q", cfg.DBPort, cfg.DBName)
	}
	if !cfg.OTelEnabled || cfg.OTelEndpoint != "http://openobserve:5080" {
		t.Errorf("expected OTelEnabled=true and trimmed endpoint, got enabled=%v endpoint=%q", cfg.OTelEnabled, cfg.OTelEndpoint)
	}
	if len(cfg.CORSAllowedOrigins) != 2 || cfg.CORSAllowedOrigins[0] != "https://pos.madeprinting.id" || cfg.CORSAllowedOrigins[1] != "https://admin.madeprinting.id" {
		t.Errorf("unexpected CORSAllowedOrigins: %v", cfg.CORSAllowedOrigins)
	}
}

func TestLoad_EnvOverridesDotEnv(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_PORT=8081\nDB_NAME=from_file\n"), 0o600); err != nil {
		t.Fatalf("failed to write temp .env: %v", err)
	}

	t.Setenv("APP_PORT", "9999")
	t.Setenv("DB_NAME", "from_env")
	t.Setenv("JWT_EXPIRATION", "24h")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000, http://localhost:5173")

	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.AppPort != "9999" {
		t.Errorf("expected env override APP_PORT=9999, got %q", cfg.AppPort)
	}
	if cfg.DBName != "from_env" {
		t.Errorf("expected env override DB_NAME=from_env, got %q", cfg.DBName)
	}
	if cfg.JWTExpiration != 24*time.Hour {
		t.Errorf("expected JWTExpiration=24h, got %v", cfg.JWTExpiration)
	}
	if len(cfg.CORSAllowedOrigins) != 2 {
		t.Fatalf("expected 2 CORS origins, got %d (%v)", len(cfg.CORSAllowedOrigins), cfg.CORSAllowedOrigins)
	}
}

func TestLoad_InvalidDurationReturnsError(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JWT_EXPIRATION", "not-a-duration")

	if _, err := config.Load(dir); err == nil {
		t.Fatal("expected error for invalid JWT_EXPIRATION duration, got nil")
	}
}

func TestConfig_DSN(t *testing.T) {
	cfg := &config.Config{
		DBHost:     "localhost",
		DBPort:     5432,
		DBName:     "made_printing_db",
		DBUser:     "postgres",
		DBPassword: "",
		DBSSLMode:  "disable",
		DBTimeZone: "Asia/Jakarta",
	}

	gotNoPass := cfg.DSN()
	wantNoPass := "host=localhost user=postgres dbname=made_printing_db port=5432 sslmode=disable TimeZone=Asia/Jakarta"
	if gotNoPass != wantNoPass {
		t.Errorf("DSN() without password:\ngot:  %q\nwant: %q", gotNoPass, wantNoPass)
	}

	cfg.DBPassword = "secret"
	gotWithPass := cfg.DSN()
	wantWithPass := "host=localhost user=postgres password=secret dbname=made_printing_db port=5432 sslmode=disable TimeZone=Asia/Jakarta"
	if gotWithPass != wantWithPass {
		t.Errorf("DSN() with password:\ngot:  %q\nwant: %q", gotWithPass, wantWithPass)
	}
}
