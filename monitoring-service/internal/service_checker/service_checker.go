// Package usecase provides functionality for checking service status.
package usecase

import (
	"context"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"monitoring_service/internal/db/postgres"
	"monitoring_service/internal/domain/service"
	statushistory "monitoring_service/internal/domain/status_history"

	"github.com/google/uuid"
)

const (
	// StatusUp represents a service status indicating it is up.
	StatusUp statushistory.Status = "UP"

	// StatusDown represents a service status indicating it is down.
	StatusDown statushistory.Status = "DOWN"

	// StatusTimeout represents a service status indicating it timed out.
	StatusTimeout statushistory.Status = "TIMEOUT"

	// StatusError represents a service status indicating an error occurred.
	StatusError statushistory.Status = "ERROR"
)

// ServiceChecker struct represents a service checker.
type ServiceChecker struct {
	ServiceRepo *postgres.ServiceRepo
	HistoryRepo *postgres.StatusHistoryRepo
	Notifier    Notifier
}

// Notifier interface defines the contract for notifying about service status changes.
type Notifier interface {
	Notify(serviceName string, status string) error
}

// New creates a new ServiceChecker instance.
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

// CheckAll checks all active services and updates their status.
func (c *ServiceChecker) CheckAll(ctx context.Context) {
	services, err := c.ServiceRepo.ListActive(ctx)
	if err != nil {
		log.Println("failed to list active services: ", err)

		return
	}

	var wg sync.WaitGroup

	for _, s := range services {
		wg.Add(1)

		go func(s service.Service) {
			defer wg.Done()

			c.checkService(ctx, s)
		}(s)
	}

	wg.Wait()
}

func (c *ServiceChecker) checkService(ctx context.Context, s service.Service) {
	start := time.Now()

	var httpStatus int

	var respTime int

	status := statushistory.StatusError

	//nolint:exhaustruct
	client := &http.Client{Timeout: time.Duration(s.Timeout) * time.Second}

	req, err := http.NewRequestWithContext(ctx, s.Method, s.URL, nil)
	if err != nil {
		respTime = int(time.Since(start).Milliseconds())

		log.Printf("%s: request creation error: %v", s.Name, err)
		c.saveStatus(ctx, s, status, httpStatus, respTime)
		c.notifyIfNeeded(s, status)
		log.Printf("[%s] status: %s, http: %d, responseTime: %dms", s.Name, status, httpStatus, respTime)

		return
	}

	resp, err := client.Do(req)
	if err != nil {
		respTime = int(time.Since(start).Milliseconds())

		var ne net.Error

		ok := errors.As(err, &ne)

		switch {
		case errors.Is(err, context.DeadlineExceeded):
			status = statushistory.StatusTimeout
		case ok && ne.Timeout():
			status = statushistory.StatusTimeout
		default:
			status = statushistory.StatusError
		}

		log.Printf("%s: request error: %v", s.Name, err)
		c.saveStatus(ctx, s, status, httpStatus, respTime)
		c.notifyIfNeeded(s, status)
		log.Printf("[%s] status: %s, http: %d, responseTime: %dms", s.Name, status, httpStatus, respTime)

		return
	}
	defer resp.Body.Close()

	// Connection reuse
	_, _ = io.Copy(io.Discard, resp.Body)

	respTime = int(time.Since(start).Milliseconds())
	httpStatus = resp.StatusCode

	if resp.StatusCode == s.ExpectedStatus {
		status = statushistory.StatusUp
	} else {
		status = statushistory.StatusDown
	}

	c.saveStatus(ctx, s, status, httpStatus, respTime)
	c.notifyIfNeeded(s, status)
	log.Printf("[%s] status: %s, http: %d, responseTime: %dms", s.Name, status, httpStatus, respTime)
}

func (c *ServiceChecker) saveStatus(
	ctx context.Context,
	s service.Service,
	status statushistory.Status,
	httpStatus,
	respTime int,
) {
	history := &statushistory.ServiceStatusHistory{
		ID:           uuid.New(),
		ServiceID:    s.ID,
		Status:       status,
		ResponseTime: respTime,
		HTTPStatus:   httpStatus,
		CheckedAt:    time.Now(),
	}

	err := c.HistoryRepo.Create(ctx, history)
	if err != nil {
		log.Printf("%s: failed to save history: %v", s.Name, err)
	}
}

func (c *ServiceChecker) notifyIfNeeded(s service.Service, status statushistory.Status) {
	if status != statushistory.StatusUp && c.Notifier != nil {
		err := c.Notifier.Notify(s.Name, string(status))
		if err != nil {
			log.Printf("%s: failed to notify: %v", s.Name, err)
		}
	}
}
