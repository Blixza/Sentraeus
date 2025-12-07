// Package db provides utility functions for establishing and managing
// connections to the PostgreSQL database.
package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// DefaultPostgresPoolTimeoutSeconds is the default maximum time, in seconds, 
	// to wait for the database connection pool to initialize.
	DefaultPostgresPoolTimeoutSeconds = 5
)

// NewPostgresPool establishes a new connection pool to the PostgreSQL database
// specified by the DSN. It performs an initial connection check (ping) 
// with a predefined timeout.
func NewPostgresPool(dsn string) (*pgxpool.Pool, error) {
	if dsn == "" {
		// Assuming ErrMissingDSN is an exported error variable (must be defined elsewhere in package db)
		return nil, ErrMissingDSN
	}

	ctx, cancel := context.WithTimeout(context.Background(), DefaultPostgresPoolTimeoutSeconds*time.Second)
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
