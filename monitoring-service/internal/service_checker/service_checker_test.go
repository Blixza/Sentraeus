package servicechecker_test

import (
	"context"
	"monitoring_service/internal/domain/service"
	statushistory "monitoring_service/internal/domain/status_history"
	servicechecker "monitoring_service/internal/service_checker"
	mock_broker "monitoring_service/test/mocks/broker"
	mock_service "monitoring_service/test/mocks/service"
	mock_statushistory "monitoring_service/test/mocks/status_history"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestServiceChecker_RecoveryTriggersKafka(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK) 
    }))
	defer mockServer.Close()

	mockServiceRepo := mock_service.NewMockRepository(ctrl)
    mockHistoryRepo := mock_statushistory.NewMockRepository(ctrl)
    mockProducer := mock_broker.NewMockProducer(ctrl)
    nopLogger := zap.NewNop()

	ctx := context.Background()
	serviceID := uuid.New()

	svc := &service.Service{
        ID: serviceID,
        Name: "Recovering Service",
        URL: mockServer.URL,
        Interval: 1,
		ExpectedStatus: http.StatusOK,
    }

	mockHistoryRepo.EXPECT().GetLastStatus(gomock.Any(), serviceID).
		Return(statushistory.StatusDown, nil).
		Times(1)

	mockHistoryRepo.EXPECT().Create(gomock.Any(), gomock.Any()).
        DoAndReturn(func(ctx context.Context, history *statushistory.ServiceStatusHistory) error {
            assert.Equal(t, statushistory.StatusUp, history.Status)
            assert.Equal(t, serviceID, history.ServiceID)
            return nil
        }).
        Times(1)
        
    mockProducer.EXPECT().Produce(gomock.Any(), gomock.Any(), gomock.Any()).
        Return(nil).
        Times(1)
        
    mockServiceRepo.EXPECT().ListActive(gomock.Any()).Times(0)

	checker := servicechecker.New(mockServiceRepo, mockHistoryRepo, mockProducer, nopLogger, nil)

	err := checker.ProcessCheckService(ctx, svc)

	assert.NoError(t, err, "ProcessCheckService should complete successfully.")
}