package service_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/model"
	mockrepo "gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/repository/mocks"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/service"
	"go.uber.org/mock/gomock"
)

func TestUserCreate(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userMock := mockrepo.NewMockUserRepository(ctrl)

	userMock.EXPECT().
		CreateUser(t.Context(), gomock.Any()).
		MaxTimes(1).
		Return(uuid.New(), nil)

	userService := service.NewUserService(userMock)

	id, err := userService.CreateUser(t.Context(), service.CreateUserPayload{
		Email:    "admin@admin.admin",
		Password: "adminadmin",
	})

	require.NoError(t, err)
	require.NotZero(t, id)
}

func TestFindUserByEmail(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userMock := mockrepo.NewMockUserRepository(ctrl)
	userMock.EXPECT().
		FindUserByEmail(t.Context(), "admin@admin.admin").
		MaxTimes(1).
		Return(model.User{ID: uuid.Max, Email: "admin@admin.admin", HashedPassword: "", CreatedAt: time.Now()}, nil)

	userService := service.NewUserService(userMock)
	user, err := userService.FindUserByEmail(t.Context(), "admin@admin.admin")

	require.Equal(t, "admin@admin.admin", user.Email)
	require.NoError(t, err)
	require.NotZero(t, user)
}

func TestFindUserByID(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userMock := mockrepo.NewMockUserRepository(ctrl)
	userMock.EXPECT().
		FindUserByID(t.Context(), uuid.Max).
		MaxTimes(1).
		Return(model.User{ID: uuid.Max, Email: "admin@admin.admin", HashedPassword: "", CreatedAt: time.Now()}, nil)

	userService := service.NewUserService(userMock)
	user, err := userService.FindUserByID(t.Context(), uuid.Max)

	require.Equal(t, user.ID, uuid.Max)
	require.NoError(t, err)
	require.NotZero(t, user)
}
