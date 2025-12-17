package server_test

import (
	"context"
	server "monitoring_service/internal/transport/http"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type MockTransport struct{}

func (m *MockTransport) RegisterRoutes(router *http.ServeMux) {
	router.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func TestServer_Lifecycle(t *testing.T) {
	services := []server.Transport{&MockTransport{}}
	srv := server.NewServer(services)
	ctx := context.Background()
	addr := "localhost:8080"

	err := srv.Run(ctx, addr)
	require.NoError(t, err)

	time.Sleep(100 * time.Millisecond)

	resp, err := http.Get("http://" + addr + "/ping")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	resp.Body.Close()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
	defer cancel()

	err = srv.Shutdown(shutdownCtx)
	assert.NoError(t, err)
}

func TestServer_ShutdownError(t *testing.T) {
	// TODO
}