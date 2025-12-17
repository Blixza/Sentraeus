package servicehistory_test

import (
	"context"
	"monitoring_service/internal/config"
	"monitoring_service/internal/db"
	"monitoring_service/internal/db/postgres"
	statushistory "monitoring_service/internal/domain/status_history"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) (*pgxpool.Pool, context.Context, uuid.UUID, uuid.UUID) {
	t.Helper()
	var cfg config.DatabaseConfig

	err := config.LoadConfig("", &cfg)
	require.NoError(t, err)

	dsn := db.GetDSN(cfg)
	ctx := context.Background()
	connCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(connCtx, dsn)
	require.NoError(t, err)
	require.NoError(t, pool.Ping(connCtx))

	sID := uuid.New()
	pID := uuid.New()

	_, err = pool.Exec(ctx, "INSERT INTO project.projects (id, name) VALUES ($1, $2)", pID, "Test Project")
	require.NoError(t, err)

	query := `
		INSERT INTO services (
			id, project_id, name, url, method, expected_status, 
			interval, retry_count, timeout, active, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

	_, err = pool.Exec(ctx, query,
		sID,             // id
		pID,             // project_id
		"Test Service",  // name
		"http://test.ru",// url
		"GET",           // method (решает вашу ошибку)
		200,             // expected_status
		60,              // interval (seconds)
		3,               // retry_count
		10,              // timeout (seconds)
		true,            // active
		time.Now(),      // created_at
	)
	require.NoError(t, err)

	return pool, ctx, sID, pID
}

func teardownTestDB(pool *pgxpool.Pool, ctx context.Context, sID, pID uuid.UUID) {
	_, _ = pool.Exec(ctx, "DELETE FROM service_status_history WHERE service_id = $1", sID)
	_, _ = pool.Exec(ctx, "DELETE FROM services WHERE id = $1", sID)
	_, _ = pool.Exec(ctx, "DELETE FROM projects WHERE id = $1", pID)
	pool.Close()
}

func TestStatusHistory_Create(t *testing.T) {
	pool, ctx, sID, pID := setupTestDB(t)
	defer teardownTestDB(pool, ctx, sID, pID)
	repo := postgres.NewStatusHistoryPool(pool)

	history := &statushistory.ServiceStatusHistory{
		ServiceID: sID,
		Status:    statushistory.StatusUp,
	}

	err := repo.Create(ctx, history)
	if err != nil {
		t.Errorf("Create() failed: %v", err)
	}
}

func TestStatusHistory_LastByServiceID(t *testing.T) {
	pool, ctx, sID, pID := setupTestDB(t)
	defer teardownTestDB(pool, ctx, sID, pID)
	repo := postgres.NewStatusHistoryPool(pool)

	_ = repo.Create(ctx, &statushistory.ServiceStatusHistory{ServiceID: sID, Status: statushistory.StatusUp})

	_, err := repo.LastByServiceID(ctx, sID)
	if err != nil {
		t.Errorf("LastByServiceID() failed: %v", err)
	}
}

func TestStatusHistory_ListByServiceID(t *testing.T) {
	pool, ctx, sID, pID := setupTestDB(t)
	defer teardownTestDB(pool, ctx, sID, pID)
	repo := postgres.NewStatusHistoryPool(pool)

	_ = repo.Create(ctx, &statushistory.ServiceStatusHistory{ServiceID: sID, Status: statushistory.StatusUp})
	_ = repo.Create(ctx, &statushistory.ServiceStatusHistory{ServiceID: sID, Status: statushistory.StatusDown})

	list, err := repo.ListByServiceID(ctx, sID)
	if err != nil {
		t.Errorf("ListByServiceID() failed: %v", err)
	}
	if len(list) == 0 {
		t.Error("Expected records to be found, got 0")
	}
}

func TestStatusHistory_GetLastStatus(t *testing.T) {
	pool, ctx, sID, pID := setupTestDB(t)
	defer teardownTestDB(pool, ctx, sID, pID)
	repo := postgres.NewStatusHistoryPool(pool)

	_ = repo.Create(ctx, &statushistory.ServiceStatusHistory{ServiceID: sID, Status: statushistory.StatusUp})

	_, err := repo.GetLastStatus(ctx, sID)
	if err != nil {
		t.Errorf("GetLastStatus() failed: %v", err)
	}
}