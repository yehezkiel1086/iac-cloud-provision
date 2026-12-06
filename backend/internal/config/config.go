package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
	AppEnv            string
	HTTPPort          string
	DatabaseURL       string
	RedisAddr         string
	RedisPassword     string
	RabbitMQURL       string
	JWTSecret         string
	JWTTTL            time.Duration
	UploadDir         string
	MaxUploadMB       int64
	AdminSeedEmail    string
	AdminSeedPassword string
}

// Load reads configuration from environment variables and fails fast when required values are missing or invalid.
func Load() (*Config, error) {
	var missing []string

	req := func(key string) string {
		val := strings.TrimSpace(os.Getenv(key))
		if val == "" {
			missing = append(missing, key)
		}
		return val
	}

	opt := func(key, fallback string) string {
		val := strings.TrimSpace(os.Getenv(key))
		if val == "" {
			return fallback
		}
		return val
	}

	cfg := &Config{
		AppEnv:            opt("APP_ENV", "development"),
		HTTPPort:          opt("HTTP_PORT", "8080"),
		DatabaseURL:       req("DATABASE_URL"),
		RedisAddr:         req("REDIS_ADDR"),
		RedisPassword:     os.Getenv("REDIS_PASSWORD"),
		RabbitMQURL:       req("RABBITMQ_URL"),
		JWTSecret:         req("JWT_SECRET"),
		UploadDir:         opt("UPLOAD_DIR", "./uploads"),
		AdminSeedEmail:    strings.TrimSpace(os.Getenv("ADMIN_SEED_EMAIL")),
		AdminSeedPassword: os.Getenv("ADMIN_SEED_PASSWORD"),
	}

	if cfg.AdminSeedEmail != "" && strings.TrimSpace(cfg.AdminSeedPassword) == "" {
		missing = append(missing, "ADMIN_SEED_PASSWORD")
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}

	ttlRaw := opt("JWT_TTL", "15m")
	ttl, err := time.ParseDuration(ttlRaw)
	if err != nil || ttl <= 0 {
		return nil, fmt.Errorf("invalid JWT_TTL %q: must be a positive duration", ttlRaw)
	}
	cfg.JWTTTL = ttl

	maxUploadRaw := opt("MAX_UPLOAD_MB", "5")
	maxUpload, err := strconv.ParseInt(maxUploadRaw, 10, 64)
	if err != nil || maxUpload <= 0 {
		return nil, fmt.Errorf("invalid MAX_UPLOAD_MB %q: must be a positive integer", maxUploadRaw)
	}
	cfg.MaxUploadMB = maxUpload

	if cfg.HTTPPort == "" {
		return nil, errors.New("HTTP_PORT cannot be empty")
	}

	return cfg, nil
}
