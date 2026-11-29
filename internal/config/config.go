package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

const (
	EnvLocal       = "local"
	EnvDevelopment = "development"
	EnvProduction  = "production"
)

// Config holds application configuration loaded from .env files and environment variables.
type Config struct {
	// Application
	AppName    string `mapstructure:"APP_NAME"`
	AppVersion string `mapstructure:"APP_VERSION"`
	AppPort    string `mapstructure:"APP_PORT"`
	AppEnv     string `mapstructure:"APP_ENV"`

	// Database (PostgreSQL)
	DBHost            string        `mapstructure:"DB_HOST"`
	DBPort            int           `mapstructure:"DB_PORT"`
	DBName            string        `mapstructure:"DB_NAME"`
	DBUser            string        `mapstructure:"DB_USER"`
	DBPassword        string        `mapstructure:"DB_PASSWORD"`
	DBSSLMode         string        `mapstructure:"DB_SSLMODE"`
	DBTimeZone        string        `mapstructure:"DB_TIMEZONE"`
	DBMaxOpenConns    int           `mapstructure:"DB_MAX_OPEN_CONNS"`
	DBMaxIdleConns    int           `mapstructure:"DB_MAX_IDLE_CONNS"`
	DBConnMaxLifetime time.Duration `mapstructure:"DB_CONN_MAX_LIFETIME"`
	DBConnMaxIdleTime time.Duration `mapstructure:"DB_CONN_MAX_IDLE_TIME"`

	// Logging (log/slog)
	LogLevel  string `mapstructure:"LOG_LEVEL"`
	LogFormat string `mapstructure:"LOG_FORMAT"`

	// OpenTelemetry (OpenObserve via OTLP)
	OTelEnabled         bool    `mapstructure:"OTEL_ENABLED"`
	OTelLogPayload      bool    `mapstructure:"OTEL_LOG_PAYLOAD"`
	OTelServiceName     string  `mapstructure:"OTEL_SERVICE_NAME"`
	OTelEndpoint        string  `mapstructure:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	OTelOrg             string  `mapstructure:"OTEL_ORG"`
	OTelAuthUser        string  `mapstructure:"OTEL_AUTH_USER"`
	OTelAuthPassword    string  `mapstructure:"OTEL_AUTH_PASSWORD"`
	OTelTraceSampleRate float64 `mapstructure:"OTEL_TRACE_SAMPLE_RATE"`

	// Authentication & JWT (RS256)
	JWTPrivateKeyPath             string        `mapstructure:"JWT_PRIVATE_KEY_PATH"`
	JWTPublicKeyPath              string        `mapstructure:"JWT_PUBLIC_KEY_PATH"`
	JWTIssuer                     string        `mapstructure:"JWT_ISSUER"`
	JWTAudience                   string        `mapstructure:"JWT_AUDIENCE"`
	JWTExpiration                 time.Duration `mapstructure:"JWT_EXPIRATION"`
	JWTRefreshExpiration          time.Duration `mapstructure:"JWT_REFRESH_EXPIRATION"`
	RefreshTokenCookieName        string        `mapstructure:"REFRESH_TOKEN_COOKIE_NAME"`
	RefreshTokenCookieSecure      bool          `mapstructure:"REFRESH_TOKEN_COOKIE_SECURE"`
	RefreshTokenCookieSameSite    string        `mapstructure:"REFRESH_TOKEN_COOKIE_SAMESITE"`
	RefreshTokenCookiePartitioned bool          `mapstructure:"REFRESH_TOKEN_COOKIE_PARTITIONED"`
	AuthMaxLoginAttempts          int           `mapstructure:"AUTH_MAX_LOGIN_ATTEMPTS"`
	AuthLockoutDuration           time.Duration `mapstructure:"AUTH_LOCKOUT_DURATION"`

	// CORS
	CORSAllowedOrigins []string `mapstructure:"CORS_ALLOWED_ORIGINS"`
}

// Load reads configuration from .env files and environment variables using Viper.
// When searchPaths is omitted, it searches "." and "../..".
func Load(searchPaths ...string) (*Config, error) {
	v := viper.New()

	if len(searchPaths) == 0 {
		searchPaths = []string{".", "../.."}
	}
	for _, p := range searchPaths {
		v.AddConfigPath(p)
	}
	v.SetConfigName(".env")
	v.SetConfigType("env")

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	setDefaults(v)

	if err := v.ReadInConfig(); err != nil {
		var notFoundErr viper.ConfigFileNotFoundError
		if !errors.As(err, &notFoundErr) && !os.IsNotExist(err) {
			slog.Warn("failed to read .env config file; falling back to environment and defaults", slog.Any("error", err))
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("config: failed to decode configuration: %w", err)
	}

	normalize(&cfg, v)

	return &cfg, nil
}

// IsLocal reports whether AppEnv is set to local.
func (c *Config) IsLocal() bool {
	return strings.EqualFold(strings.TrimSpace(c.AppEnv), EnvLocal)
}

// IsDevelopment reports whether AppEnv is set to development.
func (c *Config) IsDevelopment() bool {
	return strings.EqualFold(strings.TrimSpace(c.AppEnv), EnvDevelopment)
}

// IsProduction reports whether AppEnv is set to production.
func (c *Config) IsProduction() bool {
	return strings.EqualFold(strings.TrimSpace(c.AppEnv), EnvProduction)
}

// IsHTTPS reports whether the runtime environment serves traffic over HTTPS (development or production).
func (c *Config) IsHTTPS() bool {
	return c.IsDevelopment() || c.IsProduction()
}

// CookieSecure returns whether refresh token cookies should set the Secure attribute.
func (c *Config) CookieSecure() bool {
	return c.RefreshTokenCookieSecure || c.IsHTTPS()
}

// CookieSameSite returns the normalized SameSite cookie attribute ("Lax", "Strict", or "None").
// Browsers reject SameSite=None over plain HTTP, so it falls back to "Lax" when CookieSecure is false.
func (c *Config) CookieSameSite() string {
	switch strings.ToLower(strings.TrimSpace(c.RefreshTokenCookieSameSite)) {
	case "strict":
		return "Strict"
	case "none":
		if c.CookieSecure() {
			return "None"
		}
		return "Lax"
	default:
		return "Lax"
	}
}

// CookiePartitioned reports whether the refresh token cookie should set CHIPS Partitioned=true.
func (c *Config) CookiePartitioned() bool {
	if !c.CookieSecure() {
		return false
	}
	return c.RefreshTokenCookiePartitioned || strings.EqualFold(c.CookieSameSite(), "None")
}

// Address returns the HTTP listen address in ":port" format.
func (c *Config) Address() string {
	return ":" + strings.TrimPrefix(strings.TrimSpace(c.AppPort), ":")
}

// DSN builds the PostgreSQL connection string from the database configuration.
func (c *Config) DSN() string {
	parts := []string{
		fmt.Sprintf("host=%s", c.DBHost),
		fmt.Sprintf("user=%s", c.DBUser),
	}
	if c.DBPassword != "" {
		parts = append(parts, fmt.Sprintf("password=%s", c.DBPassword))
	}
	parts = append(parts,
		fmt.Sprintf("dbname=%s", c.DBName),
		fmt.Sprintf("port=%d", c.DBPort),
		fmt.Sprintf("sslmode=%s", c.DBSSLMode),
		fmt.Sprintf("TimeZone=%s", c.DBTimeZone),
	)
	return strings.Join(parts, " ")
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("APP_NAME", "made-printing-backend")
	v.SetDefault("APP_VERSION", "0.1.0")
	v.SetDefault("APP_PORT", "8080")
	v.SetDefault("APP_ENV", EnvLocal)

	v.SetDefault("DB_HOST", "localhost")
	v.SetDefault("DB_PORT", 5432)
	v.SetDefault("DB_NAME", "made_printing_db")
	v.SetDefault("DB_USER", "postgres")
	v.SetDefault("DB_PASSWORD", "")
	v.SetDefault("DB_SSLMODE", "disable")
	v.SetDefault("DB_TIMEZONE", "Asia/Jakarta")
	v.SetDefault("DB_MAX_OPEN_CONNS", 25)
	v.SetDefault("DB_MAX_IDLE_CONNS", 5)
	v.SetDefault("DB_CONN_MAX_LIFETIME", "30m")
	v.SetDefault("DB_CONN_MAX_IDLE_TIME", "5m")

	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("LOG_FORMAT", "json")

	v.SetDefault("OTEL_ENABLED", false)
	v.SetDefault("OTEL_SERVICE_NAME", "made-printing-backend")
	v.SetDefault("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:5080")
	v.SetDefault("OTEL_ORG", "default")
	v.SetDefault("OTEL_AUTH_USER", "")
	v.SetDefault("OTEL_AUTH_PASSWORD", "")
	v.SetDefault("OTEL_TRACE_SAMPLE_RATE", 1.0)

	v.SetDefault("JWT_PRIVATE_KEY_PATH", "")
	v.SetDefault("JWT_PUBLIC_KEY_PATH", "")
	v.SetDefault("JWT_ISSUER", "made-printing-backend")
	v.SetDefault("JWT_AUDIENCE", "made-printing-pos")
	v.SetDefault("JWT_EXPIRATION", "8h")
	v.SetDefault("JWT_REFRESH_EXPIRATION", "168h")
	v.SetDefault("REFRESH_TOKEN_COOKIE_NAME", "refresh_token")
	v.SetDefault("REFRESH_TOKEN_COOKIE_SECURE", false)
	v.SetDefault("REFRESH_TOKEN_COOKIE_SAMESITE", "Lax")
	v.SetDefault("REFRESH_TOKEN_COOKIE_PARTITIONED", false)
	v.SetDefault("AUTH_MAX_LOGIN_ATTEMPTS", 5)
	v.SetDefault("AUTH_LOCKOUT_DURATION", "15m")

	v.SetDefault("CORS_ALLOWED_ORIGINS", "")
}

func normalize(cfg *Config, v *viper.Viper) {
	cfg.AppEnv = strings.ToLower(strings.TrimSpace(cfg.AppEnv))
	cfg.OTelEndpoint = strings.TrimRight(strings.TrimSpace(cfg.OTelEndpoint), "/")

	if corsStr := v.GetString("CORS_ALLOWED_ORIGINS"); corsStr != "" && len(cfg.CORSAllowedOrigins) <= 1 {
		cfg.CORSAllowedOrigins = parseCommaList(corsStr)
	} else {
		for i, o := range cfg.CORSAllowedOrigins {
			cfg.CORSAllowedOrigins[i] = strings.TrimSpace(o)
		}
	}
}

func parseCommaList(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
