package config

import (
	"os"
	"strconv"
	"time"
)

// Config - Runtime configuration for the rate limiter service.
type Config struct {
	RedisAddr  string
	RateLimit  int
	WindowSize time.Duration
	ServerPort string
}

func Load() Config {
	return Config{
		RedisAddr:  getEnv("REDIS_ADDR", "localhost:6379"),
		RateLimit:  getEnvInt("RATE_LIMIT", 10),
		WindowSize: getEnvDuration("WINDOW_SIZE_SECONDS", 60) * time.Second,
		ServerPort: getEnv("SERVER_PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvDuration(key string, fallbackSeconds int) time.Duration {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return time.Duration(i)
		}
	}
	return time.Duration(fallbackSeconds)
}
