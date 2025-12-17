package httputil_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httputil"
)

func TestWriteJSON(t *testing.T) {
	t.Parallel()

	data := map[string]string{
		"key": "value",
	}

	rec := httptest.NewRecorder()

	err := httputil.WriteJSON(rec, data)
	require.NoError(t, err)

	expected := `{"key":"value"}`
	require.Equal(t, expected, rec.Body.String())

	require.Equal(t, rec.Result().StatusCode, 200)
}

func TestWriteJSON_Error(t *testing.T) {
	t.Parallel()
	invalidData := make(chan int)

	rec := httptest.NewRecorder()

	err := httputil.WriteJSON(rec, invalidData)
	require.Error(t, err)
}

func TestReadJSON(t *testing.T) {
	t.Parallel()
	data := map[string]string{
		"key": "value",
	}

	reqBody, err := json.Marshal(data)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewReader(reqBody))

	var result map[string]string

	err = httputil.ReadJSON(req, &result)

	require.NoError(t, err)

	require.Equal(t, result["key"], "value")
}

func TestReadJSON_Error(t *testing.T) {
	t.Parallel()
	invalidJSON := []byte("{key: value}")

	req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewReader(invalidJSON))

	var result map[string]string

	err := httputil.ReadJSON(req, &result)

	require.Error(t, err)
}
