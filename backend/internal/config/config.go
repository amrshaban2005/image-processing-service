package config

import "os"

type Config struct {
	HTTPPort    string
	PostgresDSN string
	JWTSecret   string
	StoragePath string
}

func Load() *Config {
	return &Config{HTTPPort: getEnv("HTTP_PORT", "8080"), PostgresDSN: getEnv(
		"POSTGRES_DSN",
		"postgres://postgres:postgres@localhost:5432/image_processing?sslmode=disable"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		StoragePath: getEnv("STORAGE_PATH", "./storage"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
