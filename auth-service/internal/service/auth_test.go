package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/model"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/service"
	mockservice "gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/service/mocks"
	"go.uber.org/mock/gomock"
	"golang.org/x/crypto/bcrypt"
)

const password = "strongpassword"

func TestRegisterUser(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	sessionServiceMock := mockservice.NewMockSessionService(ctrl)
	userServiceMock := mockservice.NewMockUserService(ctrl)

	id := uuid.New()

	//nolint:exhaustruct
	user := model.User{
		Email: "admin@admin.admin",
	}

	authService := service.NewAuthService(userServiceMock, sessionServiceMock, examplePEMPrivate)

	userServiceMock.EXPECT().
		CreateUser(t.Context(), gomock.Any()).
		DoAndReturn(func(_ context.Context, data service.CreateUserPayload) {
			require.Equal(t, user.Email, data.Email)
			require.NoError(t, bcrypt.CompareHashAndPassword([]byte(data.Password), []byte(password)))
		}).Times(1).Return(id, nil)

	sessionServiceMock.EXPECT().CreateSession(t.Context(), id).Times(1).Return("token", nil)

	token, err := authService.RegisterUser(t.Context(), service.RegisterUserPayload{
		Email:    user.Email,
		Password: password,
	})

	require.NoError(t, err)
	require.NotEmpty(t, token)
}

func TestLoginUser(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	sessionServiceMock := mockservice.NewMockSessionService(ctrl)
	userServiceMock := mockservice.NewMockUserService(ctrl)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	require.NoError(t, err)

	id := uuid.New()

	//nolint:exhaustruct
	user := model.User{
		ID:             id,
		Email:          "admin@admin.admin",
		HashedPassword: string(hashedPassword),
	}

	authService := service.NewAuthService(userServiceMock, sessionServiceMock, examplePEMPrivate)

	userServiceMock.EXPECT().FindUserByEmail(t.Context(), user.Email).Times(1).Return(user, nil)

	sessionServiceMock.EXPECT().CreateSession(t.Context(), id).Times(1).Return("token", nil)
	token, err := authService.LoginUser(t.Context(), service.LoginUserPayload{
		Email:    user.Email,
		Password: password,
	})

	require.NoError(t, err)
	require.NotEmpty(t, token)
}

func TestLoginUser_WrongPassword(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	sessionServiceMock := mockservice.NewMockSessionService(ctrl)
	userServiceMock := mockservice.NewMockUserService(ctrl)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	require.NoError(t, err)

	id := uuid.New()

	//nolint:exhaustruct
	user := model.User{
		ID:             id,
		Email:          "admin@admin.admin",
		HashedPassword: string(hashedPassword),
	}

	authService := service.NewAuthService(userServiceMock, sessionServiceMock, examplePEMPrivate)

	userServiceMock.EXPECT().FindUserByEmail(t.Context(), user.Email).Times(1).Return(user, nil)
	_, err = authService.LoginUser(t.Context(), service.LoginUserPayload{
		Email:    user.Email,
		Password: "wrongpassword",
	})

	require.ErrorIs(t, err, service.ErrWrongPassword)
}

func TestLoginUser_UserNotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	sessionServiceMock := mockservice.NewMockSessionService(ctrl)
	userServiceMock := mockservice.NewMockUserService(ctrl)

	authService := service.NewAuthService(userServiceMock, sessionServiceMock, examplePEMPrivate)

	userServiceMock.EXPECT().FindUserByEmail(t.Context(), "admin@admin.admin").Times(1).Return(
		//nolint:exhaustruct
		model.User{},
		service.ErrUserNotFound,
	)
	_, err := authService.LoginUser(t.Context(), service.LoginUserPayload{
		Email:    "admin@admin.admin",
		Password: "wrongpassword",
	})

	require.ErrorIs(t, err, service.ErrUserNotFound)
}

func TestCreateJWTToken(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	sessionServiceMock := mockservice.NewMockSessionService(ctrl)
	userServiceMock := mockservice.NewMockUserService(ctrl)

	id := uuid.New()

	//nolint:exhaustruct
	user := model.User{
		ID:    id,
		Email: "admin@admin.admin",
	}

	authService := service.NewAuthService(userServiceMock, sessionServiceMock, examplePEMPrivate)

	userServiceMock.EXPECT().FindUserByID(t.Context(), id).Times(1).Return(user, nil)

	token, err := authService.CreateJWTToken(t.Context(), id)
	require.NoError(t, err)
	require.NotEmpty(t, token)
}

//nolint:lll
const examplePEMPrivate = `-----BEGIN PRIVATE KEY-----
MIIEvAIBADANBgkqhkiG9w0BAQEFAASCBKYwggSiAgEAAoIBAQCc0F/RG9GQyPHrUvu50X7vY1AMfblsQHgGyzjY+Mpw5QxlcRFkdHdmf3gCZEF0yjxx9YHosxw0VH5apSbUQIgJ7D1gLvUOJWGhDOUXiDAax/mzOlF44UPlRHhz81X5I3nLdPvxrGb6O384ziOer7EoFBD+hutskLevcvjdkf+iznkNPoetsZ/+lW1GgzODc7MdOcWCzpxYfEAFlDd3FOHVRjxC2fmp/skawj8wIYgKi4ivRR+DMxGlNj3lV3BCTs/Sd8wV7QBP/jjjo7bO3iJSdN6ngSJQBFREqcuwgB9u1Kzxl2SRQKiuEA1xZcAPwvXjgzJdFcslvMZIITuQbQNfAgMBAAECggEAOs3pIIFOFP1FuvljbEsjTqHvYr/CyNVkLSgIKVUilTNPcrrzyrfiDo2+cyclZKZyBEoMbTa9XOJSf6tu5ClO2mm8mlUBkEx0T/CF+E0ZvPFAsfUsmCfhThhfExwtIUAsbB9yWy5Lb4rgKm0i7l70EBN2S/xMTGn4d9KlgHE/a81qwTeP08lgLb57Ga8N66WlppYzY8h+RxNpwW6wvtwKnxgtWVk0YJVnErG9QclCPYBweAcLbykibso3cXlKWvAhtTz/hpi1hCmKZ7LiLBcOyyuIBzSC8GK0et6a+/iMdok7SfbEIhF/wsn3ZkzIBcq7Kdq2OcvGUu2WLVxVLm4AAQKBgQDaiN4iYytmsXAGiAqvsKTmxrK7mXDCfz6hoFW5QM7u22JGb1biJuPHtk2+x8Z9VCp38pjoLoFQWtHdWI3nyxA3TS/Yq58VxvP0PBx3TOrVTSbuPbn3/FTIZ7HBxQVy/PECBA3LWR9oiXB6kqKX4vyPkkHmVo92+N968ZK95iba1QKBgQC3sq+NLEMED35PKLLE4O/zizzEpBN/BQ5xgv1NvM6EXDHUpMby6QDs+YerNEmqpFnre22DbtA9Cpf6mEeTlqKhdvYRYLf05rdzJDklL1qv/10SjSW58Uspjhp6T0aV9FR7ZQQeSzzl7oWiXg1XUJRjxQb2eoD+hagzDrJ24uhXYwKBgCYY0CjMgwdvDWmGE97W+5hjsUr1D+xIRIHmsqsN+kU3p6VBybK5NuJdDKaiqx60KocomrF3UgHRI17kDjEHfHc3lIzANoaUXXkJdajylsnCnnPP/PiXW6xoL1vpXe7S260PSdxWWBxgQWSM5Z1267KXu7dNBcumzUbgkEVctw9VAoGAdCEzWAUOTMfaqwJomYw2RXnVrd6oMJmqutn7dqSQzh5Wpj6RQ0lH+4f4W6RPmeAStIqv/fIVFTHYSGTygvwszfSdtPi28szUVqcktTxNkYvXc/3lRrqjMJ8UYBQz5GK08dk3lEsuMZHry2y39GYNmVEaiMGDQOSQI877xarHBU8CgYAY/KtHEA6WOCi/2xaGPCE+uXL5+QPTfxZuo9J0U1bz/qQbDBpnuQ9zUeFYy4LCoUdjPLBBW74+O0pNajVcnns+ca03YzEYUk60P1d6SsKKu1k5zO7VwNJz072hlcEoYW5qRIzai++fRog0dLS9ek4elHXxD20mn5k1gzK1GK/CMw==
-----END PRIVATE KEY-----`
