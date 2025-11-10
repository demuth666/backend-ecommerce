package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"time"
)

// LoadDBConfigFromEnv loads database configuration from environment variables
// with fallback to defaults if not specified
func LoadDBConfigFromEnv() DBConfig {
	config := DefaultDBConfig()

	if maxOpen := os.Getenv("DB_MAX_OPEN_CONNS"); maxOpen != "" {
		if val, err := strconv.Atoi(maxOpen); err == nil && val > 0 {
			config.MaxOpenConns = val
		}
	}

	if maxIdle := os.Getenv("DB_MAX_IDLE_CONNS"); maxIdle != "" {
		if val, err := strconv.Atoi(maxIdle); err == nil && val > 0 {
			config.MaxIdleConns = val
		}
	}

	if maxLifetime := os.Getenv("DB_CONN_MAX_LIFETIME"); maxLifetime != "" {
		if val, err := time.ParseDuration(maxLifetime); err == nil && val > 0 {
			config.ConnMaxLifetime = val
		}
	}

	if maxIdleTime := os.Getenv("DB_CONN_MAX_IDLE_TIME"); maxIdleTime != "" {
		if val, err := time.ParseDuration(maxIdleTime); err == nil && val > 0 {
			config.ConnMaxIdleTime = val
		}
	}

	return config
}

// ConnectDBFromEnv establishes a database connection using environment-based configuration
func ConnectDBFromEnv(ctx context.Context, connStr string) (*sql.DB, error) {
	config := LoadDBConfigFromEnv()
	return ConnectDBWithConfig(ctx, connStr, config)
}

// CloseDB safely closes the database connection with proper error handling
func CloseDB(db *sql.DB) error {
	if db == nil {
		return nil
	}
	
	if err := db.Close(); err != nil {
		return fmt.Errorf("failed to close database connection: %w", err)
	}
	
	return nil
}

// HealthCheck performs a health check on the database connection
func HealthCheck(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return fmt.Errorf("database connection is nil")
	}
	
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}
	
	return nil
}