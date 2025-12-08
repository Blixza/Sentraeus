// Package middleware provides HTTP middleware for the authentication service.
package middleware

import (
	"context"
	"net/http"

	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/model"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/service"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httperror"
)

type authCookieKey string

const (
	// AuthCookieKey is the context key used to store the session extracted from the auth cookie.
	AuthCookieKey authCookieKey = "token"
)

// AuthCookie is a middleware that extracts the session from the "token" cookie
// and injects it into the request context.
func AuthCookie(sessionService service.SessionService) func(httperror.HandlerFunc) httperror.HandlerFunc {
	return func(next httperror.HandlerFunc) httperror.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			ctx := r.Context()

			cookie, err := r.Cookie("token")
			if err != nil {
				return httperror.ErrUnauthorized
			}

			session, err := sessionService.GetSessionByToken(ctx, cookie.Value)
			if err != nil {
				return httperror.ErrUnauthorized
			}

			ctx = context.WithValue(ctx, AuthCookieKey, session)
			r = r.WithContext(ctx)

			return next(w, r)
		}
	}
}

// GetSessionFromCtx retrieves the session from the context.
func GetSessionFromCtx(ctx context.Context) (model.Session, bool) {
	session, ok := ctx.Value(AuthCookieKey).(model.Session)

	return session, ok
}
