// Package db provides utility functions for database connection strings.
package db

import (
	"context"
	"fmt"
	"net"
	"time"

	"monitoring_service/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

const connectionTimeout = 5 * time.Second

// NewPostgresPool creates a new PostgreSQL connection pool.
func NewPostgresPool(dsn string) (*pgxpool.Pool, error) {
	if dsn == "" {
		// Assuming ErrMissingDSN is an exported error variable (must be defined elsewhere in package db)
		return nil, ErrMissingDSN
	}

	ctx, cancel := context.WithTimeout(context.Background(), connectionTimeout)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database NewPostgresPool: %w", err)
	}

	err = pool.Ping(ctx)
	if err != nil {
		pool.Close()

		return nil, fmt.Errorf("failed to ping database NewPostgresPool: %w", err)
	}

	return pool, nil
}

// GetDSN constructs a Data Source Name (DSN) string for connecting to the PostgreSQL database.
func GetDSN(databaseConfig config.DatabaseConfig) string {
	return fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable&search_path=%s",
		databaseConfig.User,
		databaseConfig.Password,
		net.JoinHostPort(databaseConfig.Host, databaseConfig.Port),
		databaseConfig.DBName,
		databaseConfig.PostgresSchema,
	)
}

// GetMigrationDSN constructs a DSN string suitable for database migration tools.
func GetMigrationDSN(databaseConfig config.DatabaseConfig) string {
	return fmt.Sprintf("pgx5://%s:%s@%s/%s?sslmode=disable&search_path=%s",
		databaseConfig.User,
		databaseConfig.Password,
		net.JoinHostPort(databaseConfig.Host, databaseConfig.Port),
		databaseConfig.DBName,
		databaseConfig.PostgresSchema,
	)
}
