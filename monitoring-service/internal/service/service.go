package service

import (
	"context"
	"fmt"
	"monitoring_service/internal/domain/service"
	"monitoring_service/internal/dto"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

//go:generate mockgen -source=service.go -destination=../../test/mocks/service/service_repo.go -package=mock_service
type ServiceManager interface {
	Create(ctx context.Context, req *dto.CreateServiceRequest) (*service.Service, error)
	Update(ctx context.Context, serviceID uuid.UUID, req *dto.UpdateServiceRequest) (*service.Service, error)
	Delete(ctx context.Context, serviceID uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*service.Service, error)
	ListActive(ctx context.Context) ([]*service.Service, error)
	ExistsByProjectAndName(ctx context.Context, id uuid.UUID, name string) (bool, error)
}

type serviceManager struct {
	repo service.Repository
	log  *zap.Logger
}

func NewServiceManager(repo service.Repository, log *zap.Logger) *serviceManager {
	return &serviceManager{
		repo: repo,
		log:  log,
	}
}

func (s *serviceManager) Create(ctx context.Context, req *dto.CreateServiceRequest) (*service.Service, error) {
	svc := &service.Service{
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

	err := s.repo.Create(ctx, svc)
	if err != nil {
		s.log.Error("creating service error", zap.String("service_name", req.Name), zap.Error(err))

		return nil, fmt.Errorf("failed to create service: %w", err)
	}

	return svc, nil
}

func (s *serviceManager) Update(ctx context.Context, serviceID uuid.UUID, req *dto.UpdateServiceRequest) (*service.Service, error) {
	existing, err := s.repo.GetByID(ctx, serviceID)
	if err != nil {
		s.log.Error("service finding error", zap.String("service_name", req.Name), zap.Error(err))

		return nil, fmt.Errorf("service not found: %w", err)
	}

	existing.Name = req.Name
	existing.URL = req.URL
	existing.Interval = req.Interval
	existing.RetryCount = req.RetryCount
	existing.Timeout = req.Timeout

	err = s.repo.Update(ctx, existing)
	if err != nil {
		s.log.Error("service updating error", zap.String("service_name", req.Name), zap.Error(err))

		return nil, fmt.Errorf("failed to update service: %w", err)
	}

	return existing, nil
}

func (s *serviceManager) Delete(ctx context.Context, serviceID uuid.UUID) error {
	err := s.repo.Delete(ctx, serviceID)
	if err != nil {
		s.log.Error("service deleting error", zap.Any("service_id", serviceID), zap.Error(err))
	}

	return nil
}

func (s *serviceManager) GetByID(ctx context.Context, id uuid.UUID) (*service.Service, error) {
	svc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		s.log.Error("service finding error", zap.Any("service_id", id), zap.Error(err))

		return nil, err
	}

	return svc, nil
}

func (s *serviceManager) ListActive(ctx context.Context) ([]*service.Service, error) {
	svcs, err := s.repo.ListActive(ctx)
	if err != nil {
		s.log.Error("listing active services error", zap.Error(err))

		return nil, err
	}

	return svcs, nil
}

func (s *serviceManager) ExistsByProjectAndName(ctx context.Context, id uuid.UUID, name string) (bool, error) {
	exists, err := s.repo.ExistsByProjectAndName(ctx, id, name)
	if err != nil {
		s.log.Error("checking does service exist error", zap.Any("service_id", id), zap.String("service_name", name), zap.Error(err))

		return false, err
	}

	return exists, nil
}
