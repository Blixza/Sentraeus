package http

import (
	"context"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"gitlab.crja72.ru/11-go/sentraeus/internal/httperror"
	"gitlab.crja72.ru/11-go/sentraeus/internal/httputil"
	"gitlab.crja72.ru/11-go/sentraeus/internal/middleware"
	"gitlab.crja72.ru/11-go/sentraeus/internal/response"
	"gitlab.crja72.ru/11-go/sentraeus/internal/service"
	"gitlab.crja72.ru/11-go/sentraeus/internal/validate"
	"go.uber.org/zap"
)

type AuthService struct {
	validator      *validator.Validate
	authService    service.AuthService
	sessionService service.SessionService
	log            *zap.Logger
	jwtSecret      string

	server *http.Server
	mux    *http.ServeMux
}

func NewAuthService(authService service.AuthService, sessionService service.SessionService, logger *zap.Logger, jwtSecret string) *AuthService {
	return &AuthService{
		validator:      validate.New(),
		authService:    authService,
		sessionService: sessionService,
		log:            logger,
		jwtSecret:      jwtSecret,
	}
}

func (s *AuthService) RegisterRoutes(router *http.ServeMux) {
	router.HandleFunc("POST /auth/signup", httperror.HandleError(s.SignUp))
	router.HandleFunc("POST /auth/login", httperror.HandleError(s.SignIn))
	router.HandleFunc("POST /auth/refresh",
		httperror.HandleError(
			middleware.AuthCookie(s.sessionService)(s.RefreshJWT),
		),
	)
}

type SignUpRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

func (s *AuthService) SignUp(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var data SignUpRequest

	err := httputil.ReadJSON(r, &data)
	if err != nil {
		s.log.Error("failed to read json", zap.Error(err))
		return httperror.ErrBadRequest
	}

	err = s.validator.Struct(data)
	if err != nil {
		s.log.Error("failed to validate", zap.Error(err))
		return httperror.NewValidationError(err.(validator.ValidationErrors))
	}

	token, err := s.authService.RegisterUser(ctx, service.RegisterUserPayload{
		Email:    data.Email,
		Password: data.Password,
	})
	if err != nil {
		s.log.Error("failed to register user", zap.Error(err))
		return httperror.ErrInternal
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	return httputil.WriteJSON(w, response.Created("User registered successfully", nil))
}

type SignInRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

func (s *AuthService) SignIn(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	var data SignInRequest

	err := httputil.ReadJSON(r, &data)
	if err != nil {
		s.log.Error("failed to read json", zap.Error(err))
		return httperror.ErrBadRequest
	}

	err = s.validator.Struct(data)
	if err != nil {
		s.log.Error("failed to validate", zap.Error(err))
		return httperror.NewValidationError(err.(validator.ValidationErrors))
	}

	token, err := s.authService.LoginUser(ctx, service.LoginUserPayload{
		Email:    data.Email,
		Password: data.Password,
	})
	if err != nil {
		s.log.Error("failed to login user", zap.Error(err))
		return httperror.ErrInternal
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	return httputil.WriteJSON(w, response.Ok("Ok", nil))
}

func (s *AuthService) RefreshJWT(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	session, ok := middleware.GetSessionFromCtx(ctx)
	if !ok {
		return httperror.ErrUnauthorized
	}

	s.log.Debug("New request", zap.Any("user_id", session.UserID), zap.Any("session", session))

	token, err := s.authService.CreateJWTToken(ctx, s.jwtSecret, session.UserID)
	if err != nil {
		s.log.Error("failed to refresh jwt", zap.Error(err))
		return httperror.ErrInternal
	}

	return httputil.WriteJSON(w, response.Ok("Ok", map[string]string{"token": token}))
}

func (s *AuthService) Run(addr string) error {
	mux := http.NewServeMux()
	s.RegisterRoutes(mux)
	s.mux = mux

	s.server = &http.Server{
		Addr:         addr,
		Handler:      s.mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		s.log.Info("server started", zap.String("addr", addr))
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.log.Error("app crashed", zap.Error(err))
		}
		s.log.Info("http server stopped ListenAndServe")
	}()

	return nil
}

func (s *AuthService) Shutdown(ctx context.Context) error {
	s.log.Info("shutting down http server gracefully")

	if err := s.server.Shutdown(ctx); err != nil {
		s.log.Error("graceful shutdown failed", zap.Error(err))
		return err
	}

	s.log.Info("server stopped")
	return nil
}
