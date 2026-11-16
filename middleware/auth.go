package middleware

import (
	"context"
	"net/http"
	"strings"

	"auth-service/utils"
)

type authenticatedUserIDKey struct{}

func AuthenticationMiddleware(secret []byte, next HandlerFunc) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		authorization := strings.TrimSpace(r.Header.Get("Authorization"))
		scheme, tokenString, ok := strings.Cut(authorization, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(tokenString) == "" {
			return NewHTTPError(http.StatusUnauthorized, "unauthorized")
		}

		claims, err := utils.ParseAccessToken(strings.TrimSpace(tokenString), secret)
		if err != nil {
			return NewHTTPError(http.StatusUnauthorized, "unauthorized")
		}

		ctx := context.WithValue(r.Context(), authenticatedUserIDKey{}, claims.UserID)
		return next(w, r.WithContext(ctx))
	}
}

func AuthenticatedUserID(r *http.Request) (int, bool) {
	userID, ok := r.Context().Value(authenticatedUserIDKey{}).(int)
	return userID, ok
}
