// Package db provides utility functions for database connection strings.
package db

import (
	"fmt"
	"net"

	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/config"
)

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
