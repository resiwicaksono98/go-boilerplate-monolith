package config

import (
	"os"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
)

type Config struct {
	Env             string        `validate:"required,oneof=development staging production test"`
	Port            string        `validate:"required"`
	DatabaseURL     string        `validate:"required"`
	RateLimit       int           `validate:"gte=1"`
	RateLimitWindow time.Duration `validate:"gte=1"`
	TimeoutSeconds  int           `validate:"gte=1"`
	CorsAllowOrigins string       `validate:"required"`
}

func Load() (Config, error) {
	env := getEnv("APP_ENV", "development")
	dbDef := ""
	if env == "development" || env == "test" {
		dbDef = "postgres://app:app@localhost:5432/app?sslmode=disable"
	}
	cfg := Config{
		Env:              env,
		Port:             getEnv("APP_PORT", "8080"),
		DatabaseURL:      getEnv("DATABASE_URL", dbDef),
		RateLimit:        getEnvInt("RATE_LIMIT", 100),
		RateLimitWindow:  getEnvDuration("RATE_LIMIT_WINDOW", "1m"),
		TimeoutSeconds:   getEnvInt("HTTP_TIMEOUT_SECONDS", 30),
		CorsAllowOrigins: getEnv("CORS_ALLOW_ORIGINS", "*"),
	}
	v := validator.New()
	err := v.Struct(cfg)
	return cfg, err
}

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}

func getEnvDuration(key, def string) time.Duration {
	s := getEnv(key, def)
	d, err := time.ParseDuration(s)
	if err != nil {
		return time.Minute
	}
	return d
}
