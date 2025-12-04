package http

import (
	"net/http"

	"gitlab.crja72.ru/11-go/sentraeus/internal/middleware"
	"gitlab.crja72.ru/11-go/sentraeus/internal/service"
	"gitlab.crja72.ru/11-go/sentraeus/internal/validate"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httperror"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httputil"
	"gitlab.crja72.ru/11-go/sentraeus/shared/logger"
	"gitlab.crja72.ru/11-go/sentraeus/shared/response"
	"go.uber.org/zap"
)

// UserService represents the HTTP transport layer for the user service.
type UserService struct {
	validator      *validate.Validator
	userService    service.UserService
	sessionService service.SessionService

	server *http.Server
	mux    *http.ServeMux
}

// NewUserService creates a new user service.
func NewUserService(userService service.UserService, sessionService service.SessionService) *UserService {
	//nolint:exhaustruct
	return &UserService{
		validator:      validate.New(),
		userService:    userService,
		sessionService: sessionService,
	}
}

// RegisterRoutes registers the routes for the user service.
func (s *UserService) RegisterRoutes(router *http.ServeMux) {
	router.HandleFunc("GET /users/me",
		httperror.HandleError(middleware.AuthCookie(s.sessionService)(
			s.GetCurrentUser,
		)),
	)
}

// GetCurrentUser handles the request to get the current user.
func (s *UserService) GetCurrentUser(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	log := logger.FromCtx(ctx)

	session, ok := middleware.GetSessionFromCtx(ctx)
	if !ok {
		return httperror.ErrUnauthorized
	}

	log.Debug("get current user", zap.Any("user_id", session.UserID))

	user, err := s.userService.FindUserByID(ctx, session.UserID)
	if err != nil {
		log.Error("failed to get current user", zap.Error(err), zap.Any("user_id", session.UserID))

		return httperror.ErrInternal
	}

	err = httputil.WriteJSON(w, response.Ok("Ok", user))
	if err != nil {
		log.Error("failed to write json", zap.Error(err), zap.Any("user_id", session.UserID))

		return httperror.ErrInternal
	}

	return nil
}
