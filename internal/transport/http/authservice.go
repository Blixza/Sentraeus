package http

import (
	"net/http"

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
	log            zap.Logger
}

func NewAuthService(authService service.AuthService, sessionService service.SessionService, logger zap.Logger) *AuthService {
	return &AuthService{
		validator:      validate.New(),
		authService:    authService,
		sessionService: sessionService,
		log:            logger,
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

	err := httputil.ReadJSON(r, data)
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

	err := httputil.ReadJSON(r, data)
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

	return nil
}
