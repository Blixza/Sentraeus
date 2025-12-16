package httptransport

import (
	"crypto/rsa"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/middleware"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/model"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/repository"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/service"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httperror"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httputil"
	"gitlab.crja72.ru/11-go/sentraeus/shared/logger"
	"gitlab.crja72.ru/11-go/sentraeus/shared/response"
	"gitlab.crja72.ru/11-go/sentraeus/shared/validate"
	"go.uber.org/zap"
)

// ProjectService represents the HTTP transport layer for the project service.
type ProjectService struct {
	projectService service.ProjectService
	validator      *validate.Validator
	jwtPublicKey   *rsa.PublicKey
}

// NewProjectService creates a new ProjectService.
func NewProjectService(projectService service.ProjectService, jwtPublicKey *rsa.PublicKey) *ProjectService {
	validator := validate.New()

	return &ProjectService{projectService: projectService, validator: validator, jwtPublicKey: jwtPublicKey}
}

// RegisterRoutes registers the routes for the project service.
func (p *ProjectService) RegisterRoutes(router *http.ServeMux) {
	jwtMiddleware := middleware.JWTAuth(p.jwtPublicKey)

	router.HandleFunc("POST /project/", httperror.HandleError(
		jwtMiddleware(p.Create),
	))
	router.HandleFunc("DELETE /project/{id}", httperror.HandleError(
		jwtMiddleware(p.Delete),
	))
	router.HandleFunc("GET /project/", httperror.HandleError(
		jwtMiddleware(p.GetProjects),
	))
	router.HandleFunc("GET /project/{id}", httperror.HandleError(
		jwtMiddleware(p.GetServicesInProject),
	))
}

// CreateProjectRequest represents the request body for creating a project.
type CreateProjectRequest struct {
	Name string `json:"name" validate:"required"`
}

// Create handles project creation requests.
func (p *ProjectService) Create(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	userID := middleware.GetUserID(r)
	log := logger.FromCtx(ctx)

	var data CreateProjectRequest

	err := httputil.ReadJSON(r, &data)
	if err != nil {
		log.Error("failed to read json", zap.Error(err))

		return httperror.ErrBadRequest
	}

	err = p.validator.V.Struct(data)
	if err != nil {
		log.Error("failed to validate", zap.Error(err))

		return httperror.NewValidationError(p.validator, func() validator.ValidationErrors {
			var target validator.ValidationErrors

			_ = errors.As(err, &target)

			return target
		}())
	}

	err = p.projectService.Create(ctx, userID,
		//nolint:exhaustruct
		model.Project{
			Name: data.Name,
		},
	)
	if err != nil {
		log.Error("failed to create project", zap.Error(err))

		return httperror.ErrInternal
	}

	err = httputil.WriteJSON(w, response.Ok("Ok", nil))
	if err != nil {
		log.Error("failed to write json", zap.Error(err))

		return httperror.ErrInternal
	}

	return nil
}

// GetProjects handles project retrieval requests.
func (p *ProjectService) GetProjects(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	userID := middleware.GetUserID(r)
	log := logger.FromCtx(ctx)

	projects, err := p.projectService.FindAllByUserID(ctx, userID)
	if err != nil {
		log.Error("failed to get projects", zap.Error(err))

		return httperror.ErrInternal
	}

	err = httputil.WriteJSON(w, response.Ok("Ok", projects))
	if err != nil {
		log.Error("failed to write json", zap.Error(err))

		return httperror.ErrInternal
	}

	return nil
}

// Delete handles project deletion requests.
func (p *ProjectService) Delete(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	userID := middleware.GetUserID(r)
	log := logger.FromCtx(ctx)

	projectID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		log.Error("failed to parse project id", zap.Error(err))

		return httperror.ErrBadRequest
	}

	err = p.projectService.Delete(ctx, userID, projectID)
	if err != nil {
		log.Error("failed to delete project", zap.Error(err))

		if errors.Is(err, repository.ErrProjectNotFound) {
			return httperror.ErrNotFound
		}

		if errors.Is(err, service.ErrOnlyOwnerCanDeleteProject) {
			return httperror.ErrForbidden
		}

		return httperror.ErrInternal
	}

	err = httputil.WriteJSON(w, response.Ok("Ok", nil))
	if err != nil {
		log.Error("failed to write json", zap.Error(err))

		return httperror.ErrInternal
	}

	return nil
}

// GetServicesInProject handles project service retrieval requests.
func (p *ProjectService) GetServicesInProject(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	userID := middleware.GetUserID(r)
	log := logger.FromCtx(ctx)

	projectID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		log.Error("failed to parse project id", zap.Error(err))

		return httperror.ErrBadRequest
	}

	services, err := p.projectService.GetServicesInProject(ctx, projectID, userID)
	if err != nil {
		log.Error("failed to get services in project", zap.Error(err))

		return httperror.ErrInternal
	}

	err = httputil.WriteJSON(w, response.Ok("Ok", services))
	if err != nil {
		log.Error("failed to write json", zap.Error(err))

		return httperror.ErrInternal
	}

	return nil
}
