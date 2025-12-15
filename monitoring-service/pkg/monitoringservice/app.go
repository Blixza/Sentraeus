// Package monitoringservice provides the main entry point for the monitoring service.
package monitoringservice

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"monitoring_service/internal/config"
	"monitoring_service/internal/db"
	"monitoring_service/internal/db/postgres"
	"monitoring_service/internal/kafka/broker"
	"monitoring_service/internal/logger"
	"monitoring_service/internal/service"
	servicechecker "monitoring_service/internal/service_checker"
	grpctransport "monitoring_service/internal/transport/grpc"
	server "monitoring_service/internal/transport/http"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.crja72.ru/11-go/sentraeus/shared/grpcclient"
	"go.uber.org/zap"
)

const shutdownTimeout = 10 * time.Second

// TelegramNotifier implements the Notifier interface for Telegram notifications.
// It sends a notification about a service status change to Telegram.
type TelegramNotifier struct{}

// Notify sends a notification about a service status change to Telegram.
func (t *TelegramNotifier) Notify(serviceName string, status string) error {
	log.Printf("Telegram notify: %s is %s", serviceName, status)

	return nil
}

// Run starts the service checker.
func Run() {
	var cfg config.MonitoringServiceConfig
	err := config.LoadConfig("./config/.env", &cfg)
	if err != nil {
		panic(err)
	}

	log := logger.Init(cfg.Environment)

	ctx := logger.ContextWithLogger(context.Background(), log)

	jwtPubKey, err := jwt.ParseRSAPublicKeyFromPEM([]byte(cfg.JWTPublicKey))

	if err != nil {
		log.Error("failed to parse JWT public key", zap.Error(err))
	}

	dsn := db.GetDSN(cfg.Postgres)

	db, err := db.NewPostgresPool(dsn)
	if err != nil {
		log.Error("failed to connect to db", zap.Error(err))
	}
	defer db.Close()

	log.Info("connected to db")

	producer := broker.NewProducer(ctx, cfg.Kafka.Host, cfg.Kafka.Port)
	defer producer.Close()

	serviceRepo := postgres.NewServiceRepo(db)
	historyRepo := postgres.NewStatusHistoryPool(db)
	notifier := &TelegramNotifier{}

	serviceManager := service.NewServiceManager(serviceRepo, log)
	serviceChecker := servicechecker.New(serviceRepo, historyRepo, producer, log, notifier)

	projectService, err := grpcclient.NewProjectMonitoringServiceClient(cfg.ProjectService.Addr)
	if err != nil {
		log.Error("failed to connect to project service", zap.Error(err))
	}
	defer projectService.Shutdown(ctx)

	monitoringService := server.NewMonitoringService(serviceChecker, jwtPubKey, serviceManager, projectService)

	transport := server.NewServer([]server.Transport{
		monitoringService,
	})

	grpcTransport := grpctransport.NewServer(serviceRepo)

	err = grpcTransport.Run(ctx, cfg.GRPC.Port)
	if err != nil {
		log.Error("failed to start grpc server", zap.Error(err))
	}

	go func() {
		log.Info("starting HTTP server", zap.String("port", cfg.HTTP.Port))
		if err := transport.Run(ctx, cfg.HTTP.Port); err != nil && err != http.ErrServerClosed {
			log.Error("HTTP server error", zap.Error(err))
		}
	}()

	log.Info("service checker started")
	serviceChecker.CheckAll(ctx)

	ticker := time.NewTicker(time.Duration(cfg.CheckIntervalsSecs) * time.Second)
	defer ticker.Stop()

	consumer := broker.NewConsumer(ctx, "notification-service-group", cfg.Kafka.Host, cfg.Kafka.Port)
	defer consumer.Close()

	go consumer.Start(ctx, broker.HandleStatusEvent)

	go func() {
		for {
			select {
			case <-ticker.C:
				serviceChecker.CheckAll(ctx)
			case <-ctx.Done():
				return
			}
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	<-stop

	log.Info("shutting down...")

	ctxShutdown, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := transport.Shutdown(ctxShutdown); err != nil {
		log.Error("HTTP server shutdown failed", zap.Error(err))
	}

	if err := grpcTransport.Shutdown(ctxShutdown); err != nil {
		log.Error("gRPC server shutdown failed", zap.Error(err))
	}

	log.Info("shutdown completed")
}
