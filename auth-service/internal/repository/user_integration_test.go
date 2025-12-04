package repository_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.crja72.ru/11-go/sentraeus/internal/config"
	"gitlab.crja72.ru/11-go/sentraeus/internal/db"
)

var testDB *pgxpool.Pool

func setupTestDB(t *testing.T) *pgxpool.Pool {
	var cfg config.DatabaseConfig
	err := config.LoadConfig("", &cfg)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if testDB != nil {
		return testDB
	}

	connStr := db.GetDSN(cfg)
	dbConn, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	testDB = dbConn

	return dbConn
}
