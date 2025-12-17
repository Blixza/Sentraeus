// Package httptransport provides HTTP transport services.
package httptransport

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/middleware"
	"gitlab.crja72.ru/11-go/sentraeus/shared/logger"
	"go.uber.org/zap"
)

const (
	// IdleTimeout defines the maximum amount of time to wait for the next request when keep-alives are enabled.
	IdleTimeout = 120 * time.Second
	// ReadTimeout defines the maximum duration for reading the entire request, including the body.
	ReadTimeout = 10 * time.Second
	// WriteTimeout defines the maximum duration before timing out writes of the response.
	WriteTimeout = 10 * time.Second
)

// Transport defines the interface for HTTP transport services.
type Transport interface {
	RegisterRoutes(router *http.ServeMux)
}

// Server represents the HTTP server.
type Server struct {
	server *http.Server
	mux    *http.ServeMux
}

// NewServer creates a new HTTP server with the provided services.
func NewServer(services []Transport) *Server {
	//nolint:exhaustruct
	s := &Server{
		mux: http.NewServeMux(),
	}

	for _, service := range services {
		service.RegisterRoutes(s.mux)
	}

	return s
}

// Run starts the http server.
func (s *Server) Run(ctx context.Context, addr string) error {
	log := logger.FromCtx(ctx)

	handler := middleware.Logger(log)(s.mux)

	//nolint:exhaustruct
	s.server = &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  ReadTimeout,
		WriteTimeout: WriteTimeout,
		IdleTimeout:  IdleTimeout,
	}

	go func() {
		log.Info("server started", zap.String("addr", addr))

		err := s.server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("app crashed", zap.Error(err))
		}

		log.Info("http server stopped ListenAndServe")
	}()

	return nil
}

// Shutdown gracefully shuts down the http server.
func (s *Server) Shutdown(ctx context.Context) error {
	log := logger.FromCtx(ctx)
	log.Info("shutting down http server gracefully")

	err := s.server.Shutdown(ctx)
	if err != nil {
		log.Error("graceful shutdown failed", zap.Error(err))

		return fmt.Errorf("failed to shutdown http server: %w", err)
	}

	log.Info("server stopped")

	return nil
}
