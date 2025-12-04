package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"gitlab.crja72.ru/11-go/sentraeus/internal/config"
	"gitlab.crja72.ru/11-go/sentraeus/internal/db"
	"gitlab.crja72.ru/11-go/sentraeus/internal/repository"
)

var testDB *pgxpool.Pool

var userEmail = "admin@admin.admin"
var userRassword = "admin"

func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	if testDB != nil {
		return testDB
	}

	var cfg config.DatabaseConfig
	err := config.LoadConfig("./config/.env", &cfg)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	connStr := db.GetDSN(cfg)
	dbConn, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	testDB = dbConn

	return dbConn
}

func cleanupUsers(t *testing.T, dbConn *pgxpool.Pool) {
	t.Helper()

	_, err := dbConn.Exec(t.Context(), "TRUNCATE users RESTART IDENTITY CASCADE")
	require.NoError(t, err)
}

func TestCreateUser(t *testing.T) {
	t.Parallel()
	dbConn := setupTestDB(t)

	userRepo := repository.NewPostgresUserRepository(dbConn)

	id, err := userRepo.CreateUser(t.Context(), repository.CreateUserPayload{
		Email:          userEmail,
		HashedPassword: userRassword,
	})
	if err != nil {
		t.Errorf("failed to create user: %v", err)
	}

	require.NotEqual(t, id, uuid.Nil)

	cleanupUsers(t, dbConn)
}

func TestFindUserByEmail(t *testing.T) {
	t.Parallel()
	dbConn := setupTestDB(t)

	userRepo := repository.NewPostgresUserRepository(dbConn)
	_, err := userRepo.CreateUser(t.Context(), repository.CreateUserPayload{
		Email:          userEmail,
		HashedPassword: userRassword,
	})
	require.NoError(t, err)

	user, err := userRepo.FindUserByEmail(t.Context(), userEmail)
	if err != nil {
		t.Errorf("failed to find user: %v", err)
	}

	require.Equal(t, userEmail, user.Email)

	cleanupUsers(t, dbConn)
}

func TestFindUserByID(t *testing.T) {
	t.Parallel()
	dbConn := setupTestDB(t)

	userRepo := repository.NewPostgresUserRepository(dbConn)
	_, err := userRepo.CreateUser(t.Context(), repository.CreateUserPayload{
		Email:          userEmail,
		HashedPassword: userRassword,
	})
	require.NoError(t, err)

	user, err := userRepo.FindUserByID(t.Context(), uuid.New())
	if err != nil {
		t.Errorf("failed to find user: %v", err)
	}

	require.Equal(t, userEmail, user.Email)

	cleanupUsers(t, dbConn)
}
