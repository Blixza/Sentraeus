package servicehistory_test

import (
	"context"
	"fmt"
	"monitoring_service/internal/config"
	"monitoring_service/internal/db/postgres"
	statushistory "monitoring_service/internal/domain/status_history"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func getConfig() *config.MonitoringServiceConfig {
	var cfg config.MonitoringServiceConfig
	_ = config.LoadConfig("../../config/.local.env", &cfg)
	return &cfg
}

func makeDsn() string  {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable search_path=%s",
		os.Getenv("POSTGRES_HOST"), os.Getenv("POSTGRES_PORT"), os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD"), os.Getenv("POSTGRES_DB"), "monitoring",
	)

	return dsn
}

func setupTestDB(t *testing.T) (*pgxpool.Pool, context.Context, uuid.UUID, uuid.UUID) {
	ctx := context.Background()
	var cfg config.MonitoringServiceConfig
	_ = config.LoadConfig("../../config/.local.env", &cfg)

	dbHost := os.Getenv("POSTGRES_HOST")
	if dbHost == "" || dbHost == "postgres" { dbHost = "localhost" }
	
	dsn := fmt.Sprintf("host=%s port=5432 user=postgres password=2497 dbname=sentraeus sslmode=disable search_path=monitoring", dbHost)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}

	serviceID := uuid.New()
	projectID := uuid.New()

	_, _ = pool.Exec(ctx, "INSERT INTO projects (id, name) VALUES ($1, $2)", projectID, "Test Project")
	_, _ = pool.Exec(ctx, 
		"INSERT INTO services (id, project_id, name, url, method, expected_status, interval, retry_count, timeout) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)",
		serviceID, projectID, "Test Service", "http://localhost", "GET", 200, 60, 1, 10)

	return pool, ctx, serviceID, projectID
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