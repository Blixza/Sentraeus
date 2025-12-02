package middleware

import (
	"context"
	"net/http"

	"gitlab.crja72.ru/11-go/sentraeus/internal/model"
	"gitlab.crja72.ru/11-go/sentraeus/internal/service"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httperror"
)

type authCookieKey string

const (
	AuthCookieKey authCookieKey = "token"
)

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

func GetSessionFromCtx(ctx context.Context) (model.Session, bool) {
	session, ok := ctx.Value(AuthCookieKey).(model.Session)

	return session, ok
}
