package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/config"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/db"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/model"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/repository"
)

func setupDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	var cfg config.DatabaseConfig

	err := config.LoadConfig("../../config/.env", &cfg)
	require.NoError(t, err)

	dsn := db.GetDSN(cfg)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	require.NoError(t, pool.Ping(ctx))

	return pool
}

func getProjectIDByMember(t *testing.T, pgPool *pgxpool.Pool, userID uuid.UUID) uuid.UUID {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var projectID uuid.UUID
	err := pgPool.QueryRow(ctx, `SELECT project_id FROM members WHERE user_id = $1 LIMIT 1`, userID).Scan(&projectID)
	require.NoError(t, err)
	return projectID
}

func createTestUser(t *testing.T, pgPool *pgxpool.Pool) uuid.UUID {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var userID uuid.UUID
	err := pgPool.QueryRow(ctx, `INSERT INTO auth.users (email, hashed_password) VALUES ($1, $2) RETURNING id`, "test", "test").Scan(&userID)
	require.NoError(t, err)
	return userID
}

func removeTestUser(t *testing.T, pgPool *pgxpool.Pool, userID uuid.UUID) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := pgPool.Exec(ctx, `DELETE FROM auth.users WHERE id = $1`, userID)
	require.NoError(t, err)
}

func TestIntegration_Create_ProjectAndMember(t *testing.T) {
	pgPool := setupDB(t)
	defer pgPool.Close()

	repo := repository.NewPostgresProjectRepository(pgPool)

	ctx := context.Background()

	creator := createTestUser(t, pgPool)
	defer removeTestUser(t, pgPool, creator)

	p := model.Project{Name: "test"}

	err := repo.Create(ctx, creator, p)
	require.NoError(t, err)

	projectID := getProjectIDByMember(t, pgPool, creator)
	require.NotEqual(t, uuid.Nil, projectID)

	found, err := repo.FindByID(ctx, projectID)
	require.NoError(t, err)
	require.Equal(t, "test", found.Name)
}

func TestIntegration_Delete_Project(t *testing.T) {
	pgPool := setupDB(t)
	defer pgPool.Close()

	repo := repository.NewPostgresProjectRepository(pgPool)

	ctx := context.Background()

	creator := createTestUser(t, pgPool)
	defer removeTestUser(t, pgPool, creator)

	p := model.Project{Name: "test"}

	err := repo.Create(ctx, creator, p)
	require.NoError(t, err)

	projectID := getProjectIDByMember(t, pgPool, creator)

	err = repo.Delete(ctx, projectID)
	require.NoError(t, err)
}

func TestDeleteProjectNotFound(t *testing.T) {
	pgPool := setupDB(t)
	defer pgPool.Close()

	repo := repository.NewPostgresProjectRepository(pgPool)

	ctx := context.Background()

	err := repo.Delete(ctx, uuid.New())
	require.Error(t, err)
}

func TestIntegration_GetMember(t *testing.T) {
	pgPool := setupDB(t)
	defer pgPool.Close()

	repo := repository.NewPostgresProjectRepository(pgPool)

	ctx := context.Background()

	creator := createTestUser(t, pgPool)
	defer removeTestUser(t, pgPool, creator)

	p := model.Project{Name: "test"}

	err := repo.Create(ctx, creator, p)
	require.NoError(t, err)

	projectID := getProjectIDByMember(t, pgPool, creator)

	member, err := repo.GetMember(ctx, projectID, creator)
	require.NoError(t, err)
	require.Equal(t, "owner", member.Role)
}

func TestFindAllByUserID(t *testing.T) {
	pgPool := setupDB(t)
	defer pgPool.Close()

	repo := repository.NewPostgresProjectRepository(pgPool)

	ctx := context.Background()

	creator := createTestUser(t, pgPool)
	defer removeTestUser(t, pgPool, creator)

	p := model.Project{Name: "test"}

	err := repo.Create(ctx, creator, p)
	require.NoError(t, err)

	projectID := getProjectIDByMember(t, pgPool, creator)

	projects, err := repo.FindAllByUserID(ctx, creator)
	require.NoError(t, err)
	require.Equal(t, 1, len(projects))
	require.Equal(t, projectID, projects[0].ID)
}

func TestFindAllByUserIDNotFound(t *testing.T) {
	pgPool := setupDB(t)
	defer pgPool.Close()

	repo := repository.NewPostgresProjectRepository(pgPool)

	ctx := context.Background()

	projects, err := repo.FindAllByUserID(ctx, uuid.New())
	require.NoError(t, err)
	require.Equal(t, 0, len(projects))
}

func TestGetMemberNotFound(t *testing.T) {
	pgPool := setupDB(t)
	defer pgPool.Close()

	repo := repository.NewPostgresProjectRepository(pgPool)

	ctx := context.Background()

	_, err := repo.GetMember(ctx, uuid.New(), uuid.New())
	require.Error(t, err)
}

func TestFindByIDNotFound(t *testing.T) {
	pgPool := setupDB(t)
	defer pgPool.Close()

	repo := repository.NewPostgresProjectRepository(pgPool)

	ctx := context.Background()

	_, err := repo.FindByID(ctx, uuid.New())
	require.Error(t, err)
}


