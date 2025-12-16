package httptransport_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/repository"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/service"
	mock_service "gitlab.crja72.ru/11-go/sentraeus/project-service/internal/service/mocks"
	httptransport "gitlab.crja72.ru/11-go/sentraeus/project-service/internal/transport/http"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httperror"
	"go.uber.org/mock/gomock"
)

func TestCreateProject(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	service := mock_service.NewMockProjectService(ctrl)

	srv := httptransport.NewProjectService(service, nil)

	service.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Times(1)

	rr := httptest.NewRecorder()

	body := `{"name": "Project 1"}`

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, "/projects/", strings.NewReader(body))
	err := srv.Create(rr, req)

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rr.Code)
}

func TestCreateProjectBadRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	service := mock_service.NewMockProjectService(ctrl)

	srv := httptransport.NewProjectService(service, nil)

	service.EXPECT().Create(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

	rr := httptest.NewRecorder()

	body := `{}`

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, "/projects/", strings.NewReader(body))
	err := srv.Create(rr, req)

	require.Error(t, err)
}

func TestDeleteProject(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	service := mock_service.NewMockProjectService(ctrl)

	srv := httptransport.NewProjectService(service, nil)

	service.EXPECT().Delete(gomock.Any(), gomock.Any(), gomock.Any()).Times(1)

	rr := httptest.NewRecorder()

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodDelete, "/projects/", nil)
	req.SetPathValue("id", "5f0704db-988c-404b-9b36-7eceea2e8145")
	err := srv.Delete(rr, req)

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rr.Code)
}

func TestDeleteWrongUUID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	service := mock_service.NewMockProjectService(ctrl)

	srv := httptransport.NewProjectService(service, nil)

	service.EXPECT().Delete(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

	rr := httptest.NewRecorder()

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodDelete, "/projects/", nil)
	req.SetPathValue("id", "5f0704db-988c-404b-9b36-7eceea2e814")
	err := srv.Delete(rr, req)

	require.Error(t, err)
}

func TestDeleteProjectNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	service := mock_service.NewMockProjectService(ctrl)

	srv := httptransport.NewProjectService(service, nil)

	service.EXPECT().Delete(gomock.Any(), gomock.Any(), gomock.Any()).Times(1).Return(repository.ErrProjectNotFound)

	rr := httptest.NewRecorder()

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodDelete, "/projects/", nil)
	req.SetPathValue("id", "8ff6176c-d03d-4a26-9bc9-69012323a3ad")
	err := srv.Delete(rr, req)

	require.Error(t, err)

	if !errors.Is(err, httperror.ErrNotFound) {
		require.Fail(t, "error must be not found")
	}
}

func TestOnlyOwnerCanDelete(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockservice := mock_service.NewMockProjectService(ctrl)

	srv := httptransport.NewProjectService(mockservice, nil)

	mockservice.EXPECT().Delete(
		gomock.Any(),
		gomock.Any(),
		gomock.Any(),
	).Times(1).Return(service.ErrOnlyOwnerCanDeleteProject)

	rr := httptest.NewRecorder()

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodDelete, "/projects/", nil)
	req.SetPathValue("id", "8ff6176c-d03d-4a26-9bc9-69012323a3ad")
	err := srv.Delete(rr, req)

	require.Error(t, err)

	if !errors.Is(err, httperror.ErrForbidden) {
		require.Fail(t, "error must be forbidden")
	}
}

func TestGetServicesInProject(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	service := mock_service.NewMockProjectService(ctrl)

	srv := httptransport.NewProjectService(service, nil)

	service.EXPECT().GetServicesInProject(gomock.Any(), gomock.Any(), gomock.Any()).Times(1)

	rr := httptest.NewRecorder()

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "/projects/", nil)
	req.SetPathValue("id", "5f0704db-988c-404b-9b36-7eceea2e8145")
	err := srv.GetServicesInProject(rr, req)

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rr.Code)
}

func TestGetProjects(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	service := mock_service.NewMockProjectService(ctrl)

	srv := httptransport.NewProjectService(service, nil)

	service.EXPECT().FindAllByUserID(gomock.Any(), gomock.Any()).Times(1)

	rr := httptest.NewRecorder()

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "/projects/", nil)
	err := srv.GetProjects(rr, req)

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rr.Code)
}
