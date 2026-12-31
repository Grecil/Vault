package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL    string
	Port           string
	ClerkSecretKey string
	AppURL         string // where the frontend lives, used to redirect share links

	// Name of the header the hosting proxy puts the real client address in.
	// Empty means the connection address is used and forwarding headers are ignored.
	ClientIPHeader string

	MinIOEndpoint  string
	MinIOAccessKey string
	MinIOSecretKey string
	MinIOBucket    string
	MinIOPublicURL string // address browsers use, when it differs from the endpoint

	DefaultQuota int64 // bytes
	MaxQuota     int64 // bytes
	MaxFileSize  int64 // bytes

	RatePerSecond float64
	RateBurst     int
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	var errs []error
	number := func(key string, fallback float64) float64 {
		value, err := strconv.ParseFloat(env(key, fmt.Sprint(fallback)), 64)
		if err != nil || value <= 0 {
			errs = append(errs, fmt.Errorf("%s must be a positive number", key))
		}
		return value
	}
	const mb = 1 << 20

	scheme := "http"
	if env("MINIO_USE_SSL", "false") == "true" {
		scheme = "https"
	}
	endpoint := env("MINIO_ENDPOINT", "localhost:9000")

	cfg := &Config{
		DatabaseURL: env("DATABASE_URL", fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			env("DB_HOST", "localhost"), env("DB_PORT", "5432"), env("DB_USER", "filevault_user"),
			env("DB_PASSWORD", "filevault_password"), env("DB_NAME", "filevault"), env("DB_SSL_MODE", "disable"))),
		Port:           env("PORT", "8080"),
		ClerkSecretKey: os.Getenv("CLERK_SECRET_KEY"),
		AppURL:         env("APP_URL", "http://localhost:3000"),
		ClientIPHeader: os.Getenv("CLIENT_IP_HEADER"),
		MinIOEndpoint:  scheme + "://" + endpoint,
		MinIOAccessKey: env("MINIO_ACCESS_KEY", "minioadmin"),
		MinIOSecretKey: env("MINIO_SECRET_KEY", "minioadmin123"),
		MinIOBucket:    env("MINIO_BUCKET", "files"),
		MinIOPublicURL: env("MINIO_PUBLIC_URL", scheme+"://"+endpoint),
		DefaultQuota:   int64(number("DEFAULT_STORAGE_QUOTA_MB", 100) * mb),
		MaxQuota:       int64(number("MAX_STORAGE_QUOTA_MB", 10240) * mb),
		MaxFileSize:    int64(number("MAX_FILE_SIZE_MB", 10) * mb),
		RatePerSecond:  number("RATE_LIMIT_PER_SECOND", 10),
		RateBurst:      int(number("RATE_LIMIT_BURST_SIZE", 40)),
	}
	if cfg.ClerkSecretKey == "" {
		errs = append(errs, errors.New("CLERK_SECRET_KEY is required"))
	}
	return cfg, errors.Join(errs...)
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
