package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"tg-bot-monitor/internal/domain"
	"tg-bot-monitor/internal/logger"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (r *PostgresRepository) SaveService(ctx context.Context, service *domain.Service) error {
	// log := logger.LoggerFromContext(ctx)

	return nil
}

func (r *PostgresRepository) GetUserServices(ctx context.Context, chatID int64) ([]*domain.Service, error) {
	// log := logger.LoggerFromContext(ctx)

	// Заглушка
	return []*domain.Service{
		{
			ID:        uuid.New(),
			ChatID:    chatID,
			URL:       "https://api.example.com/service1",
			CreatedAt: time.Now().Add(-2 * time.Hour),
		},
		{
			ID:        uuid.New(),
			ChatID:    chatID,
			URL:       "https://monitoring.test.com/api",
			CreatedAt: time.Now().Add(-1 * time.Hour),
		},
	}, nil
}

func (r *PostgresRepository) GetAllServices(ctx context.Context, urlProjects, urlServices, token string) ([]*domain.Service, error) {
	log := logger.LoggerFromContext(ctx)
	log.Info("Getting all services from projects")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	projects, err := r.getProjects(ctx, client, urlProjects, token)
	if err != nil {
		return nil, fmt.Errorf("failed to get projects: %w", err)
	}

	allServices := make([]*domain.Service, 0)

	for _, project := range projects {
		services, err := r.getServicesForProject(ctx, client, urlServices, token, project.ID)
		if err != nil {

			continue
		}

		allServices = append(allServices, services...)
	}

	return allServices, nil
}

func (r *PostgresRepository) getProjects(ctx context.Context, client *http.Client, url, token string) ([]domain.Project, error) {
	log := logger.LoggerFromContext(ctx)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var projects []domain.Project
	if err := json.Unmarshal(body, &projects); err != nil {
		log.Error("Failed to parse services JSON",
			zap.String("response_body", string(body)),
			zap.Error(err))
		return nil, fmt.Errorf("failed to parse projects JSON: %w", err)
	}

	return projects, nil
}

func (r *PostgresRepository) getServicesForProject(ctx context.Context, client *http.Client, baseURL, token string, projectID uuid.UUID) ([]*domain.Service, error) {
	log := logger.LoggerFromContext(ctx)

	url := fmt.Sprintf("%s/project_id=%d", baseURL, projectID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for project %d: %w", projectID, err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request for project %d: %w", projectID, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return []*domain.Service{}, nil
		}

		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d for project %d: %s", resp.StatusCode, projectID, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body for project %d: %w", projectID, err)
	}

	var apiServices []struct {
		ID        int       `json:"id"`
		ProjectID int       `json:"project_id"`
		Name      string    `json:"name"`
		URL       string    `json:"url"`
		ChatID    int64     `json:"chat_id"`
		CreatedAt time.Time `json:"created_at"`
	}

	if err := json.Unmarshal(body, &apiServices); err != nil {
		log.Error("Failed to parse services JSON",
			zap.String("project_id", projectID.String()),
			zap.String("response_body", string(body)),
			zap.Error(err))
		return nil, fmt.Errorf("failed to parse services JSON for project %d: %w", projectID, err)
	}

	services := make([]*domain.Service, 0, len(apiServices))
	for _, apiService := range apiServices {
		service := &domain.Service{
			ID:        uuid.New(),
			Name:      apiService.Name,
			URL:       apiService.URL,
			ChatID:    apiService.ChatID,
			CreatedAt: apiService.CreatedAt,
		}
		services = append(services, service)
	}

	return services, nil
}
