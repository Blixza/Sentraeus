// Package projectservice contains the main application logic for the project service.
package projectservice

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	httptransport "gitlab.crja72.ru/11-go/sentraeus/project-service/internal/transport/http"
	"go.uber.org/zap"
)

const shutdownTimeout = 10 * time.Second

// Run starts the service.
func Run() {
	ctx := context.Background()

	log, err := initLogger("development")
	if err != nil {
		panic(err)
	}

	transport := httptransport.NewServer([]httptransport.Transport{})

	err = transport.Run(ctx, ":8080")
	if err != nil {
		panic(err)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	err = transport.Shutdown(ctx)
	if err != nil {
		log.Error("shutdown failed", zap.Error(err))
	}
}

func initLogger(env string) (*zap.Logger, error) {
	var (
		log *zap.Logger
		err error
	)

	if env == "development" {
		log, err = zap.NewDevelopment(zap.AddCaller())
		if err != nil {
			return nil, fmt.Errorf("failed to initialize logger: %w", err)
		}
	} else {
		log, err = zap.NewProduction()
		if err != nil {
			return nil, fmt.Errorf("failed to initialize logger: %w", err)
		}
	}

	return log, nil
}
