package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

const defaultTracingEndpoint = "http://172.24.241.67:4317"

type Config struct {
	Port        string
	LogLevel    string
	PostgresDSN string

	JWTSecret string
	JWTTTL    time.Duration

	AdminEmail    string
	AdminPassword string

	TracingEndpoint string
	Environment     string
	LokiURL         string
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		logrus.Debug("No .env file found, using process environment")
	}

	ttl := 24 * time.Hour
	if raw := getEnv("JWT_TTL", ""); raw != "" {
		if parsed, err := time.ParseDuration(raw); err == nil {
			ttl = parsed
		} else {
			logrus.WithError(err).Warn("invalid JWT_TTL; using 24h")
		}
	}

	return &Config{
		Port:            getEnv("PORT", "8084"),
		LogLevel:        getEnv("LOGLEVEL", "info"),
		PostgresDSN:     getEnv("POSTGRES_DSN", ""),
		JWTSecret:       getEnv("AUTH_JWT_SECRET", "dev-jwt-secret-change-me"),
		JWTTTL:          ttl,
		AdminEmail:      strings.ToLower(strings.TrimSpace(getEnv("AUTH_ADMIN_EMAIL", ""))),
		AdminPassword:   getEnv("AUTH_ADMIN_PASSWORD", ""),
		TracingEndpoint: getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", defaultTracingEndpoint),
		Environment:     getEnv("ENVIRONMENT", "development"),
		LokiURL:         getEnv("LOKI_URL", ""),
	}
}

func (c *Config) Validate() error {
	var problems []string

	if strings.TrimSpace(c.PostgresDSN) == "" {
		problems = append(problems, "POSTGRES_DSN is required")
	}
	if strings.TrimSpace(c.JWTSecret) == "" {
		problems = append(problems, "AUTH_JWT_SECRET is required")
	}
	if c.Port == "" {
		problems = append(problems, "PORT is required")
	}
	if (c.AdminEmail == "") != (c.AdminPassword == "") {
		problems = append(problems, "AUTH_ADMIN_EMAIL and AUTH_ADMIN_PASSWORD must be set together")
	}

	if len(problems) > 0 {
		return fmt.Errorf("invalid configuration: %s", strings.Join(problems, "; "))
	}

	return nil
}
