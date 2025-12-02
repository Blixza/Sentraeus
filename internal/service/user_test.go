package service_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	mockrepo "gitlab.crja72.ru/11-go/sentraeus/internal/repository/mocks"
	"gitlab.crja72.ru/11-go/sentraeus/internal/service"
	"go.uber.org/mock/gomock"
)

func TestUserCreate(t *testing.T) {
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
