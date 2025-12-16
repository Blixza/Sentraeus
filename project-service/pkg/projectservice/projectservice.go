// Package projectservice contains the main application logic for the project service.
package projectservice

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/config"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/db"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/repository"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/service"
	grpctransport "gitlab.crja72.ru/11-go/sentraeus/project-service/internal/transport/grpc"
	httptransport "gitlab.crja72.ru/11-go/sentraeus/project-service/internal/transport/http"
	"gitlab.crja72.ru/11-go/sentraeus/shared/grpcclient"
	"gitlab.crja72.ru/11-go/sentraeus/shared/logger"
	"go.uber.org/zap"
)

const shutdownTimeout = 10 * time.Second

// Run starts the service.
//
//nolint:funlen
func Run() {
	ctx := context.Background()

	var cfg config.ProjectServiceConfig

	err := config.LoadConfig("./config/.env", &cfg)
	if err != nil {
		panic(err)
	}

	log, err := initLogger(cfg.Env)
	if err != nil {
		panic(err)
	}

	ctx = logger.WithLogger(ctx, log)

	dsn := db.GetDSN(cfg.Postgres)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		panic(err)
	}

	pubkey, err := jwt.ParseRSAPublicKeyFromPEM([]byte(cfg.PublicJWTKey))
	if err != nil {
		panic(err)
	}

	monitoringService, err := grpcclient.NewMonitoringServiceClient(cfg.Monitoring.Addr)
	if err != nil {
		panic(err)
	}

	projectRepository := repository.NewPostgresProjectRepository(pool)
	projectService := service.NewProjectServicePostgres(projectRepository, monitoringService)

	projectTransport := httptransport.NewProjectService(projectService, pubkey)
	grpcTransport := grpctransport.NewServer(projectService)

	err = grpcTransport.Run(ctx, cfg.GRPC.Port)
	if err != nil {
		panic(err)
	}

	transport := httptransport.NewServer([]httptransport.Transport{
		projectTransport,
	})

	err = transport.Run(ctx, cfg.HTTP.Port)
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

	err = grpcTransport.Shutdown(ctx)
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
