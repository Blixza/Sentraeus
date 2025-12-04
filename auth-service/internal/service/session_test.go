package service_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gitlab.crja72.ru/11-go/sentraeus/internal/model"
	mockrepo "gitlab.crja72.ru/11-go/sentraeus/internal/repository/mocks"
	"gitlab.crja72.ru/11-go/sentraeus/internal/service"
	"go.uber.org/mock/gomock"
)

func TestCreateSession(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSessionRepo := mockrepo.NewMockSessionRepository(ctrl)
	sessionService := service.NewSessionService(mockSessionRepo)

	mockSessionRepo.EXPECT().
		CreateSession(t.Context(), gomock.AssignableToTypeOf(
			//nolint:exhaustruct
			model.Session{},
		)).
		DoAndReturn(func(_ context.Context, s model.Session) {
			require.NotEmpty(t, s.HashedToken)
		}).
		Times(1).
		Return(uuid.Max, nil)

	token, err := sessionService.CreateSession(t.Context(), uuid.Max)

	require.NoError(t, err)
	require.NotEmpty(t, token)
}

func TestDestroySession(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSessionRepo := mockrepo.NewMockSessionRepository(ctrl)
	sessionService := service.NewSessionService(mockSessionRepo)

	mockSessionRepo.EXPECT().DeleteSession(t.Context(), uuid.Max).Times(1).Return(nil)

	err := sessionService.DestroySession(t.Context(), uuid.Max)

	require.NoError(t, err)
}

func TestExtendSession(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		date := time.Now()

		//nolint:exhaustruct
		session := model.Session{
			ID: uuid.Max,
		}

		mockSessionRepo := mockrepo.NewMockSessionRepository(ctrl)
		sessionService := service.NewSessionService(mockSessionRepo)

		mockSessionRepo.EXPECT().ExtendSession(t.Context(), session.ID, date.Add(service.HalfSessionDuration)).Return(nil)

		err := sessionService.ExtendSession(t.Context(), session.ID)

		require.NoError(t, err)
	})
}

func TestGetSessionByToken(t *testing.T) {
	t.Parallel()

	token := "123"
	hash := sha256.Sum256([]byte(token))
	hashedToken := hex.EncodeToString(hash[:])

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSessionRepo := mockrepo.NewMockSessionRepository(ctrl)
	sessionService := service.NewSessionService(mockSessionRepo)

	mockSessionRepo.EXPECT().
		GetSessionByToken(t.Context(), hashedToken).
		Times(1).
		Return(
			//nolint:exhaustruct
			model.Session{ID: uuid.Max, HashedToken: hashedToken},
			nil,
		)

	session, err := sessionService.GetSessionByToken(t.Context(), token)

	require.NoError(t, err)
	require.Equal(t, uuid.Max, session.ID)
	require.Equal(t, hashedToken, session.HashedToken)
}

func TestGetSessionByID(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSessionRepo := mockrepo.NewMockSessionRepository(ctrl)
	sessionService := service.NewSessionService(mockSessionRepo)

	mockSessionRepo.EXPECT().
		GetSessionByID(t.Context(), uuid.Max).
		Times(1).
		Return(
			//nolint:exhaustruct
			model.Session{ID: uuid.Max},
			nil,
		)

	session, err := sessionService.GetSessionByID(t.Context(), uuid.Max)

	require.NoError(t, err)
	require.Equal(t, uuid.Max, session.ID)
}
