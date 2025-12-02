package middleware

import (
	"net/http"

	"gitlab.crja72.ru/11-go/sentraeus/shared/logger"
	"go.uber.org/zap"
)

// Logger is a middleware that injects a logger into the request context.
func Logger(log *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			ctx = logger.WithLogger(ctx, log)
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		})
	}
}
