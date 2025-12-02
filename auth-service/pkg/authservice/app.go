// Package authservice contains the main application logic for the authentication service.
package authservice

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.crja72.ru/11-go/sentraeus/internal/config"
	"gitlab.crja72.ru/11-go/sentraeus/internal/db"
	"gitlab.crja72.ru/11-go/sentraeus/internal/repository"
	"gitlab.crja72.ru/11-go/sentraeus/internal/service"
	httpAuthService "gitlab.crja72.ru/11-go/sentraeus/internal/transport/http"
	"gitlab.crja72.ru/11-go/sentraeus/shared/logger"
	"go.uber.org/zap"
)

const shutdownTimeout = 10 * time.Second

// Run initializes and starts the auth-service application.
func Run() {
	ctx := context.Background()

	var cfg config.AuthServiceConfig

	err := config.LoadConfig("./config/.env", &cfg)
	if err != nil {
		panic(err)
	}

	var log *zap.Logger

	if cfg.Env == "development" {
		log, err = zap.NewDevelopment(zap.AddCaller())
		if err != nil {
			panic(err)
		}
	} else {
		log, err = zap.NewProduction()
		if err != nil {
			panic(err)
		}
	}

	ctx = logger.WithLogger(ctx, log)

	dsn := db.GetDSN(cfg.Postgres)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		panic(err)
	}

	userRepo := repository.NewPostgresUserRepository(pool)
	sessionRepo := repository.NewPostgresSessionRepository(pool)

	sessionService := service.NewSessionService(sessionRepo)
	userService := service.NewUserService(userRepo)

	authService := service.NewAuthService(userService, sessionService, cfg.PrivateJWTKey)

	authHTTP := httpAuthService.NewAuthService(authService, sessionService)

	err = authHTTP.Run(ctx, cfg.HTTP.Port)
	if err != nil {
		panic(err)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	err = authHTTP.Shutdown(ctx)
	if err != nil {
		log.Error("shutdown failed", zap.Error(err))
	}
}
