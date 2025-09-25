package config

import (
	"os"
	"strconv"
	"strings"

	"billing-service/pkg/logger"
)

type Config struct {
	Server   ServerConfig   `json:"server"`
	Database DatabaseConfig `json:"database"`
	Logger   LoggerConfig   `json:"logger"`
}

type ServerConfig struct {
	Port            string `json:"port"`
	Host            string `json:"host"`
	ReadTimeout     int    `json:"read_timeout"`
	WriteTimeout    int    `json:"write_timeout"`
	IdleTimeout     int    `json:"idle_timeout"`
	ShutdownTimeout int    `json:"shutdown_timeout"`
	GinMode         string `json:"gin_mode"`
}

type DatabaseConfig struct {
	Host         string `json:"host"`
	Port         string `json:"port"`
	User         string `json:"user"`
	Password     string `json:"password"`
	DBName       string `json:"db_name"`
	SSLMode      string `json:"ssl_mode"`
	MaxOpenConns int    `json:"max_open_conns"`
	MaxIdleConns int    `json:"max_idle_conns"`
	MaxLifetime  int    `json:"max_lifetime"`
}

type LoggerConfig struct {
	Level logger.LogLevel `json:"level"`
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:            getEnvOrDefault("PORT", "8080"),
			Host:            getEnvOrDefault("HOST", "0.0.0.0"),
			ReadTimeout:     getEnvAsIntOrDefault("READ_TIMEOUT", 30),
			WriteTimeout:    getEnvAsIntOrDefault("WRITE_TIMEOUT", 30),
			IdleTimeout:     getEnvAsIntOrDefault("IDLE_TIMEOUT", 60),
			ShutdownTimeout: getEnvAsIntOrDefault("SHUTDOWN_TIMEOUT", 30),
			GinMode:         getEnvOrDefault("GIN_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Host:         getEnvOrDefault("DB_HOST", "localhost"),
			Port:         getEnvOrDefault("DB_PORT", "5432"),
			User:         getEnvOrDefault("DB_USER", "billing_user"),
			Password:     getEnvOrDefault("DB_PASSWORD", "billing_pass"),
			DBName:       getEnvOrDefault("DB_NAME", "billing_db"),
			SSLMode:      getEnvOrDefault("DB_SSLMODE", "disable"),
			MaxOpenConns: getEnvAsIntOrDefault("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns: getEnvAsIntOrDefault("DB_MAX_IDLE_CONNS", 5),
			MaxLifetime:  getEnvAsIntOrDefault("DB_MAX_LIFETIME", 300),
		},
		Logger: LoggerConfig{
			Level: logger.LogLevel(strings.ToUpper(getEnvOrDefault("LOG_LEVEL", "INFO"))),
		},
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}