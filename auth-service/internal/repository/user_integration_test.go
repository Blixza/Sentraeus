package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/config"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/db"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/repository"
)

//nolint:gochecknoglobals
var testDB *pgxpool.Pool

//nolint:gochecknoglobals
var userEmail = "admin@admin.admin"

//nolint:gochecknoglobals
var userRassword = "admin"

func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	if testDB != nil {
		return testDB
	}

	var cfg config.DatabaseConfig

	err := config.LoadConfig("../../config/.env", &cfg)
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

//nolint:paralleltest
func TestCreateUser(t *testing.T) {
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

//nolint:paralleltest
func TestFindUserByEmail(t *testing.T) {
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

//nolint:paralleltest
func TestFindUserByID(t *testing.T) {
	dbConn := setupTestDB(t)

	userRepo := repository.NewPostgresUserRepository(dbConn)
	id, err := userRepo.CreateUser(t.Context(), repository.CreateUserPayload{
		Email:          userEmail,
		HashedPassword: userRassword,
	})
	require.NoError(t, err)

	user, err := userRepo.FindUserByID(t.Context(), id)
	if err != nil {
		t.Errorf("failed to find user: %v", err)
	}

	require.Equal(t, userEmail, user.Email)

	cleanupUsers(t, dbConn)
}
