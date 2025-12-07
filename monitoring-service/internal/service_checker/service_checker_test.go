package servicechecker_test

import (
	"context"
	"errors"
	"monitoring_service/internal/config"
	"monitoring_service/internal/db"
	"monitoring_service/internal/db/postgres"
	"monitoring_service/internal/domain/service"
	statushistory "monitoring_service/internal/domain/status_history"
	"monitoring_service/internal/logger"
	usecase "monitoring_service/internal/service_checker"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

var ErrNotFound = errors.New("not found")

type MockServiceRepo struct {
	Services []*service.Service
}

func (m *MockServiceRepo) Create(s *service.Service) error { return nil } //nolint:revive
func (m *MockServiceRepo) GetByID(id uuid.UUID) (*service.Service, error) { 
	for _, s := range m.Services {
		if s.ID == id {
			return s, nil
		}
	}

	return nil, ErrNotFound
}
func (m *MockServiceRepo) Update(s *service.Service) error         { return nil } //nolint:revive
func (m *MockServiceRepo) Delete(id uuid.UUID) error               { return nil } //nolint:revive
func (m *MockServiceRepo) ListActive() ([]*service.Service, error) { return m.Services, nil }

type MockHistoryRepo struct {
	Histories []*statushistory.ServiceStatusHistory
}

func (m *MockHistoryRepo) Create(h *statushistory.ServiceStatusHistory) error {
	m.Histories = append(m.Histories, h)

	return nil
}
func (m *MockHistoryRepo) ListServices(
	service uuid.UUID, //nolint:revive
	since time.Time, //nolint:revive
) (
	[]*statushistory.ServiceStatusHistory,
	error,
) {
	return nil, nil
}

type MockNotifier struct {
	LastService string
	LastStatus  statushistory.Status
}

func (m *MockNotifier) Notify(serviceName string, status statushistory.Status, msg string) error { //nolint:revive
	m.LastService = serviceName
	m.LastStatus = status

	return nil
}

func TestServiceChecker_CheckAll(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	cfg := config.Load()

	log := logger.FromContext(ctx)

	db, err := db.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to connect to db", zap.Error(err))
	}
	defer db.Close()

	serviceRepo := postgres.NewServiceRepo(db)
	historyRepo := postgres.NewStatusHistoryPool(db)

	checker := usecase.New(serviceRepo, historyRepo, nil)

	services, err := serviceRepo.ListActive(ctx)
	if err != nil {
		log.Error("failed to get services", zap.Error(err))
	}

	checker.CheckAll(ctx)

	for _, s := range services {
		hist, err := historyRepo.LastByServiceID(ctx, s.ID)
		if err != nil {
			log.Error("failed to get history for service", zap.String("service_name", s.Name), zap.Error(err))
		}

		if hist == nil {
			log.Error("no history found for service", zap.String("service_name", s.Name), zap.Error(err))
			
			continue
		}

		require.NoError(t, err)
		require.NotNil(t, hist)
		require.Equal(t, s.ExpectedStatus, hist.HTTPStatus)

		log.Info("history check ok",
			zap.String("service_id", s.ID.String()),
			zap.Int("status", hist.HTTPStatus),
		)
	}
}
