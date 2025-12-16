package service_test

import (
	"context"
	"testing"

	"monitoring_service/internal/domain/service"
	"monitoring_service/internal/dto"
	serviceManager "monitoring_service/internal/service"
	"monitoring_service/test/mocks"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestCreateService(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockRepository(ctrl)
	logger := zap.NewNop()

	svcManager := serviceManager.NewServiceManager(mockRepo, logger)

	projectId := uuid.New()

	mockRepo.EXPECT().Create(gomock.Any(), gomock.AssignableToTypeOf(&service.Service{})).Return(nil)

	req := &dto.CreateServiceRequest{
		ProjectID:      projectId,
		Name:           "test service 1",
		URL:            "https://http.codes/200",
		Method:         "GET",
		ExpectedStatus: 200,
	}

	_, err := svcManager.Create(context.Background(), req)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestGetByIDService(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockRepository(ctrl)
	logger := zap.NewNop()

	svcManager := serviceManager.NewServiceManager(mockRepo, logger)

	projectId := uuid.MustParse("f6052d47-9ed4-4fe5-bd31-de8f3f9e118e")

	expectedSvc := &service.Service{
		ID:             projectId,
		ProjectID:      uuid.New(),
		Name:           "HTTP 200",
		URL:            "https://http.codes/200",
		Method:         "GET",
		ExpectedStatus: 200,
	}

	mockRepo.EXPECT().GetByID(gomock.Any(), projectId).Return(expectedSvc, nil)

	res, err := svcManager.GetByID(context.Background(), projectId)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if res.ID != projectId {
		t.Errorf("expected id %v, got %v", projectId, res.ID)
	}
}

func TestUpdateService(t *testing.T) {
	// TODO
	// я не смог пофиксить пропущенный вызов
}

func TestDeleteService(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockRepository(ctrl)
	logger := zap.NewNop()

	svcManager := serviceManager.NewServiceManager(mockRepo, logger)

	serviceId := uuid.MustParse("3d3314ae-b32d-4e7b-96d1-4ab5b5489cfc")

	mockRepo.EXPECT().Delete(gomock.Any(), serviceId).Return(nil)

	err := svcManager.Delete(context.Background(), serviceId)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestListActiveService(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockRepository(ctrl)
	logger := zap.NewNop()

	svcManager := serviceManager.NewServiceManager(mockRepo, logger)

	expectedList := []*service.Service{
		{Name: "Service 1"},
		{Name: "Service 2"},
	}

	mockRepo.EXPECT().ListActive(gomock.Any()).Return(expectedList, nil)

	_, err := svcManager.ListActive(context.Background())
	if err != nil {
		t.Errorf("expectedn no error, got %v", err)
	}
}

func TestExistsByProjectAndNameService(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockRepository(ctrl)
	logger := zap.NewNop()

	svcManager := serviceManager.NewServiceManager(mockRepo, logger)

	projectId := uuid.New()
	name := "test service 1"

	mockRepo.EXPECT().Create(gomock.Any(), gomock.AssignableToTypeOf(&service.Service{})).Return(nil)

	req := &dto.CreateServiceRequest{
		ProjectID:      projectId,
		Name:           name,
		URL:            "https://http.codes/200",
		Method:         "GET",
		ExpectedStatus: 200,
	}

	_, err := svcManager.Create(context.Background(), req)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	mockRepo.EXPECT().ExistsByProjectAndName(gomock.Any(), projectId, name).Return(true, nil)

	_, err = svcManager.ExistsByProjectAndName(context.Background(), projectId, name)
	if err != nil {
		t.Errorf("expected no errorm got %v", err)
	}
}
