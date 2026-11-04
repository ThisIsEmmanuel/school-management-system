package config

import (
	"fmt"
	"os"
	"strings"
)

// Config holds every setting the server needs. Values come from environment variables.
type Config struct {
	Port           string
	APIBase        string
	DatabaseURL    string
	JWTSecret      string
	AllowedOrigins []string

	RunMigration   bool
	MigrationsPath string
	RunSeed        bool
	Admin          AdminConfig
}

// AdminConfig is the first administrator that the seed step creates.
type AdminConfig struct {
	Name     string
	Email    string
	Password string
}

// Load reads the environment and checks that the required settings exist.
func Load() (*Config, error) {
	cfg := &Config{
		Port:           getEnv("PORT", "5000"),
		APIBase:        getEnv("API_BASE", "/api"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		AllowedOrigins: splitList(os.Getenv("ALLOWED_ORIGINS")),
		RunMigration:   getEnv("RUN_MIGRATION", "false") == "true",
		MigrationsPath: getEnv("MIGRATIONS_PATH", "migrations/schema.sql"),
		RunSeed:        getEnv("RUN_SEED", "false") == "true",
		Admin: AdminConfig{
			Name:     strings.TrimSpace(os.Getenv("ADMIN_NAME")),
			Email:    strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL"))),
			Password: os.Getenv("ADMIN_PASSWORD"),
		},
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is not set")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

// splitList turns "a, b, c" into []string{"a", "b", "c"}.
func splitList(value string) []string {
	var items []string
	for _, part := range strings.Split(value, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			items = append(items, part)
		}
	}
	return items
}
