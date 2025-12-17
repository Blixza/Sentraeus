// Package authservice contains the main application logic for the authentication service.
package authservice

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/config"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/db"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/repository"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/service"
	httptransport "gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/transport/http"
	"gitlab.crja72.ru/11-go/sentraeus/shared/logger"
	"go.uber.org/zap"
)

const shutdownTimeout = 10 * time.Second

// Run initializes and starts the auth-service application.
//
//nolint:funlen
func Run() {
	ctx := context.Background()

	var cfg config.AuthServiceConfig

	err := config.LoadConfig("./config/.env", &cfg)
	if err != nil {
		panic(err)
	}

	log, err := initLogger(cfg.Env)
	if err != nil {
		panic(fmt.Sprintf("failed to initialize logger: %v", err))
	}

	ctx = logger.WithLogger(ctx, log)

	dsn := db.GetDSN(cfg.Postgres)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		panic(err)
	}

	log.Debug("connected to postgres")

	//nolint:exhaustruct
	red := redis.NewClient(&redis.Options{
		Addr: net.JoinHostPort(cfg.Redis.Host, cfg.Redis.Port),
	})

	log.Debug("connected to redis")

	userRepo := repository.NewPostgresUserRepository(pool)
	userService := service.NewUserService(userRepo)

	sessionRepo := repository.NewPostgresSessionRepository(pool)
	sessionService := service.NewSessionService(sessionRepo)
	cachedSessionService := service.NewSessionServiceCached(sessionService, red)

	authService := service.NewAuthService(userService, cachedSessionService, cfg.PrivateJWTKey)

	userHTTP := httptransport.NewUserService(userService, cachedSessionService)

	authHTTP := httptransport.NewAuthService(authService, cachedSessionService)

	transport := httptransport.NewServer([]httptransport.Transport{
		authHTTP,
		userHTTP,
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
