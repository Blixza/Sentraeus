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

// JWTAuth is a middleware that extracts the user ID from the JWT token and injects it into the request context.
func JWTAuth(jwtPublicKey *rsa.PublicKey) func(next httperror.HandlerFunc) httperror.HandlerFunc {
	return func(next httperror.HandlerFunc) httperror.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) error {
			ctx := r.Context()

			tokenString, ok := getTokenString(r)
			if !ok {
				return httperror.ErrUnauthorized
			}

			token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
					return nil, httperror.ErrUnauthorized
				}

				return jwtPublicKey, nil
			},
				jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
				jwt.WithIssuedAt(),
				jwt.WithIssuer("sentraeus"),
			)
			if err != nil {
				return httperror.ErrUnauthorized
			}

			sub, err := token.Claims.GetSubject()
			if err != nil {
				return httperror.ErrUnauthorized
			}

			if sub == "sentraeus" {
				expTime, err := token.Claims.GetExpirationTime()
				if err != nil {
					return httperror.ErrUnauthorized
				}

				if expTime.Before(time.Now()) {
					return httperror.ErrUnauthorized
				}

			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				return httperror.ErrUnauthorized
			}

			userID, ok := claims["user_id"].(string)
			if !ok {
				return httperror.ErrUnauthorized
			}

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

func getTokenString(r *http.Request) (string, bool) {
	authorization := r.Header.Get("Authorization")
	if authorization == "" {
		return "", false
	}

	if !strings.HasPrefix(authorization, "Bearer ") {
		return "", false
	}

	return strings.TrimPrefix(authorization, "Bearer "), true
}

// GetUserID returns the user ID from the request context.
func GetUserID(r *http.Request) uuid.UUID {
	id, ok := r.Context().Value(userIDKey{}).(uuid.UUID)
	if !ok {
		return uuid.Nil
	}

	return id
}
