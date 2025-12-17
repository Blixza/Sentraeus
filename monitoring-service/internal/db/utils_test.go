package db_test

import (
	"monitoring_service/internal/config"
	"monitoring_service/internal/db"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetDSN(t *testing.T) {
	str := db.GetDSN(config.DatabaseConfig{
		Host:           "localhost",
		Port:           "5432",
		User:           "postgres",
		Password:       "postgres",
		DBName:         "sentraeus",
		PostgresSchema: "public",
	})

	require.Equal(t, "postgres://postgres:postgres@localhost:5432/sentraeus?sslmode=disable&search_path=public", str)
}

func TestGetMigrationDSN(t *testing.T) {
	str := db.GetMigrationDSN(config.DatabaseConfig{
		Host:           "localhost",
		Port:           "5432",
		User:           "postgres",
		Password:       "postgres",
		DBName:         "sentraeus",
		PostgresSchema: "public",
	})

	require.Equal(t, "pgx5://postgres:postgres@localhost:5432/sentraeus?sslmode=disable&search_path=public", str)
}
