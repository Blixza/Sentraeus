package servicechecker_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"monitoring_service/internal/config"
	"monitoring_service/internal/db"
	"monitoring_service/internal/db/postgres"
	"monitoring_service/internal/domain/service"
	statushistory "monitoring_service/internal/domain/status_history"
	usecase "monitoring_service/internal/service_checker"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

var ErrNotFound = errors.New("not found")

type MockServiceRepo struct {
	Services []*service.Service
}

func (m *MockServiceRepo) Create(s *service.Service) error {
	_ = s

	return nil
}
func (m *MockServiceRepo) GetByID(id uuid.UUID) (*service.Service, error) {
	for _, s := range m.Services {
		if s.ID == id {
			return s, nil
		}
	}

	return nil, ErrNotFound
}
func (m *MockServiceRepo) Update(s *service.Service) error {
	_ = s

	return nil
}
func (m *MockServiceRepo) Delete(id uuid.UUID) error {
	_ = id

	return nil
}
func (m *MockServiceRepo) ListActive() ([]*service.Service, error) { return m.Services, nil }

type MockHistoryRepo struct {
	Histories []*statushistory.ServiceStatusHistory
}

func (m *MockHistoryRepo) Create(h *statushistory.ServiceStatusHistory) error {
	m.Histories = append(m.Histories, h)

	return nil
}
func (m *MockHistoryRepo) ListServices(
	serviceID uuid.UUID,
	since time.Time,
) ([]*statushistory.ServiceStatusHistory, error) {
	_ = serviceID
	_ = since

	return nil, nil
}

type MockNotifier struct {
	LastService string
	LastStatus  statushistory.Status
}

// Notify sends a notification about a service status change to Telegram.
func (m *MockNotifier) Notify(serviceName string, status statushistory.Status, msg string) error {
	m.LastService = serviceName
	m.LastStatus = status

	_ = msg

	return nil
}

func TestServiceChecker_CheckAll(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	var cfg config.DatabaseConfig

	config.LoadConfig(".env", &cfg)

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
	)

	db, err := db.NewPostgresPool(dsn)
	if err != nil {
		t.Error("failed to connect to db", zap.Error(err))
	}
	defer db.Close()

	serviceRepo := postgres.NewServiceRepo(db)
	historyRepo := postgres.NewStatusHistoryPool(db)

	checker := usecase.New(serviceRepo, historyRepo, nil, nil, nil) // TODO

	services, err := serviceRepo.ListActive(ctx)
	if err != nil {
		t.Error("failed to get services", err)
	}

	checker.CheckAll(ctx)

	for _, s := range services {
		hist, err := historyRepo.LastByServiceID(ctx, s.ID)

		require.NotZero(t, hist, "no history found for service %s", s.Name)
		require.NoError(t, err)
		require.NotNil(t, hist)
		require.Equal(t, s.ExpectedStatus, hist.HTTPStatus)
	}
}
