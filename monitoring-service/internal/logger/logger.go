package logger

import (
	"context"

	"go.uber.org/zap"
)

type ctxLogger struct{}

var globalLogger *zap.Logger

func Init(environment string) *zap.Logger {
	var (
		log *zap.Logger
		err error
	)

	if environment == "prod" {
		log, err = zap.NewProduction(zap.AddStacktrace(zap.PanicLevel))
	} else {
		log, err = zap.NewDevelopment(zap.AddStacktrace(zap.PanicLevel))
	}

	if err != nil {
		log = zap.NewExample()
	}

	zap.ReplaceGlobals(log)
	globalLogger = log

	return log
}

func ContextWithLogger(ctx context.Context, l *zap.Logger) context.Context {
	return context.WithValue(ctx, ctxLogger{}, l)
}

func LoggerFromContext(ctx context.Context) *zap.Logger {
	if l, ok := ctx.Value(ctxLogger{}).(*zap.Logger); ok {
		return l
	}

	if globalLogger != nil {
		return globalLogger
	}

	return zap.L()
}

func Global() *zap.Logger {
	if globalLogger != nil {
		return globalLogger
	}

	return zap.L()
}
