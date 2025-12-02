package http

import (
	"context"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"gitlab.crja72.ru/11-go/sentraeus/internal/middleware"
	"gitlab.crja72.ru/11-go/sentraeus/internal/service"
	"gitlab.crja72.ru/11-go/sentraeus/internal/validate"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httperror"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httputil"
	"gitlab.crja72.ru/11-go/sentraeus/shared/logger"
	"gitlab.crja72.ru/11-go/sentraeus/shared/response"
	"go.uber.org/zap"
)

type AuthService struct {
	validator      *validator.Validate
	authService    service.AuthService
	sessionService service.SessionService
	jwtSecret      string

	server *http.Server
	mux    *http.ServeMux
}

func NewAuthService(authService service.AuthService, sessionService service.SessionService, jwtSecret string) *AuthService {
	return &AuthService{
		validator:      validate.New(),
		authService:    authService,
		sessionService: sessionService,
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
	log := logger.LoggerFromCtx(ctx)

	var data SignUpRequest

	err := httputil.ReadJSON(r, &data)
	if err != nil {
		log.Error("failed to read json", zap.Error(err))
		return httperror.ErrBadRequest
	}

	err = s.validator.Struct(data)
	if err != nil {
		log.Error("failed to validate", zap.Error(err))
		return httperror.NewValidationError(err.(validator.ValidationErrors))
	}

	token, err := s.authService.RegisterUser(ctx, service.RegisterUserPayload{
		Email:    data.Email,
		Password: data.Password,
	})
	if err != nil {
		log.Error("failed to register user", zap.Error(err))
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
	log := logger.LoggerFromCtx(ctx)

	var data SignInRequest

	err := httputil.ReadJSON(r, &data)
	if err != nil {
		log.Error("failed to read json", zap.Error(err))
		return httperror.ErrBadRequest
	}

	err = s.validator.Struct(data)
	if err != nil {
		log.Error("failed to validate", zap.Error(err))
		return httperror.NewValidationError(err.(validator.ValidationErrors))
	}

	token, err := s.authService.LoginUser(ctx, service.LoginUserPayload{
		Email:    data.Email,
		Password: data.Password,
	})
	if err != nil {
		log.Error("failed to login user", zap.Error(err))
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
	log := logger.LoggerFromCtx(ctx)

	session, ok := middleware.GetSessionFromCtx(ctx)
	if !ok {
		return httperror.ErrUnauthorized
	}

	log.Debug("New request", zap.Any("user_id", session.UserID), zap.Any("session", session))

	token, err := s.authService.CreateJWTToken(ctx, s.jwtSecret, session.UserID)
	if err != nil {
		log.Error("failed to refresh jwt", zap.Error(err))
		return httperror.ErrInternal
	}

	return httputil.WriteJSON(w, response.Ok("Ok", map[string]string{"token": token}))
}

func (s *AuthService) Run(ctx context.Context, addr string) error {
	log := logger.LoggerFromCtx(ctx)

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
		log.Info("server started", zap.String("addr", addr))
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("app crashed", zap.Error(err))
		}
		log.Info("http server stopped ListenAndServe")
	}()

	return nil
}

func (s *AuthService) Shutdown(ctx context.Context) error {
	log := logger.LoggerFromCtx(ctx)
	log.Info("shutting down http server gracefully")

	if err := s.server.Shutdown(ctx); err != nil {
		log.Error("graceful shutdown failed", zap.Error(err))
		return err
	}

	log.Info("server stopped")
	return nil
}
