package server

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"net/http"
	"time"

	"monitoring_service/internal/dto"
	"monitoring_service/internal/logger"
	"monitoring_service/internal/middleware"
	servicemanager "monitoring_service/internal/service"
	servicechecker "monitoring_service/internal/service_checker"

	"gitlab.crja72.ru/11-go/sentraeus/shared/grpcclient"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httperror"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httputil"
	"gitlab.crja72.ru/11-go/sentraeus/shared/response"
	"gitlab.crja72.ru/11-go/sentraeus/shared/validate"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type MonitoringService struct {
	monitoringService servicechecker.IServiceChecker
	serviceManager    servicemanager.ServiceManager
	validator         *validate.Validator
	jwtPublicKey      *rsa.PublicKey

	projectService grpcclient.ProjectMonitoringGRPC
}

func NewMonitoringService(monitoringService servicechecker.IServiceChecker, jwtPublicKey *rsa.PublicKey, serviceManager servicemanager.ServiceManager, projectService grpcclient.ProjectMonitoringGRPC) *MonitoringService {
	validator := validate.New()

	return &MonitoringService{
		validator:         validator,
		monitoringService: monitoringService,
		serviceManager:    serviceManager,
		jwtPublicKey:      jwtPublicKey,
		projectService:    projectService,
	}
}

func (s *MonitoringService) RegisterRoutes(router *http.ServeMux) {
	authMiddleware := middleware.JWTAuth(s.jwtPublicKey)

	router.HandleFunc("POST /create",
		httperror.HandleError(
			authMiddleware(s.Create),
		),
	)
	router.HandleFunc("PUT /update/{id}",
		httperror.HandleError(
			authMiddleware(s.Update),
		),
	)
	router.HandleFunc("POST /delete/{id}",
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
	userID := middleware.GetUserID(r)
	ctx := r.Context()
	log := logger.FromContext(ctx)

	var req dto.CreateServiceRequest
	if err := httputil.ReadJSON(r, &req); err != nil {
		log.Error("failed to decode request", zap.Error(err))
		return httperror.ErrBadRequest
	}

	if err := s.validator.V.Struct(req); err != nil {
		log.Warn("validation failed",
			zap.String("error", err.Error()),
			zap.Any("request", req))
		return httperror.NewValidationError(s.validator, func() validator.ValidationErrors {
			var target validator.ValidationErrors

			_ = errors.As(err, &target)

			return target
		}())
	}

	existingUser, err := s.projectService.ExistsUserInProject(ctx, grpcclient.ExistsUserInProjectRequest{
		ProjectID: req.ProjectID,
		UserID:    userID,
	})
	if err != nil {
		log.Error("failed to check if user exists in project",
			zap.Error(err),
			zap.String("project_id", req.ProjectID.String()),
			zap.String("user_id", userID.String()))
		return httperror.ErrInternal
	}

	if !existingUser.Exists {
		log.Error("user does not exist in project",
			zap.String("project_id", req.ProjectID.String()),
			zap.String("user_id", userID.String()))
		return httperror.ErrNotFound
	}

	if existingUser.Role != "owner" {
		log.Error("user is not an owner of the project",
			zap.String("project_id", req.ProjectID.String()),
			zap.String("user_id", userID.String()))
		return httperror.ErrForbidden
	}

	exists := false
	exists, err = s.serviceManager.ExistsByProjectAndName(ctx, req.ProjectID, req.Name)
	if err != nil {
		log.Error("failed to check if service exists",
			zap.Error(err),
			zap.String("service", req.Name),
		)
		return httperror.ErrInternal
	}

	if exists {
		log.Info("service with this name already exists",
			zap.String("project_id", req.ProjectID.String()),
			zap.String("name", req.Name))
		return httperror.ErrConflict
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

	return httputil.WriteJSON(w, response.Ok("Ok", map[string]any{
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
	userID := middleware.GetUserID(r)
	ctx := r.Context()
	log := logger.FromContext(ctx)
	serviceIDstring := r.PathValue("id")

	serviceID, err := uuid.Parse(serviceIDstring)
	if err != nil {
		log.Error("failed to parse project id",
			zap.Error(err),
			zap.String("service_id", serviceIDstring))
		return httperror.ErrBadRequest
	}

	var req dto.UpdateServiceRequest
	if err := httputil.ReadJSON(r, &req); err != nil {
		log.Error("failed to decode request", zap.Error(err))
		return httperror.ErrInternal
	}

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		log.Warn("validation failed",
			zap.String("error", err.Error()),
			zap.Any("request", req))
		return httperror.NewValidationError(s.validator, func() validator.ValidationErrors {
			var target validator.ValidationErrors

			_ = errors.As(err, &target)

			return target
		}())
	}

	service, err := s.serviceManager.GetByID(ctx, serviceID)
	if err != nil {
		log.Error("failed to get service",
			zap.Error(err),
			zap.Any("service_id", serviceID))
		return httperror.ErrInternal
	}

	user, err := s.projectService.ExistsUserInProject(ctx, grpcclient.ExistsUserInProjectRequest{
		ProjectID: service.ProjectID,
		UserID:    userID,
	})
	if err != nil {
		log.Error("failed to check if user exists in project",
			zap.Error(err),
			zap.Any("service_id", serviceID),
			zap.String("user_id", userID.String()))
		return httperror.ErrInternal
	}
	if !user.Exists {
		log.Error("user does not exist in project",
			zap.Any("service_id", serviceID),
			zap.String("user_id", userID.String()))
		return httperror.ErrNotFound
	}
	if user.Role != "owner" {
		log.Error("user does not have permission to update service",
			zap.Any("service_id", serviceID),
			zap.String("user_id", userID.String()))
		return httperror.ErrForbidden
	}

	updateReq := &dto.UpdateServiceRequest{
		Name:       req.Name,
		URL:        req.URL,
		Interval:   req.Interval,
		RetryCount: req.RetryCount,
		Timeout:    req.Timeout,
	}

	updatedService, err := s.serviceManager.Update(ctx, service.ProjectID, updateReq)
	if err != nil {
		log.Error("failed to update service",
			zap.Error(err),
			zap.Any("service_id", serviceID))
		return httperror.ErrInternal
	}

	log.Info("service updated successfully",
		zap.Any("service_id", serviceID),
		zap.String("name", updatedService.Name),
		zap.String("url", updatedService.URL))

	return httputil.WriteJSON(w, response.Ok("Ok", map[string]any{
		"id":      updatedService.ID.String(),
		"message": "service updated successfully",
	}))
}

func (s *MonitoringService) Delete(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	userID := middleware.GetUserID(r)
	serviceIDString := r.PathValue("id")

	serviceID, err := uuid.Parse(serviceIDString)
	if err != nil {
		log.Error("failed to parse project id",
			zap.Error(err),
			zap.String("service_id", serviceIDString))
		return httperror.ErrBadRequest
	}

	service, err := s.serviceManager.GetByID(ctx, serviceID)
	if err != nil {
		log.Error("failed to get service",
			zap.Error(err),
			zap.String("service_id", serviceID.String()))
		return httperror.ErrInternal
	}

	user, err := s.projectService.ExistsUserInProject(ctx, grpcclient.ExistsUserInProjectRequest{
		ProjectID: service.ProjectID,
		UserID:    userID,
	})
	if err != nil {
		log.Error("failed to check if user exists in project",
			zap.Error(err),
			zap.Any("project_id", service.ProjectID),
			zap.String("user_id", userID.String()))
		return httperror.ErrInternal
	}
	if !user.Exists {
		log.Error("user does not exist in project",
			zap.Any("project_id", service.ProjectID),
			zap.String("user_id", userID.String()))
		return httperror.ErrNotFound
	}
	if user.Role != "owner" {
		log.Error("user does not have permission to delete service",
			zap.Any("project_id", service.ProjectID),
			zap.String("user_id", userID.String()))
		return httperror.ErrForbidden
	}

	if err := s.serviceManager.Delete(ctx, serviceID); err != nil {
		log.Error("failed to delete service",
			zap.Error(err),
			zap.Any("service_id", serviceID))
		return httperror.ErrInternal
	}

	log.Info("service deleted successfully",
		zap.Any("service_id", serviceID))

	return httputil.WriteJSON(w, response.Ok("Ok", map[string]any{
		"id":      serviceID,
		"message": "service deleted successfully",
	}))
}

func (s *MonitoringService) CheckAll(w http.ResponseWriter, r *http.Request) error {
	s.monitoringService.CheckAll(r.Context())

	return nil
}
