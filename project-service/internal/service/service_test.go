package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/model"
	mockrepo "gitlab.crja72.ru/11-go/sentraeus/project-service/internal/repository/mocks"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/service"
	"gitlab.crja72.ru/11-go/sentraeus/shared/grpcclient"
	"go.uber.org/mock/gomock"
)

type MockMonitoringGRPC struct {
}

func (*MockMonitoringGRPC) ListServicesInProject(_ context.Context, _ uuid.UUID) ([]grpcclient.Service, error) {
	return []grpcclient.Service{
		{
			ID:             "5f0704db-988c-404b-9b36-7eceea2e8145",
			Name:           "Service 1",
			URL:            "https://example.com",
			Method:         "GET",
			ExpectedStatus: 200,
			Interval:       1000,
			RetryCount:     10,
			Timeout:        100,
			Active:         true,
		},
	}, nil
}

func TestCreateService(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mockrepo.NewMockProjectRepository(ctrl)

	projectService := service.NewProjectServicePostgres(
		repo,
		&MockMonitoringGRPC{},
	)

	repo.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(nil)

	err := projectService.Create(context.Background(), uuid.New(),
		//nolint:exhaustruct
		model.Project{
			Name: "Project 1",
		})
	require.NoError(t, err)
}

var errtest = errors.New("test error")

func TestCreateServiceError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mockrepo.NewMockProjectRepository(ctrl)

	projectService := service.NewProjectServicePostgres(
		repo,
		&MockMonitoringGRPC{},
	)

	repo.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(errtest)

	err := projectService.Create(context.Background(), uuid.New(),
		//nolint:exhaustruct
		model.Project{
			Name: "Project 1",
		})
	require.Error(t, err)
}

func TestDeleteService(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mockrepo.NewMockProjectRepository(ctrl)

	projectService := service.NewProjectServicePostgres(
		repo,
		&MockMonitoringGRPC{},
	)

	repo.EXPECT().Delete(gomock.Any(), gomock.Any()).Times(1).Return(nil)
	repo.EXPECT().GetMember(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(
		//nolint:exhaustruct
		model.Member{
			Role: "owner",
		}, nil)

	err := projectService.Delete(context.Background(), uuid.New(), uuid.New())
	require.NoError(t, err)
}

func TestDeleteMemberDelete(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mockrepo.NewMockProjectRepository(ctrl)

	projectService := service.NewProjectServicePostgres(
		repo,
		&MockMonitoringGRPC{},
	)

	repo.EXPECT().Delete(gomock.Any(), gomock.Any()).Times(0).Return(nil)
	repo.EXPECT().GetMember(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(
		//nolint:exhaustruct
		model.Member{
			Role: "member",
		}, nil)

	err := projectService.Delete(context.Background(), uuid.New(), uuid.New())
	require.Error(t, err)
}

func TestDeleteServiceError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mockrepo.NewMockProjectRepository(ctrl)

	projectService := service.NewProjectServicePostgres(
		repo,
		&MockMonitoringGRPC{},
	)

	repo.EXPECT().Delete(gomock.Any(), gomock.Any()).Times(1).Return(errtest)
	repo.EXPECT().GetMember(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(
		//nolint:exhaustruct
		model.Member{
			Role: "owner",
		}, nil)

	err := projectService.Delete(context.Background(), uuid.New(), uuid.New())
	require.Error(t, err)
}

func TestDeleteMemberError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mockrepo.NewMockProjectRepository(ctrl)

	projectService := service.NewProjectServicePostgres(
		repo,
		&MockMonitoringGRPC{},
	)

	repo.EXPECT().Delete(gomock.Any(), gomock.Any()).Times(0).Return(nil)
	repo.EXPECT().GetMember(
		gomock.Any(),
		gomock.Any(),
		gomock.Any(),
	).Times(1).Return(
		//nolint:exhaustruct
		model.Member{},
		errtest,
	)

	err := projectService.Delete(context.Background(), uuid.New(), uuid.New())
	require.Error(t, err)
}

func TestAllByUserID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mockrepo.NewMockProjectRepository(ctrl)

	projectService := service.NewProjectServicePostgres(
		repo,
		&MockMonitoringGRPC{},
	)

	repo.EXPECT().FindAllByUserID(gomock.Any(), gomock.Any()).Times(1).Return([]model.Project{}, nil)

	_, err := projectService.FindAllByUserID(context.Background(), uuid.New())
	require.NoError(t, err)
}

func TestAllByUserIDError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mockrepo.NewMockProjectRepository(ctrl)

	projectService := service.NewProjectServicePostgres(
		repo,
		&MockMonitoringGRPC{},
	)

	repo.EXPECT().FindAllByUserID(gomock.Any(), gomock.Any()).Times(1).Return(nil, errtest)

	_, err := projectService.FindAllByUserID(context.Background(), uuid.New())
	require.Error(t, err)
}

func TestFindByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mockrepo.NewMockProjectRepository(ctrl)

	projectService := service.NewProjectServicePostgres(
		repo,
		&MockMonitoringGRPC{},
	)

	repo.EXPECT().FindByID(
		gomock.Any(),
		gomock.Any(),
	).Times(1).Return(
		//nolint:exhaustruct
		model.Project{},
		nil,
	)

	_, err := projectService.FindByID(context.Background(), uuid.New())
	require.NoError(t, err)
}

func TestFindByIDError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mockrepo.NewMockProjectRepository(ctrl)

	projectService := service.NewProjectServicePostgres(
		repo,
		&MockMonitoringGRPC{},
	)

	repo.EXPECT().FindByID(
		gomock.Any(),
		gomock.Any(),
	).Times(1).Return(
		//nolint:exhaustruct
		model.Project{},
		errtest,
	)

	_, err := projectService.FindByID(context.Background(), uuid.New())
	require.Error(t, err)
}

func TestAddMember(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mockrepo.NewMockProjectRepository(ctrl)

	projectService := service.NewProjectServicePostgres(
		repo,
		&MockMonitoringGRPC{},
	)

	repo.EXPECT().AddMember(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(nil)

	err := projectService.AddMember(
		context.Background(),
		uuid.New(),
		//nolint:exhaustruct
		model.Member{},
	)
	require.NoError(t, err)
}

func TestAddMemberError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mockrepo.NewMockProjectRepository(ctrl)

	projectService := service.NewProjectServicePostgres(
		repo,
		&MockMonitoringGRPC{},
	)

	repo.EXPECT().AddMember(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(errtest)

	err := projectService.AddMember(
		context.Background(),
		uuid.New(),
		//nolint:exhaustruct
		model.Member{},
	)
	require.Error(t, err)
}

func TestRemoveMember(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mockrepo.NewMockProjectRepository(ctrl)

	projectService := service.NewProjectServicePostgres(
		repo,
		&MockMonitoringGRPC{},
	)

	repo.EXPECT().RemoveMember(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(nil)

	err := projectService.RemoveMember(context.Background(), uuid.New(), uuid.New())
	require.NoError(t, err)
}

func TestRemoveMemberError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mockrepo.NewMockProjectRepository(ctrl)

	projectService := service.NewProjectServicePostgres(
		repo,
		&MockMonitoringGRPC{},
	)

	repo.EXPECT().RemoveMember(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(errtest)

	err := projectService.RemoveMember(context.Background(), uuid.New(), uuid.New())
	require.Error(t, err)
}

func TestGetServicesInProject(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mockrepo.NewMockProjectRepository(ctrl)

	projectService := service.NewProjectServicePostgres(
		repo,
		&MockMonitoringGRPC{},
	)

	repo.EXPECT().GetMember(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(
		//nolint:exhaustruct
		model.Member{
			Role: "owner",
		}, nil)

	services, err := projectService.GetServicesInProject(context.Background(), uuid.New(), uuid.New())
	require.NotEmpty(t, services)
	require.NoError(t, err)
}
