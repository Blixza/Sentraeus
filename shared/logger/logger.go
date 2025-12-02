// Package logger provides utilities for adding and retrieving a logger from a context.
package logger

import (
	"context"

	"go.uber.org/zap"
)

type ctxKeyLogger struct{}

// WithLogger adds the logger to the context.
func WithLogger(ctx context.Context, logger *zap.Logger) context.Context {
	return context.WithValue(ctx, ctxKeyLogger{}, logger)
}

// FromCtx retrieves the logger from the context.
func FromCtx(ctx context.Context) *zap.Logger {
	l, ok := ctx.Value(ctxKeyLogger{}).(*zap.Logger)
	if !ok {
		return zap.L()
	}

	return l
}
