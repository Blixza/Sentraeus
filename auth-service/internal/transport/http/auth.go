// Package http provides the HTTP transport layer for the authentication service.
package http

import (
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"gitlab.crja72.ru/11-go/sentraeus/internal/middleware"
	"gitlab.crja72.ru/11-go/sentraeus/internal/repository"
	"gitlab.crja72.ru/11-go/sentraeus/internal/service"
	"gitlab.crja72.ru/11-go/sentraeus/internal/validate"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httperror"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httputil"
	"gitlab.crja72.ru/11-go/sentraeus/shared/logger"
	"gitlab.crja72.ru/11-go/sentraeus/shared/response"
	"go.uber.org/zap"
)

// AuthService represents the HTTP transport layer for the authentication service.
type AuthService struct {
	validator      *validate.Validator
	authService    service.AuthService
	sessionService service.SessionService

	server *http.Server
	mux    *http.ServeMux
}

// NewAuthService creates a new instance of AuthService.
func NewAuthService(authService service.AuthService, sessionService service.SessionService) *AuthService {
	//nolint:exhaustruct
	return &AuthService{
		validator:      validate.New(),
		authService:    authService,
		sessionService: sessionService,
	}
}

// RegisterRoutes registers the routes for the authentication service.
func (s *AuthService) RegisterRoutes(router *http.ServeMux) {
	router.HandleFunc("POST /auth/signup", httperror.HandleError(s.SignUp))
	router.HandleFunc("POST /auth/login", httperror.HandleError(s.SignIn))
	router.HandleFunc("POST /auth/refresh",
		httperror.HandleError(
			middleware.AuthCookie(s.sessionService)(s.RefreshJWT),
		),
	)
}

// SignUpRequest represents the data required for user sign-up.
type SignUpRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

// SignUp handles user sign-up requests.
func (s *AuthService) SignUp(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	log := logger.FromCtx(ctx)

	var data SignUpRequest

	err := httputil.ReadJSON(r, &data)
	if err != nil {
		log.Error("failed to read json", zap.Error(err))

		return httperror.ErrBadRequest
	}

	err = s.validator.V.Struct(data)
	if err != nil {
		log.Error("failed to validate", zap.Error(err))

		return httperror.NewValidationError(s.validator, func() validator.ValidationErrors {
			var target validator.ValidationErrors

			_ = errors.As(err, &target)

			return target
		}())
	}

	token, err := s.authService.RegisterUser(ctx, service.RegisterUserPayload{
		Email:    data.Email,
		Password: data.Password,
	})
	if err != nil {
		log.Error("failed to register user", zap.Error(err), zap.String("email", data.Email))

		if errors.Is(err, service.ErrWrongPassword) {
			return httperror.ErrUnauthorized
		}

		if errors.Is(err, repository.ErrUserAlreadyExists) {
			return httperror.NewHTTPError(http.StatusConflict, "user with this email already exists", nil)
		}

		return httperror.ErrInternal
	}

	//nolint:exhaustruct
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	err = httputil.WriteJSON(w, response.Created("User registered successfully", nil))
	if err != nil {
		log.Error("failed to write json", zap.Error(err), zap.String("email", data.Email))

		return httperror.ErrInternal
	}

	return nil
}

// SignInRequest represents the data required for user sign-in.
type SignInRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

// SignIn handles user sign-in requests.
func (s *AuthService) SignIn(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	log := logger.FromCtx(ctx)

	var data SignInRequest

	err := httputil.ReadJSON(r, &data)
	if err != nil {
		log.Error("failed to read json", zap.Error(err), zap.String("email", data.Email))

		return httperror.ErrBadRequest
	}

	err = s.validator.V.Struct(data)
	if err != nil {
		log.Error("failed to validate", zap.Error(err))

		return httperror.NewValidationError(s.validator, func() validator.ValidationErrors {
			var target validator.ValidationErrors

			_ = errors.As(err, &target)

			return target
		}())
	}

	token, err := s.authService.LoginUser(ctx, service.LoginUserPayload{
		Email:    data.Email,
		Password: data.Password,
	})
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return httperror.NewHTTPError(http.StatusUnauthorized, "invalid email or password", nil)
		}

		log.Error("failed to login user", zap.Error(err), zap.String("email", data.Email))

		return httperror.ErrInternal
	}

	//nolint:exhaustruct
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	err = httputil.WriteJSON(w, response.Ok("Ok", nil))
	if err != nil {
		log.Error("failed to write json", zap.Error(err), zap.String("email", data.Email))

		return httperror.ErrInternal
	}

	return nil
}

// RefreshJWT handles the JWT token refresh.
func (s *AuthService) RefreshJWT(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	log := logger.FromCtx(ctx)

	session, ok := middleware.GetSessionFromCtx(ctx)
	if !ok {
		return httperror.ErrUnauthorized
	}

	log.Debug("refresh jwt", zap.Any("user_id", session.UserID))

	token, err := s.authService.CreateJWTToken(ctx, session.UserID)
	if err != nil {
		log.Error("failed to refresh jwt", zap.Error(err), zap.Any("user_id", session.UserID))

		return httperror.ErrInternal
	}

	err = httputil.WriteJSON(w, response.Ok("Ok", map[string]string{"token": token}))
	if err != nil {
		log.Error("failed to write json", zap.Error(err), zap.Any("user_id", session.UserID))

		return httperror.ErrInternal
	}

	return nil
}
