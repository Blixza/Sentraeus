// Package http provides the HTTP transport layer for the authentication service.
package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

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

const (
	// IdleTimeout defines the maximum amount of time to wait for the next request when keep-alives are enabled.
	IdleTimeout = 120 * time.Second
	// ReadTimeout defines the maximum duration for reading the entire request, including the body.
	ReadTimeout = 10 * time.Second
	// WriteTimeout defines the maximum duration before timing out writes of the response.
	WriteTimeout = 10 * time.Second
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

// RegisterRoutes registers the HTTP routes for the auth service.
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

// Run starts the HTTP server on the specified address.
func (s *AuthService) Run(ctx context.Context, addr string) error {
	log := logger.FromCtx(ctx)

	mux := http.NewServeMux()
	s.RegisterRoutes(mux)
	s.mux = mux

	handler := middleware.Logger(log)(mux)

	//nolint:exhaustruct
	s.server = &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  ReadTimeout,
		WriteTimeout: WriteTimeout,
		IdleTimeout:  IdleTimeout,
	}

	go func() {
		log.Info("server started", zap.String("addr", addr))

		err := s.server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("app crashed", zap.Error(err))
		}

		log.Info("http server stopped ListenAndServe")
	}()

	return nil
}

// Shutdown gracefully shuts down the HTTP server.
func (s *AuthService) Shutdown(ctx context.Context) error {
	log := logger.FromCtx(ctx)
	log.Info("shutting down http server gracefully")

	err := s.server.Shutdown(ctx)
	if err != nil {
		log.Error("graceful shutdown failed", zap.Error(err))

		return fmt.Errorf("failed to shutdown http server: %w", err)
	}

	log.Info("server stopped")

	return nil
}
