package usecase

import (
	"errors"
	"monitoring_service/internal/domain/service"
	statushistory "monitoring_service/internal/domain/status_history"
	"testing"
	"time"

	"github.com/google/uuid"
)

type MockServiceRepo struct {
	Services []*service.Service
}

func (m *MockServiceRepo) Create(s *service.Service) error { return nil }
func (m *MockServiceRepo) GetByID(id uuid.UUID) (*service.Service, error) {
	for _, s := range m.Services {
		if s.ID == id {
			return s, nil
		}
	}
	return nil, errors.New("not found")
}
func (m *MockServiceRepo) Update(s *service.Service) error         { return nil }
func (m *MockServiceRepo) Delete(id uuid.UUID) error               { return nil }
func (m *MockServiceRepo) ListActive() ([]*service.Service, error) { return m.Services, nil }

type MockHistoryRepo struct {
	Histories []*statushistory.ServiceStatusHistory
}

func (m *MockHistoryRepo) Create(h *statushistory.ServiceStatusHistory) error {
	m.Histories = append(m.Histories, h)
	return nil
}
func (m *MockHistoryRepo) ListByService(service uuid.UUID, since time.Time) ([]*statushistory.ServiceStatusHistory, error) {
	return nil, nil
}

type MockNotifier struct {
	LastService string
	LastStatus  statushistory.Status
}

func (m *MockNotifier) Notify(serviceName string, status statushistory.Status, msg string) error {
	m.LastService = serviceName
	m.LastStatus = status
	return nil
}

func TestServiceChecker_CheckAll_ServiceUp(t *testing.T) {
	svc := &service.Service{
		ID:             uuid.New(),
		Name:           "Test Service",
		URL:            "https://httpbin.org/status/200",
		Method:         "GET",
		ExpectedStatus: 200,
		Interval:       5,
		RetryCount:     0,
		Timeout:        2,
		Active:         true,
	}

	serviceRepo := &MockServiceRepo{Services: []*service.Service{svc}}
	historyRepo := &MockHistoryRepo{}
	notifier := &MockNotifier{}

	checker := &ServiceChecker{
		ServiceRepo: serviceRepo,
		HistoryRepo: historyRepo,
		Notifier:    notifier,
	}

	checker.CheckAll()

	time.Sleep(1 * time.Second)

	if historyRepo.Histories[0].Status != statushistory.StatusUp {
		t.Fatal("Expected status UP")
	}

	if notifier.LastService != "" {
		t.Fatal("Notifier should not be called for UP service")
	}
}
