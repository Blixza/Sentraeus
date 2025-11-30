package usecase

import (
	"fmt"
	"log"
	"monitoring_service/internal/domain/service"
	statushistory "monitoring_service/internal/domain/status_history"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type ServiceChecker struct {
	ServiceRepo service.ServiceRepository
	HistoryRepo statushistory.ServiceStatusHistoryRepository
	Notifier Notifier
}

type Notifier interface {
	Notify(serviceName string, status statushistory.Status, msg string) error
}

func (sc *ServiceChecker) CheckAll() {
	services, err := sc.ServiceRepo.ListActive()
	if err != nil {
		log.Println("failed to list active services: ", err)
		return
	}

	for _, s := range services {
		go sc.checkService(s)
	}
}

func (sc *ServiceChecker) checkService(s *service.Service) {
	var lastStatus statushistory.Status
	var respTime int

	for i := 0; i <= s.RetryCount; i++ {
		start := time.Now()
		req, _ := http.NewRequest(s.Method, s.Url, nil)
		client := &http.Client{Timeout: time.Duration(s.Timeout) * time.Second}
		resp, err := client.Do(req)
		duration := time.Since(start)
		respTime = int(duration.Milliseconds())

		if err != nil {
			lastStatus = statushistory.StatusTimeout
		} else {
			if resp.StatusCode == s.ExpectedStatus {
				lastStatus = statushistory.StatusUp
				resp.Body.Close()
				break
			} else {
				lastStatus = statushistory.StatusDown
			}
			resp.Body.Close()
		}

		time.Sleep(500 * time.Millisecond)
	}

	history := &statushistory.ServiceStatusHistory{
		ID: uuid.New(),
		ServiceId: s.ID,
		Status: lastStatus,
		ResponseTime: respTime,
		HTTPStatus: s.ExpectedStatus,
		CheckedAt: time.Now(),
	}

	sc.HistoryRepo.Create(history)

	if lastStatus != statushistory.StatusUp {
		sc.Notifier.Notify(s.Name, lastStatus, fmt.Sprintf("service %s is %s", s.Name, lastStatus))
	}
}