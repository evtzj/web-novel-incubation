package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	AppEnv         string
	AppAddr        string
	DatabaseDriver string
	DatabaseURL    string
	CORSOrigins    []string
	SeedDemo       bool
}

func Load() Config {
	return Config{
		AppEnv:         env("APP_ENV", "development"),
		AppAddr:        env("APP_ADDR", "127.0.0.1:8080"),
		DatabaseDriver: env("DATABASE_DRIVER", "sqlite"),
		DatabaseURL:    env("DATABASE_URL", "platform.db"),
		CORSOrigins:    splitCSV(env("CORS_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")),
		SeedDemo:       envBool("SEED_DEMO", true),
	}
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
