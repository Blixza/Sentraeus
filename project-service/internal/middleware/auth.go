package middleware

import (
	"context"
	"crypto/rsa"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gitlab.crja72.ru/11-go/sentraeus/shared/httperror"
)

type userIDKey struct{}

func JWTAuth(jwtPublicKey *rsa.PublicKey) func(next httperror.HandlerFunc) httperror.HandlerFunc {
	return func(next httperror.HandlerFunc) httperror.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			ctx := r.Context()

			authorization := r.Header.Get("Authorization")
			if authorization == "" {
				return httperror.ErrUnauthorized
			}

			if !strings.HasPrefix(authorization, "Bearer ") {
				return httperror.ErrUnauthorized
			}

			tokenString := strings.TrimPrefix(authorization, "Bearer ")

			token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
					return nil, httperror.ErrUnauthorized
				}

				return jwtPublicKey, nil
			},
				jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
				jwt.WithExpirationRequired(),
				jwt.WithIssuedAt(),
				jwt.WithIssuer("sentraeus"),
				jwt.WithSubject("sentraeus"),
			)
			if err != nil {
				return httperror.ErrUnauthorized
			}

			expTime, err := token.Claims.GetExpirationTime()
			if err != nil {
				return httperror.ErrUnauthorized
			}

			if expTime.Before(time.Now()) {
				return httperror.ErrUnauthorized
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				return httperror.ErrUnauthorized
			}

			userID := claims["user_id"].(string)
			id, err := uuid.Parse(userID)
			if err != nil {
				return httperror.ErrUnauthorized
			}

			ctx = context.WithValue(ctx, userIDKey{}, id)
			r = r.WithContext(ctx)

			return next(w, r)
		}
	}
}

func GetUserID(r *http.Request) uuid.UUID {
	return r.Context().Value(userIDKey{}).(uuid.UUID)
}
