package config

import (
	"os"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	RedisHost     string
	RedisPort     string
	RedisPassword string

	ServerPort  string
	ServerEnv   string
	JWTSecret   string
	JWTExpiry   string
	FrontendURL string
}

func Load() *Config {
	return &Config{
		DBHost:        getEnv("DB_HOST", "my-postgres-db.c4zuk6e2waw3.us-east-1.rds.amazonaws.com"),
		DBPort:        getEnv("DB_PORT", "5432"),
		DBUser:        getEnv("DB_USER", "postgres"),
		DBPassword:    getEnv("DB_PASSWORD", "Bharath$102920"),
		DBName:        getEnv("DB_NAME", "postgres"),
		DBSSLMode:     getEnv("DB_SSLMODE", "require"),
		RedisHost:     getEnv("REDIS_HOST", "redis-15930.crce300.ap-south-1-2.ec2.cloud.redislabs.com"),
		RedisPort:     getEnv("REDIS_PORT", "15930"),
		RedisPassword: getEnv("REDIS_PASSWORD", "Bharath$102920"),
		ServerPort:    getEnv("SERVER_PORT", "8080"),
		ServerEnv:     getEnv("SERVER_ENV", "development"),
		JWTSecret:     getEnv("JWT_SECRET", "change-me"),
		JWTExpiry:     getEnv("JWT_EXPIRY_HOURS", "24"),
		FrontendURL:   getEnv("FRONTEND_URL", "http://pulse.local:5173"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
