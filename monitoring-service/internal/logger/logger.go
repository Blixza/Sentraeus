// Package logger provides a centralized way to initialize and manage a zap.Logger,
// including handling context-aware logging and providing global access.
package logger

import (
	"context"

	"go.uber.org/zap"
)

type ctxLogger struct{}

var globalLogger *zap.Logger //nolint:gochecknoglobals

// Init initializes and configures a new zap.Logger based on the environment
// ("prod" or "dev"), sets it as the global zap logger, and returns the instance.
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

// ContextWithLogger returns a new context with the provided zap.Logger attached.
func ContextWithLogger(ctx context.Context, l *zap.Logger) context.Context {
	return context.WithValue(ctx, ctxLogger{}, l)
}

// FromContext retrieves the zap.Logger from the context.
// If no logger is found in the context, it falls back to the globally configured logger.
func FromContext(ctx context.Context) *zap.Logger {
	if l, ok := ctx.Value(ctxLogger{}).(*zap.Logger); ok {
		return l
	}

	if globalLogger != nil {
		return globalLogger
	}

	return zap.L()
}

// Global returns the application's globally configured zap.Logger instance.
func Global() *zap.Logger {
	if globalLogger != nil {
		return globalLogger
	}

	return zap.L()
}
