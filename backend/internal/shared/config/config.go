package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName       string
	AppVersion    string
	Environment   string
	Port          string
	DatabasePath  string
	AllowedOrigin string
}

func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		AppName:       getEnv("APP_NAME", "ecommerce-challenge"),
		AppVersion:    getEnv("APP_VERSION", "1.0.0"),
		Environment:   getEnv("ENVIRONMENT", "development"),
		Port:          getEnv("PORT", "8080"),
		DatabasePath:  getEnv("DATABASE_PATH", "./ecommerce.db"),
		AllowedOrigin: getEnv("ALLOWED_ORIGIN", "http://localhost:5173"),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
