package server

import (
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"monitoring_service/internal/dto"
	"monitoring_service/internal/logger"
	servicemanager "monitoring_service/internal/service"
	servicechecker "monitoring_service/internal/middleware"
	servicechecker "monitoring_service/internal/service_checker"

	"gitlab.crja72.ru/11-go/sentraeus/shared/httperror"
	"gitlab.crja72.ru/11-go/sentraeus/shared/response"
	"gitlab.crja72.ru/11-go/sentraeus/shared/validate"

	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

type MonitoringService struct {
	monitoringService servicechecker.ServiceChecker
	serviceManager    servicemanager.ServiceManager
	validator         *validate.Validator
	jwtPublicKey      *rsa.PublicKey
}

func NewMonitoringService(monitoringService servicechecker.ServiceChecker, jwtPublicKey *rsa.PublicKey, serviceManager servicemanager.ServiceManager) *MonitoringService {
	validator := validate.New()

	return &MonitoringService{
		validator:         validator,
		monitoringService: monitoringService,
		serviceManager:    serviceManager,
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

func (s *MonitoringService) Create(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	var req dto.CreateServiceRequest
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

	exists := false
	exists, err := s.serviceManager.ExistsByProjectAndName(ctx, req.ProjectID, req.Name)
	if err != nil {
		log.Error("failed to check if service exists",
			zap.Error(err),
			zap.String("service_id", req.ID.String()))
		return fmt.Errorf("failed to delete service: %w", err)
	}

	if exists {
		log.Info("service with this name already exists",
			zap.String("project_id", req.ProjectID.String()),
			zap.String("name", req.Name))
		return fmt.Errorf("service with this name already exists in the project")
	}

	createReq := &dto.CreateServiceRequest{
		ProjectID:      req.ProjectID,
		Name:           req.Name,
		URL:            req.URL,
		Method:         req.Method,
		ExpectedStatus: req.ExpectedStatus,
		Interval:       req.Interval,
		RetryCount:     req.RetryCount,
		Timeout:        req.Timeout,
	}

	createdService, err := s.serviceManager.Create(ctx, createReq)
	if err != nil {
		log.Error("failed to create service",
			zap.Error(err),
			zap.String("project_id", req.ProjectID.String()),
			zap.String("name", req.Name))
		return fmt.Errorf("failed to create service: %w", err)
	}

	// Регистрация сервиса в checker'е для мониторинга
	// if err := s.monitoringService.AddService(service); err != nil {
	// 	log.Warn("failed to register service in checker",
	// 		zap.Error(err),
	// 		zap.String("service_id", service.ID.String()))
	// }

	log.Info("service created successfully",
		zap.String("service_id", createdService.ID.String()),
		zap.String("project_id", createdService.ProjectID.String()),
		zap.String("name", createdService.Name),
		zap.String("url", createdService.URL),
		zap.String("method", createdService.Method))

	return writeJSON(w, response.Ok("Ok", map[string]any{
		"id":      createdService.ID.String(),
		"message": "service created successfully",
		"service": map[string]any{
			"id":              createdService.ID.String(),
			"project_id":      createdService.ProjectID.String(),
			"name":            createdService.Name,
			"url":             createdService.URL,
			"method":          createdService.Method,
			"expected_status": createdService.ExpectedStatus,
			"interval":        createdService.Interval,
			"retry_count":     createdService.RetryCount,
			"timeout":         createdService.Timeout,
			"active":          createdService.Active,
			"created_at":      time.Now().Format(time.RFC3339),
		},
	}))
}

func (s *MonitoringService) Update(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	var req dto.UpdateServiceRequest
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

	updateReq := &dto.UpdateServiceRequest{
		ID:         req.ID,
		Name:       req.Name,
		URL:        req.URL,
		Interval:   req.Interval,
		RetryCount: req.RetryCount,
		Timeout:    req.Timeout,
	}

	updatedService, err := s.serviceManager.Update(ctx, updateReq)
	if err != nil {
		log.Error("failed to update service",
			zap.Error(err),
			zap.String("service_id", req.ID.String()))
		return fmt.Errorf("failed to update service: %w", err)
	}

	log.Info("service updated successfully",
		zap.String("service_id", updatedService.ID.String()),
		zap.String("name", updatedService.Name),
		zap.String("url", updatedService.URL))

	return writeJSON(w, response.Ok("Ok", map[string]any{
		"id":      updatedService.ID.String(),
		"message": "service updated successfully",
	}))
}

func (s *MonitoringService) Delete(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	var req dto.DeleteServiceRequest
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

	if err := s.serviceManager.Delete(ctx, &req); err != nil {
		log.Error("failed to delete service",
			zap.Error(err),
			zap.String("service_id", req.ID.String()))
		return fmt.Errorf("failed to delete service: %w", err)
	}

	log.Info("service deleted successfully",
		zap.String("service_id", req.ID.String()))

	return writeJSON(w, response.Ok("Ok", map[string]any{
		"id":      req.ID.String(),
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
