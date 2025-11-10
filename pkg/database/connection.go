package database

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"time"
)

// DBConfig holds database connection configuration
type DBConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// DefaultDBConfig returns sensible default configuration for database connections
func DefaultDBConfig() DBConfig {
	return DBConfig{
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 1 * time.Minute,
	}
}

// ConnectDB establishes a database connection with proper error handling and connection pooling
func ConnectDB(ctx context.Context, connStr string) (*sql.DB, error) {
	return ConnectDBWithConfig(ctx, connStr, DefaultDBConfig())
}

// ConnectDBWithConfig establishes a database connection with custom configuration
func ConnectDBWithConfig(ctx context.Context, connStr string, config DBConfig) (*sql.DB, error) {
	if connStr == "" {
		return nil, fmt.Errorf("database connection string cannot be empty")
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(config.MaxOpenConns)
	db.SetMaxIdleConns(config.MaxIdleConns)
	db.SetConnMaxLifetime(config.ConnMaxLifetime)
	db.SetConnMaxIdleTime(config.ConnMaxIdleTime)

	// Test the connection
	if err := db.PingContext(ctx); err != nil {
		db.Close() // Clean up the connection on failure
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}
