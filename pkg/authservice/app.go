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
	"go.uber.org/zap"
)

func Run() {
	ctx := context.Background()

	var cfg config.AuthServiceConfig
	err := config.LoadConfig("./config/.authservice.env", &cfg)
	if err != nil {
		panic(err)
	}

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

	var logger *zap.Logger

	if cfg.Env == "development" {
		logger, err = zap.NewDevelopment(zap.AddCaller(), zap.AddCallerSkip(2))

		if err != nil {
			panic(err)
		}
	} else {
		logger, err = zap.NewProduction()
		if err != nil {
			panic(err)
		}
	}

	authHTTP := httpAuthService.NewAuthService(authService, sessionService, logger, cfg.PrivateJWTKey)

	if err := authHTTP.Run(cfg.HTTP.Port); err != nil {
		panic(err)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := authHTTP.Shutdown(ctx); err != nil {
		logger.Fatal("shutdown failed", zap.Error(err))
	}
}
