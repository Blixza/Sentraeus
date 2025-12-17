package httperror_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httperror"
)

func TestHandleError_NoError(t *testing.T) {
	h := httperror.HandleError(func(w http.ResponseWriter, r *http.Request) error {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("all good"))
		return nil
	})

	req := httptest.NewRequest(http.MethodGet, "localhost:3000", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)
	require.Equal(t, "all good", rr.Body.String())
}

func TestHandleError_NonHTTPError_Ignored(t *testing.T) {
	h := httperror.HandleError(func(w http.ResponseWriter, r *http.Request) error {
		return errors.New("1")
	})

	req := httptest.NewRequest(http.MethodGet, "localhost:3000", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	require.Equal(t, http.StatusInternalServerError, rr.Code)
	require.NotEmpty(t, rr.Body.String())
}

func TestHandleError_HTTPError_WritesJSON(t *testing.T) {
	wantStatus := http.StatusTeapot

	h := httperror.HandleError(func(w http.ResponseWriter, r *http.Request) error {
		return httperror.NewHTTPError(wantStatus, "teapot", nil)
	})

	req := httptest.NewRequest(http.MethodGet, "localhost:3000", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	require.Equal(t, wantStatus, rr.Code)
	require.NotEmpty(t, rr.Body.String())
}
