// Package servicechecker contains the core logic for health checking services
// in parallel, processing results, and notifying external systems.
package servicechecker

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"monitoring_service/internal/db/postgres"
	"monitoring_service/internal/domain/service"
	statushistory "monitoring_service/internal/domain/status_history"
	"monitoring_service/internal/kafka/broker"
	"monitoring_service/internal/kafka/events"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// IServiceChecker is an interface for the ServiceChecker use case.
type IServiceChecker interface {
	CheckAll(ctx context.Context)
	CheckService(ctx context.Context, s *service.Service) (*CheckResult, error)
	ProcessCheckService(ctx context.Context, s *service.Service) error
}

// ServiceChecker is the main use case structure responsible for running
// health checks, accessing service and history repositories, and managing notifications.
type ServiceChecker struct {
	ServiceRepo *postgres.ServiceRepo
	HistoryRepo *postgres.StatusHistoryRepo
	Producer    *broker.KafkaProducer
	log         *zap.Logger
	Notifier    Notifier
}

// CheckResult holds data from a single healthcheck
type CheckResult struct {
	Status       statushistory.Status
	ResponseTime int
	HTTPStatus   int
	ErrorMessage string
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
	producer *broker.KafkaProducer,
	log *zap.Logger,
	notifier Notifier,
) *ServiceChecker {
	return &ServiceChecker{
		ServiceRepo: serviceRepo,
		HistoryRepo: historyRepo,
		Producer:    producer,
		log:         log,
		Notifier:    notifier,
	}
}

// CheckAll retrieves a list of active services and concurrently executes a
// health check for each one.
func (c *ServiceChecker) CheckAll(ctx context.Context) {
	services, err := c.ServiceRepo.ListActive(ctx)
	if err != nil {
		c.log.Error("failed to list active services", zap.Error(err))

		return
	}

	var wg sync.WaitGroup

	for _, s := range services {
		wg.Add(1)

		go func(s *service.Service) {
			defer wg.Done()

			err := c.ProcessCheckService(ctx, s)
			if err != nil {
				c.log.Error("failed to check service", zap.String("name", s.Name), zap.Error(err))
			}
		}(s)
	}

	wg.Wait()
}

// CheckService executes HTTP health check and returns raw results
func (c *ServiceChecker) CheckService(ctx context.Context, s *service.Service) (*CheckResult, error) {
	start := time.Now()

	log := c.log.With(zap.String("service_name", s.Name), zap.String("url", s.URL))

	client := &http.Client{Timeout: time.Duration(s.Timeout) * time.Second}
	req, err := http.NewRequestWithContext(ctx, s.Method, s.URL, nil)
	if err != nil {
		log.Error("request creation error", zap.Error(err))

		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := client.Do(req)
	respTime := int(time.Since(start).Milliseconds())

	if err != nil {
		log.Error("request execution error (network/timeout)", zap.Error(err))

		return &CheckResult{
			Status:       statushistory.StatusDown,
			ResponseTime: respTime,
			HTTPStatus:   0,
			ErrorMessage: err.Error(),
		}, nil // Nil because failure is captured in CheckResult
	}

	defer func() {
		err := resp.Body.Close()
		if err != nil {
			log.Error("responsy body closing error", zap.Error(err))
		}
	}()

	httpStatus := resp.StatusCode

	status := statushistory.StatusDown
	if httpStatus == s.ExpectedStatus {
		status = statushistory.StatusUp
	}

	return &CheckResult{
		Status:       status,
		ResponseTime: respTime,
		HTTPStatus:   httpStatus,
	}, nil
}

func (c *ServiceChecker) ProcessCheckService(ctx context.Context, s *service.Service) error {
	log := c.log.With(zap.String("service_name", s.Name))

	result, err := c.CheckService(ctx, s)
	if err != nil {
		return fmt.Errorf("initial check setup failed: %w", err)
	}

	history := &statushistory.ServiceStatusHistory{
		ID:           uuid.New(),
		ServiceID:    s.ID,
		Status:       result.Status,
		ResponseTime: result.ResponseTime,
		HTTPStatus:   result.HTTPStatus,
		CheckedAt:    time.Now(),
	}

	err = c.HistoryRepo.Create(ctx, history)
	if err != nil {
		log.Error("failed to save history to repository", zap.Error(err))

		return fmt.Errorf("failed to save history: %w", err)
	}

	log.Info("history record saved", zap.String("status", string(history.Status)))

	if history.Status != statushistory.StatusUp {
		err = c.publishStatusEvent(ctx, history, s, s.URL, result.ErrorMessage)
		if err != nil {
			log.Error("status event publish on kafka error", zap.Error(err))
		}
	}

	return nil
}

func (c *ServiceChecker) publishStatusEvent(
	ctx context.Context,
	history *statushistory.ServiceStatusHistory,
	s *service.Service,
	url string,
	errorMessage string,
) error {
	log := c.log.With(zap.String("service_id", history.ServiceID.String()))

	oldStatus, err := c.HistoryRepo.GetLastStatus(ctx, s.ID)
	if err != nil {
		log.Warn("previous status retrieving error", zap.Error(err))

		oldStatus = history.Status
	}

	newStatus := history.Status

	if oldStatus == newStatus {
		log.Debug("status unchanged; skipping kafka event publishing", zap.String("status", string(newStatus)))

		return nil
	}

	messageDetail := fmt.Sprintf("status changed from %s to %s. HTTP: %d, Response Time: %dms",
		string(oldStatus), string(newStatus), history.HTTPStatus, history.ResponseTime,
	)

	if errorMessage != "" {
		messageDetail = fmt.Sprintf("%s error details: %s", messageDetail, errorMessage)
	}

	event := events.StatusEvent{
		ServiceName: s.Name,
		ServiceURL:  s.URL,
		OldStatus:   string(oldStatus),
		NewStatus:   string(newStatus),
		Timestamp:   history.CheckedAt,
		Message:     messageDetail,
	}

	payload, err := json.Marshal(event)
	if err != nil {
		log.Error("status event marshal error", zap.Error(err))

		return fmt.Errorf("failed to marshal event: %w", err)
	}

	key := history.ServiceID.String()
	err = c.Producer.Produce(ctx, []byte(key), payload)
	if err != nil {
		log.Error("kafka production failed during status change", zap.Error(err), zap.String("service_name", s.Name))

		return fmt.Errorf("failed to send kafka event: %w", err)
	}

	log.Info("status change event published to kafka",
		zap.String("from", string(oldStatus)),
		zap.String("to", string(newStatus)))

	return nil
}
