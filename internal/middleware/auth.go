package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	"gitlab.crja72.ru/11-go/sentraeus/internal/httperror"
	"gitlab.crja72.ru/11-go/sentraeus/internal/model"
	"gitlab.crja72.ru/11-go/sentraeus/internal/service"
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

			hashedToken := sha256.Sum256([]byte(cookie.Value))
			hexToken := hex.EncodeToString(hashedToken[:])

			session, err := sessionService.GetSessionByToken(ctx, hexToken)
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
