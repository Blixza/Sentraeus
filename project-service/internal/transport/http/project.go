package httptransport

import (
	"crypto/rsa"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/middleware"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/model"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/service"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httperror"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httputil"
	"gitlab.crja72.ru/11-go/sentraeus/shared/logger"
	"gitlab.crja72.ru/11-go/sentraeus/shared/response"
	"gitlab.crja72.ru/11-go/sentraeus/shared/validate"
	"go.uber.org/zap"
)

type ProjectService struct {
	projectService service.ProjectService
	validator      *validate.Validator
	jwtPublicKey   *rsa.PublicKey
}

func NewProjectService(projectService service.ProjectService, jwtPublicKey *rsa.PublicKey) *ProjectService {
	validator := validate.New()

	return &ProjectService{projectService: projectService, validator: validator, jwtPublicKey: jwtPublicKey}
}

func (p *ProjectService) RegisterRoutes(router *http.ServeMux) {
	jwtMiddleware := middleware.JWTAuth(p.jwtPublicKey)

	router.HandleFunc("POST /projects", httperror.HandleError(
		jwtMiddleware(p.Create),
	))
	router.HandleFunc("DELETE /projects/{id}", httperror.HandleError(
		jwtMiddleware(p.Delete),
	))
	router.HandleFunc("GET /projects", httperror.HandleError(
		jwtMiddleware(p.GetProjects),
	))
}

type CreateProjectRequest struct {
	Name string `json:"name" validate:"required"`
}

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

	err = p.projectService.Create(ctx, userID, model.Project{
		Name: data.Name,
	})

	if err != nil {
		log.Error("failed to create project", zap.Error(err))

		return httperror.ErrInternal
	}

	return httputil.WriteJSON(w, response.Ok("Ok", nil))
}

func (p *ProjectService) GetProjects(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	userID := middleware.GetUserID(r)
	log := logger.FromCtx(ctx)

	projects, err := p.projectService.FindAllByUserID(ctx, userID)
	if err != nil {
		log.Error("failed to get projects", zap.Error(err))

		return httperror.ErrInternal
	}

	return httputil.WriteJSON(w, response.Ok("Ok", projects))
}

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

		if errors.Is(err, service.ErrOnlyOwnerCanDeleteProject) {
			return httperror.ErrForbidden
		}

		return httperror.ErrInternal
	}

	return httputil.WriteJSON(w, response.Ok("Ok", nil))
}
