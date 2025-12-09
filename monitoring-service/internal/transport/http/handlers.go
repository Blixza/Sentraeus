package server

import (
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"monitoring_service/internal/db/postgres"
	"monitoring_service/internal/domain/service"
	"monitoring_service/internal/logger"
	"monitoring_service/internal/middleware"
	servicechecker "monitoring_service/internal/service_checker"

	"gitlab.crja72.ru/11-go/sentraeus/shared/httperror"
	"gitlab.crja72.ru/11-go/sentraeus/shared/response"
	"gitlab.crja72.ru/11-go/sentraeus/shared/validate"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type MonitoringService struct {
	monitoringService servicechecker.ServiceChecker
	repo              *postgres.ServiceRepo
	validator         *validate.Validator
	jwtPublicKey      *rsa.PublicKey
}

func NewMonitoringService(monitoringService servicechecker.ServiceChecker, jwtPublicKey *rsa.PublicKey) *MonitoringService {
	validator := validate.New()

	return &MonitoringService{
		validator:         validator,
		monitoringService: monitoringService,
		repo:              monitoringService.ServiceRepo,
		jwtPublicKey:      jwtPublicKey,
	}
}

func (s *MonitoringService) RegisterRoutes(router *http.ServeMux) {
	authMiddleware := middleware.JWTAuth(s.jwtPublicKey)

	router.HandleFunc("POST /create",
		httperror.HandleError(
			authMiddleware(s.Create),
		),
	)
	router.HandleFunc("PUT /update",
		httperror.HandleError(
			authMiddleware(s.Update),
		),
	)
	router.HandleFunc("POST /delete",
		httperror.HandleError(
			authMiddleware(s.Delete),
		),
	)
	router.HandleFunc("POST /check-all",
		httperror.HandleError(
			authMiddleware(s.CheckAll),
		),
	)
}

type CreateRequest struct {
	ProjectID      uuid.UUID `json:"project-id" validate:"required,uuid4"`
	Name           string    `json:"name" validate:"required,min=1,max=100"`
	URL            string    `json:"url" validate:"required,url"`
	Method         string    `json:"method" validate:"required,oneof=GET POST"`
	ExpectedStatus int       `json:"expected-status" validate:"required,min=100,max=599"`
	Interval       int       `json:"interval" validate:"required,min=30,max=86400"`
	RetryCount     int       `json:"retry-count" validate:"required,min=0,max=10"`
	Timeout        int       `json:"timeout" validate:"required,min=1,max=300"`
}

func (s *MonitoringService) Create(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	var req CreateRequest
	if err := decodeJSON(r, &req); err != nil {
		log.Error("failed to decode request", zap.Error(err))
		return fmt.Errorf("invalid request body: %w", err)
	}

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		log.Warn("validation failed",
			zap.String("error", err.Error()),
			zap.Any("request", req))
		return fmt.Errorf("validation failed: %w", err)
	}

	// TODO: Проверка существования сервиса
	exists := false
	if exists {
		log.Info("service with this name already exists",
			zap.String("project_id", req.ProjectID.String()),
			zap.String("name", req.Name))
		return fmt.Errorf("service with this name already exists in the project")
	}

	service := &service.Service{
		ID:             uuid.New(),
		ProjectID:      req.ProjectID,
		Name:           req.Name,
		URL:            req.URL,
		Method:         req.Method,
		ExpectedStatus: req.ExpectedStatus,
		Interval:       req.Interval,
		RetryCount:     req.RetryCount,
		Timeout:        req.Timeout,
		Active:         true,
	}

	if err := s.repo.Create(ctx, service); err != nil {
		log.Error("failed to create service in repository",
			zap.Error(err),
			zap.String("service_id", service.ID.String()))
		return fmt.Errorf("failed to create service: %w", err)
	}

	// Регистрация сервиса в checker'е для мониторинга
	// if err := s.monitoringService.AddService(service); err != nil {
	// 	log.Warn("failed to register service in checker",
	// 		zap.Error(err),
	// 		zap.String("service_id", service.ID.String()))
	// }

	log.Info("service created successfully",
		zap.String("service_id", service.ID.String()),
		zap.String("project_id", service.ProjectID.String()),
		zap.String("name", service.Name),
		zap.String("url", service.URL),
		zap.String("method", service.Method))

	return writeJSON(w, response.Ok("Ok", map[string]any{
		"id":      service.ID.String(),
		"message": "service created successfully",
		"service": map[string]any{
			"id":              service.ID.String(),
			"project_id":      service.ProjectID.String(),
			"name":            service.Name,
			"url":             service.URL,
			"method":          service.Method,
			"expected_status": service.ExpectedStatus,
			"interval":        service.Interval,
			"retry_count":     service.RetryCount,
			"timeout":         service.Timeout,
			"active":          service.Active,
			"created_at":      time.Now().Format(time.RFC3339),
		},
	}))
}

type UpdateRequest struct {
	ID         uuid.UUID `json:"id" validate:"required,uuid4"`
	Name       string    `json:"name" validate:"required,min=1,max=100"`
	URL        string    `json:"url" validate:"required,url"`
	Interval   int       `json:"interval" validate:"required,min=30,max=86400"`
	RetryCount int       `json:"retry-count" validate:"required,min=0,max=10"`
	Timeout    int       `json:"timeout" validate:"required,min=1,max=300"`
}

func (s *MonitoringService) Update(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	var req UpdateRequest
	if err := decodeJSON(r, &req); err != nil {
		log.Error("failed to decode request", zap.Error(err))
		return fmt.Errorf("invalid request body: %w", err)
	}

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		log.Warn("validation failed",
			zap.String("error", err.Error()),
			zap.Any("request", req))
		return fmt.Errorf("validation failed: %w", err)
	}

	service := &service.Service{
		ID:         req.ID,
		Name:       req.Name,
		URL:        req.URL,
		Interval:   req.Interval,
		RetryCount: req.RetryCount,
		Timeout:    req.Timeout,
	}

	if err := s.repo.Update(ctx, service); err != nil {
		log.Error("failed to update service in repository",
			zap.Error(err),
			zap.String("service_id", service.ID.String()))
		return fmt.Errorf("failed to update service: %w", err)
	}

	log.Info("service updated successfully",
		zap.String("service_id", service.ID.String()),
		zap.String("name", service.Name),
		zap.String("url", service.URL),
		zap.String("method", service.Method))

	return writeJSON(w, response.Ok("Ok", map[string]any{
		"id":      service.ID.String(),
		"message": "service updated successfully",
	}))
}

type DeleteRequest struct {
	ID uuid.UUID `json:"id" validate:"required,uuid4"`
}

func (s *MonitoringService) Delete(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	var req DeleteRequest
	if err := decodeJSON(r, &req); err != nil {
		log.Error("failed to decode request", zap.Error(err))
		return fmt.Errorf("invalid request body: %w", err)
	}

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		log.Warn("validation failed",
			zap.String("error", err.Error()),
			zap.Any("request", req))
		return fmt.Errorf("validation failed: %w", err)
	}

	service := &service.Service{
		ID: req.ID,
	}

	if err := s.repo.Delete(ctx, service); err != nil {
		log.Error("failed to delete service in repository",
			zap.Error(err),
			zap.String("service_id", service.ID.String()))
		return fmt.Errorf("failed to delete service: %w", err)
	}

	log.Info("service deleted successfully",
		zap.String("service_id", service.ID.String()))

	return writeJSON(w, response.Ok("Ok", map[string]any{
		"id":      service.ID.String(),
		"message": "service deleted successfully",
	}))
}

func (s *MonitoringService) CheckAll(w http.ResponseWriter, r *http.Request) error {
	s.monitoringService.CheckAll(r.Context())

	return nil
}

func (s *MonitoringService) handleError(f func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := f(w, r); err != nil {
			s.writeError(w, err)
		}
	}
}

func (s *MonitoringService) writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := err.Error()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(map[string]any{
		"success": false,
		"message": message,
		"status":  status,
	})
}

func decodeJSON(r *http.Request, v any) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	defer r.Body.Close()

	return json.Unmarshal(body, v)
}

func writeJSON(w http.ResponseWriter, data any) error {
	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(data)
}
