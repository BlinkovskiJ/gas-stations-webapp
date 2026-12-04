package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds runtime configuration for the HTTP server and MySQL database.
type Config struct {
	ServerPort    string
	DBHost        string
	DBPort        int
	DBUser        string
	DBPassword    string
	DBName        string
	AllowedOrigin string
}

// LoadFromEnv loads service settings using environment variables and safe defaults.
func LoadFromEnv() (Config, error) {
	portStr := getEnvOrDefault("DB_PORT", "3306")
	dbPort, err := strconv.Atoi(portStr)
	if err != nil || dbPort <= 0 || dbPort > 65535 {
		return Config{}, fmt.Errorf("invalid DB_PORT %q", portStr)
	}

	cfg := Config{
		ServerPort:    strings.TrimSpace(getEnvOrDefault("SERVER_PORT", "8080")),
		DBHost:        strings.TrimSpace(getEnvOrDefault("DB_HOST", "db")),
		DBPort:        dbPort,
		DBUser:        strings.TrimSpace(getEnvOrDefault("DB_USER", "gasuser")),
		DBPassword:    os.Getenv("DB_PASSWORD"),
		DBName:        strings.TrimSpace(getEnvOrDefault("DB_NAME", "gas_stations_db")),
		AllowedOrigin: strings.TrimSpace(getEnvOrDefault("ALLOWED_ORIGIN", "*")),
	}

	if cfg.ServerPort == "" {
		return Config{}, fmt.Errorf("SERVER_PORT must not be empty")
	}
	if cfg.DBHost == "" || cfg.DBUser == "" || cfg.DBName == "" {
		return Config{}, fmt.Errorf("database host, user, and name are required")
	}

	return cfg, nil
}

// DSN formats a go-sql-driver/mysql connection string with UTF-8 and time parsing enabled.
func (c Config) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
	)
}

func getEnvOrDefault(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}
