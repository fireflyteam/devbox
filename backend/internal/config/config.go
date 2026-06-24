package config

import (
	"log"
	"os"
	"strconv"
)

// Config holds all application configuration.
type Config struct {
	Environment string

	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string

	S3Endpoint string
	S3AccessKey string
	S3SecretKey string
	S3Bucket    string
	S3UseSSL    bool

	JWTSecret string
	APIPort   string
}

// Load reads configuration from environment variables.
func Load() *Config {
	cfg := &Config{
		Environment: getEnv("DEVBOX_ENV", "development"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnvInt("DB_PORT", 5432),
		DBUser:     getEnv("DB_USER", "devbox"),
		DBPassword: getEnv("DB_PASSWORD", "devbox"),
		DBName:     getEnv("DB_NAME", "devbox"),

		S3Endpoint:  getEnv("S3_ENDPOINT", "localhost:9000"),
		S3AccessKey: getEnv("S3_ACCESS_KEY", "minioadmin"),
		S3SecretKey: getEnv("S3_SECRET_KEY", "minioadmin"),
		S3Bucket:    getEnv("S3_BUCKET", "devbox"),
		S3UseSSL:    getEnvBool("S3_USE_SSL", false),

		JWTSecret: getEnv("JWT_SECRET", "devbox-dev-secret-change-in-production"),
		APIPort:   getEnv("API_PORT", "8080"),
	}

	log.Printf("[config] loaded environment=%s", cfg.Environment)
	return cfg
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func getEnvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}
