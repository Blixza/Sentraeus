package db_test

import (
	"context"
	"monitoring_service/internal/db"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPostgresPool_Empty_DSN(t *testing.T) {
	t.Run("Empty DSN", func(t *testing.T) {
		pool, err := db.NewPostgresPool("")
		assert.Nil(t, pool)
		assert.ErrorIs(t, err, db.ErrMissingDSN)
	})
}

func TestNewPostgresPool_Successfull_Connection(t *testing.T) {
	t.Run("Invalid DSN Format", func(t *testing.T) {
		dsn := os.Getenv("DATABASE_URL")
		if dsn == "" {
			dsn = "host=localhost port=5432 user=postgres password=2497 dbname=sentraeus sslmode=disable"
		}

		pool, err := db.NewPostgresPool(dsn)
		if err != nil && (os.Getenv("CI") == "") {
			t.Skipf("Database not available for integration test: %v", err)
		}

		require.NoError(t, err)
		require.NotNil(t, pool)

		err = pool.Ping(context.Background())
		assert.NoError(t, err)

		pool.Close()
	})
}

func TestNewPostgresPool_Failed_Ping(t *testing.T) {
	t.Run("Failed ping", func(t *testing.T) {
		dsn := "host=localhost port=5432 user=postgres password=WRONG_PASSWORD dbname=sentraeus sslmode=disable"

		pool, err := db.NewPostgresPool(dsn)

		assert.Nil(t, pool)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to ping database")
	})
}