package usecase

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"monitoring_service/internal/db/postgres"
	"monitoring_service/internal/domain/service"
	statushistory "monitoring_service/internal/domain/status_history"

	"github.com/google/uuid"
)

const (
	StatusUp      statushistory.Status = "UP"
	StatusDown    statushistory.Status = "DOWN"
	StatusTimeout statushistory.Status = "TIMEOUT"
	StatusError   statushistory.Status = "ERROR"
)

type ServiceChecker struct {
	ServiceRepo *postgres.ServiceRepo
	HistoryRepo *postgres.StatusHistoryRepo
	Notifier    Notifier
}

type Notifier interface {
	Notify(serviceName string, status string) error
}

func New(serviceRepo *postgres.ServiceRepo, historyRepo *postgres.StatusHistoryRepo, notifier Notifier) *ServiceChecker {
	return &ServiceChecker{
		ServiceRepo: serviceRepo,
		HistoryRepo: historyRepo,
		Notifier:    notifier,
	}
}

func (c *ServiceChecker) CheckAll(ctx context.Context) {
	services, err := c.ServiceRepo.ListActive(ctx)
	if err != nil {
		log.Println("failed to list active services: ", err)

		return
	}

	var wg sync.WaitGroup

	for _, s := range services {
		wg.Add(1)

		go func(s *service.Service) {
			defer wg.Done()

			c.checkService(ctx, s)
		}(s)
	}

	wg.Wait()
}

func (c *ServiceChecker) checkService(ctx context.Context, s *service.Service) {
	start := time.Now()
	httpStatus := 0
	status := statushistory.StatusUp

	var respTime int

	client := &http.Client{Timeout: time.Duration(s.Timeout) * time.Second}

	req, err := http.NewRequestWithContext(ctx, s.Method, s.URL, nil)
	if err != nil {
		log.Printf("%s: request creation error: %v", s.Name, err)
	} else {
		resp, err := client.Do(req)
		if err != nil {
			log.Printf("%s: request error: %v", s.Name, err)
		} else {
			defer resp.Body.Close()

			respTime = int(time.Since(start).Milliseconds())

			httpStatus = resp.StatusCode
			if resp.StatusCode == s.ExpectedStatus {
				status = statushistory.StatusUp
			} else {
				status = statushistory.StatusDown
			}
		}
	}

	history := &statushistory.ServiceStatusHistory{
		ID:           uuid.New(),
		ServiceID:    s.ID,
		Status:       status,
		ResponseTime: respTime,
		HTTPStatus:   httpStatus,
		CheckedAt:    time.Now(),
	}
	if err := c.HistoryRepo.Create(ctx, history); err != nil {
		log.Printf("%s: failed to save history: %v", s.Name, err)
	}

	if status != statushistory.StatusUp && c.Notifier != nil {
		c.Notifier.Notify(s.Name, string(status))
	}

	log.Printf("[%s] status: %s, http: %d, responseTime: %dms", s.Name, status, httpStatus, respTime)
}
