package middleware_test

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/middleware"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httperror"
)

func generateTestToken(t *testing.T, privKey *rsa.PrivateKey, userID string, expired bool) string {
	t.Helper()
	claims := jwt.MapClaims{
		"user_id": userID,
		"iss":     "sentraeus",
		"iat":     time.Now().Unix(),
		"sub":     userID,
	}

	if expired {
		claims["exp"] = time.Now().Add(-time.Hour).Unix()
	} else {
		claims["exp"] = time.Now().Add(time.Hour).Unix()
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signed, err := token.SignedString(privKey)
	require.NoError(t, err)

	return signed
}

func setupKeys(t *testing.T) (*rsa.PrivateKey, *rsa.PublicKey) {
	t.Helper()
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	return privKey, &privKey.PublicKey
}

func TestJWTAuth_ValidToken(t *testing.T) {
	privKey, pubKey := setupKeys(t)
	userID := uuid.New().String()
	token := generateTestToken(t, privKey, userID, false)

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler := middleware.JWTAuth(pubKey)(func(w http.ResponseWriter, r *http.Request) error {
		id := middleware.GetUserID(r)
		require.Equal(t, userID, id.String())
		w.WriteHeader(http.StatusOK)
		return nil
	})

	err := handler(rec, req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Result().StatusCode)
}

func TestJWTAuth_ExpiredToken(t *testing.T) {
	privKey, pubKey := setupKeys(t)
	userID := uuid.New().String()
	token := generateTestToken(t, privKey, userID, true)

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler := middleware.JWTAuth(pubKey)(func(w http.ResponseWriter, r *http.Request) error {
		w.WriteHeader(http.StatusOK)
		return nil
	})

	err := handler(rec, req)
	require.Equal(t, httperror.ErrUnauthorized, err)
}

func TestJWTAuth_NoToken(t *testing.T) {
	_, pubKey := setupKeys(t)

	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()

	handler := middleware.JWTAuth(pubKey)(func(w http.ResponseWriter, r *http.Request) error {
		w.WriteHeader(http.StatusOK)
		return nil
	})

	err := handler(rec, req)
	require.Equal(t, httperror.ErrUnauthorized, err)
}

func TestJWTAuth_InvalidPrefix(t *testing.T) {
	privKey, pubKey := setupKeys(t)
	userID := uuid.New().String()
	token := generateTestToken(t, privKey, userID, false)

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Token "+token)
	rec := httptest.NewRecorder()

	handler := middleware.JWTAuth(pubKey)(func(w http.ResponseWriter, r *http.Request) error {
		w.WriteHeader(http.StatusOK)
		return nil
	})

	err := handler(rec, req)
	require.Equal(t, httperror.ErrUnauthorized, err)
}
