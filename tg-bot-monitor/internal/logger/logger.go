// Package logger provides logging functionality.
package logger

import (
	"context"

	"go.uber.org/zap"
)

type ctxLogger struct{}

var globalLogger *zap.Logger

// Init initializes the logger.
func Init(environment string) *zap.Logger {
	var log *zap.Logger

	var err error

	if environment == "prod" {
		log, err = zap.NewProduction()
	} else {
		log, err = zap.NewDevelopment()
	}

	if err != nil {
		log = zap.NewExample()
	}

	zap.ReplaceGlobals(log)
	globalLogger = log

	return log
}

// ContextWithLogger returns a new context with the given logger.
func ContextWithLogger(ctx context.Context, l *zap.Logger) context.Context {
	return context.WithValue(ctx, ctxLogger{}, l)
}

// FromContext returns the logger from the context.
func FromContext(ctx context.Context) *zap.Logger {
	if l, ok := ctx.Value(ctxLogger{}).(*zap.Logger); ok {
		return l
	}

	if globalLogger != nil {
		return globalLogger
	}

	return zap.L()
}

// Global returns the global logger instance.
func Global() *zap.Logger {
	if globalLogger != nil {
		return globalLogger
	}

	return zap.L()
}
