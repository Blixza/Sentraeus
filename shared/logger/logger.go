package logger

import (
	"context"

	"go.uber.org/zap"
)

type ctxKeyLogger struct{}

func WithLogger(ctx context.Context, logger *zap.Logger) context.Context {
	return context.WithValue(ctx, ctxKeyLogger{}, logger)
}

func LoggerFromCtx(ctx context.Context) *zap.Logger {
	l, ok := ctx.Value(ctxKeyLogger{}).(*zap.Logger)
	if !ok {
		return zap.L()
	}
	
	return l
}
