package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	DB     DBConfig
	Server ServerConfig
	Retry  RetryConfig
}

type RetryConfig struct {
	MaxRetries     int
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
	BackoffFactor  float64
}

type DBConfig struct {
	// URL が設定されている場合は他のフィールドより優先して使用する（CI の DATABASE_URL など）。
	URL      string
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// DSN returns a pgx-compatible connection string.
// DATABASE_URL が設定されている場合はその値をそのまま返す。
func (c DBConfig) DSN() string {
	if c.URL != "" {
		return c.URL
	}
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode,
	)
}

type ServerConfig struct {
	Port int
}

func Load() *Config {
	return &Config{
		DB: DBConfig{
			URL:      getEnv("DATABASE_URL", ""),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "bookstore"),
			Password: getEnv("DB_PASSWORD", "bookstore"),
			DBName:   getEnv("DB_NAME", "bookstore"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Server: ServerConfig{
			Port: getEnvInt("SERVER_PORT", 8080),
		},
		Retry: RetryConfig{
			MaxRetries:     getEnvInt("RETRY_MAX_RETRIES", 3),
			InitialBackoff: time.Duration(getEnvInt("RETRY_INITIAL_BACKOFF_MS", 100)) * time.Millisecond,
			MaxBackoff:     time.Duration(getEnvInt("RETRY_MAX_BACKOFF_MS", 2000)) * time.Millisecond,
			BackoffFactor:  getEnvFloat("RETRY_BACKOFF_FACTOR", 2.0),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return defaultValue
}

func getEnvFloat(key string, defaultValue float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return defaultValue
}
