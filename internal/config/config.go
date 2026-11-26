package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds the application settings read from environment variables.
type Config struct {
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	AppPort    string
}

// Load reads the .env file (if present) and returns the configuration.
func Load() Config {
	// Inside Docker the variables come from the environment, so a missing .env is fine.
	_ = godotenv.Load()

	return Config{
		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBName:     getEnv("DB_NAME", "users_db"),
		DBUser:     getEnv("DB_USER", "users_user"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		AppPort:    getEnv("APP_PORT", "8080"),
	}
}

// getEnv returns the value of an environment variable or a fallback if it is empty.
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
