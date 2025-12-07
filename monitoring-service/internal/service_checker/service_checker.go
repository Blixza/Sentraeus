// Package servicechecker contains the core logic for health checking services
// in parallel, processing results, and notifying external systems.
package servicechecker

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"monitoring_service/internal/db/postgres"
	"monitoring_service/internal/domain/service"
	statushistory "monitoring_service/internal/domain/status_history"
	"monitoring_service/internal/logger"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// ServiceChecker is the main use case structure responsible for running
// health checks, accessing service and history repositories, and managing notifications.
type ServiceChecker struct {
	ServiceRepo *postgres.ServiceRepo
	HistoryRepo *postgres.StatusHistoryRepo
	Notifier    Notifier
}

// Notifier defines the interface for external notification systems (e.g., Telegram, Slack).
type Notifier interface {
	// Notify sends a notification about a service status change to the external system.
	Notify(serviceName string, status string) error
}

// New creates and returns a new instance of ServiceChecker with all required dependencies.
func New(
	serviceRepo *postgres.ServiceRepo,
	historyRepo *postgres.StatusHistoryRepo,
	notifier Notifier,
) *ServiceChecker {
	return &ServiceChecker{
		ServiceRepo: serviceRepo,
		HistoryRepo: historyRepo,
		Notifier:    notifier,
	}
}

// CheckAll retrieves a list of active services and concurrently executes a
// health check for each one.
func (c *ServiceChecker) CheckAll(ctx context.Context) {
	log := logger.FromContext(ctx)

	services, err := c.ServiceRepo.ListActive(ctx)
	if err != nil {
		log.Error("failed to list active services", zap.Error(err))

		return
	}

	var wg sync.WaitGroup

	for _, s := range services {
		wg.Add(1)

		go func(s *service.Service) {
			defer wg.Done()

			err := c.checkService(ctx, s)
			if err != nil {
				log.Error("failed to check service", zap.String("name", s.Name), zap.Error(err))
			}
		}(s)
	}

	wg.Wait()
}

func (c *ServiceChecker) checkService(ctx context.Context, s *service.Service) error {
	start := time.Now()
	
	var httpStatus int
	
	var status statushistory.Status

	log := logger.FromContext(ctx)

	var respTime int

	client := &http.Client{Timeout: time.Duration(s.Timeout) * time.Second} //nolint:exhaustruct

	req, err := http.NewRequestWithContext(ctx, s.Method, s.URL, nil)
	if err != nil {
		log.Error("request creation error", zap.String("name", s.Name), zap.Error(err))

        return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Error("request execution error", zap.String("name", s.Name), zap.Error(err))

		return fmt.Errorf("failed to execute reqeust: %w", err)
	}

	defer func() {
		err = resp.Body.Close()
		if err != nil {
			log.Error("failed to close response body", zap.Error(err))
		}
	}()

	respTime = int(time.Since(start).Milliseconds())
	httpStatus = resp.StatusCode

	if httpStatus == s.ExpectedStatus {
		status = statushistory.StatusUp
	} else {
		status = statushistory.StatusDown
	}

	history := &statushistory.ServiceStatusHistory{
		ID:           uuid.New(),
		ServiceID:    s.ID,
		Status:       status,
		ResponseTime: respTime,
		HTTPStatus:   httpStatus,
		CheckedAt:    time.Now(),
	}

	err = c.HistoryRepo.Create(ctx, history)
	if err != nil {
		log.Error("history saving error", zap.String("name", s.Name), zap.Error(err))

		return fmt.Errorf("failed to save history: %w", err)
	}

	return nil
}

// func (c *ServiceChecker) notifyIfNeeded(s service.Service, status statushistory.Status) {
// 	if status != statushistory.StatusUp && c.Notifier != nil {
// 		err := c.Notifier.Notify(s.Name, string(status)) //nolint:errcheck
// 		if err != nil {
// 			log.Error("notifying error", zap.Error(err))
			
// 			return fmt.Errorf("failed to notify: %w", err)
// 		}
// 	}

// 	log.Info(
// 		"Service check complete",
// 		zap.String("service_name", s.Name),
// 		zap.String("status_check", string(status)),
// 		zap.Int("http_status", httpStatus),
// 		zap.Int("response_time_ms", respTime),
// 	)

// 	return nil
// }
