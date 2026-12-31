package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds validated runtime settings loaded from environment variables.
type Config struct {
	App      AppConfig
	Postgres PostgresConfig
	Redis    RedisConfig
	MinIO    MinIOConfig
	JWT      JWTConfig
	Midtrans MidtransConfig
	CORS     CORSConfig
	Admin    AdminConfig
	SMTP     SMTPConfig
}

// SMTPConfig holds Gmail SMTP settings for password-reset mail.
type SMTPConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

func (c SMTPConfig) Enabled() bool {
	return c.Host != "" && c.Port != "" && c.Username != "" && c.Password != "" && c.From != ""
}

// AdminConfig optionally bootstraps a local/store admin account on startup.
type AdminConfig struct {
	Email    string
	Password string
	Name     string
}

type AppConfig struct {
	Env         string
	Port        string
	FrontendURL string
	// TrustedProxies lists reverse proxies allowed to set X-Forwarded-For.
	TrustedProxies []string
}

type PostgresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DB       string
	SSLMode  string
	DSN      string
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
	Addr     string
}

type MinIOConfig struct {
	Endpoint       string
	PublicEndpoint string
	AccessKey      string
	SecretKey      string
	Bucket         string
	UseSSL         bool
}

type JWTConfig struct {
	Secret     string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

type MidtransConfig struct {
	IsProduction       bool
	ServerKey          string
	ClientKey          string
	MerchantID         string
	SignatureSecretKey string // SHA512 webhook verify; falls back to ServerKey if empty
}

type CORSConfig struct {
	AllowedOrigins []string
}

// Load reads and validates required environment variables.
func Load() (*Config, error) {
	appEnv := getEnv("APP_ENV", "local")
	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}

	accessMinutes, err := getEnvInt("JWT_ACCESS_TTL_MINUTES", 15)
	if err != nil {
		return nil, fmt.Errorf("JWT_ACCESS_TTL_MINUTES: %w", err)
	}
	refreshHours, err := getEnvInt("JWT_REFRESH_TTL_HOURS", 168)
	if err != nil {
		return nil, fmt.Errorf("JWT_REFRESH_TTL_HOURS: %w", err)
	}

	redisDB, err := getEnvInt("REDIS_DB", 0)
	if err != nil {
		return nil, fmt.Errorf("REDIS_DB: %w", err)
	}

	pgHost := getEnv("POSTGRES_HOST", "localhost")
	pgPort := getEnv("POSTGRES_PORT", "5432")
	pgUser := os.Getenv("POSTGRES_USER")
	pgPassword := os.Getenv("POSTGRES_PASSWORD")
	pgDB := os.Getenv("POSTGRES_DB")
	pgSSL := getEnv("POSTGRES_SSLMODE", "disable")
	if pgUser == "" || pgPassword == "" || pgDB == "" {
		return nil, fmt.Errorf("POSTGRES_USER, POSTGRES_PASSWORD, and POSTGRES_DB are required")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=%s",
			pgUser, pgPassword, pgHost, pgPort, pgDB, pgSSL,
		)
	}

	redisHost := getEnv("REDIS_HOST", "localhost")
	redisPort := getEnv("REDIS_PORT", "6379")

	cfg := &Config{
		App: AppConfig{
			Env:            appEnv,
			Port:           getEnv("APP_PORT", "8080"),
			FrontendURL:    getEnv("FRONTEND_URL", "http://localhost:3000"),
			TrustedProxies: loadTrustedProxies(appEnv),
		},
		Postgres: PostgresConfig{
			Host:     pgHost,
			Port:     pgPort,
			User:     pgUser,
			Password: pgPassword,
			DB:       pgDB,
			SSLMode:  pgSSL,
			DSN:      dsn,
		},
		Redis: RedisConfig{
			Host:     redisHost,
			Port:     redisPort,
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       redisDB,
			Addr:     redisHost + ":" + redisPort,
		},
		MinIO: MinIOConfig{
			Endpoint:       os.Getenv("MINIO_ENDPOINT"),
			PublicEndpoint: getEnv("MINIO_PUBLIC_ENDPOINT", "http://localhost:9000"),
			AccessKey:      os.Getenv("MINIO_ACCESS_KEY"),
			SecretKey:      os.Getenv("MINIO_SECRET_KEY"),
			Bucket:         getEnv("MINIO_BUCKET", "sneakvault-products"),
			UseSSL:         getEnvBool("MINIO_USE_SSL", false),
		},
		JWT: JWTConfig{
			Secret:     jwtSecret,
			AccessTTL:  time.Duration(accessMinutes) * time.Minute,
			RefreshTTL: time.Duration(refreshHours) * time.Hour,
		},
		Midtrans: MidtransConfig{
			IsProduction:       getEnvBool("MIDTRANS_IS_PRODUCTION", false),
			ServerKey:          os.Getenv("MIDTRANS_SERVER_KEY"),
			ClientKey:          os.Getenv("MIDTRANS_CLIENT_KEY"),
			MerchantID:         os.Getenv("MIDTRANS_MERCHANT_ID"),
			SignatureSecretKey: os.Getenv("MIDTRANS_SIGNATURE_SECRET_KEY"),
		},
		CORS: CORSConfig{
			AllowedOrigins: splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
		},
		Admin: AdminConfig{
			Email:    strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL"))),
			Password: os.Getenv("ADMIN_PASSWORD"),
			Name:     getEnv("ADMIN_NAME", "SneakVault Admin"),
		},
		SMTP: SMTPConfig{
			Host:     getEnv("SMTP_HOST", "smtp.gmail.com"),
			Port:     getEnv("SMTP_PORT", "587"),
			Username: strings.TrimSpace(os.Getenv("SMTP_USERNAME")),
			Password: strings.ReplaceAll(strings.TrimSpace(os.Getenv("SMTP_PASSWORD")), " ", ""),
			From:     strings.TrimSpace(os.Getenv("SMTP_FROM")),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// loadTrustedProxies defaults to the Nginx service of deploy/docker-compose.prod.yml
// in production. The default is in code so stacks deployed from an older compose
// file do not put every visitor behind Nginx into one rate limit bucket.
func loadTrustedProxies(appEnv string) []string {
	fallback := ""
	if appEnv == "production" {
		fallback = "nginx"
	}
	return splitCSV(getEnv("TRUSTED_PROXIES", fallback))
}

func (c *Config) validate() error {
	if c.App.Port == "" {
		return fmt.Errorf("APP_PORT is required")
	}
	if c.MinIO.Endpoint == "" || c.MinIO.AccessKey == "" || c.MinIO.SecretKey == "" {
		return fmt.Errorf("MINIO_ENDPOINT, MINIO_ACCESS_KEY, and MINIO_SECRET_KEY are required")
	}
	if c.Midtrans.ServerKey == "" || c.Midtrans.ClientKey == "" {
		return fmt.Errorf("MIDTRANS_SERVER_KEY and MIDTRANS_CLIENT_KEY are required")
	}
	if len(c.CORS.AllowedOrigins) == 0 {
		return fmt.Errorf("CORS_ALLOWED_ORIGINS must include at least one origin")
	}
	return nil
}

// IsLocal reports whether the process runs in the local/development profile.
func (c *Config) IsLocal() bool {
	return c.App.Env == "local" || c.App.Env == "development" || c.App.Env == "dev"
}

func getEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid integer %q", raw)
	}
	return value, nil
}

func getEnvBool(key string, fallback bool) bool {
	raw := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if raw == "" {
		return fallback
	}
	return raw == "1" || raw == "true" || raw == "yes"
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
