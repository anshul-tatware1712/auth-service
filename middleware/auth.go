package middleware

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"auth-service/utils"

	"github.com/go-chi/chi/v5"
)

type authenticatedUserIDKey struct{}
type authenticatedRoleKey struct{}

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
		ctx = context.WithValue(ctx, authenticatedRoleKey{}, claims.Role)
		return next(w, r.WithContext(ctx))
	}
}

func AuthenticatedUserID(r *http.Request) (int, bool) {
	userID, ok := r.Context().Value(authenticatedUserIDKey{}).(int)
	return userID, ok
}

func AuthenticatedRole(r *http.Request) (string, bool) {
	role, ok := r.Context().Value(authenticatedRoleKey{}).(string)
	return role, ok
}

type PermissionChecker interface {
	HasPermission(roleName, permissionName string) (bool, error)
}

func RequirePermission(checker PermissionChecker, permissionName string, next HandlerFunc) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		role, ok := AuthenticatedRole(r)
		if !ok {
			return NewHTTPError(http.StatusUnauthorized, "unauthorized")
		}
		hasPermission, err := checker.HasPermission(role, permissionName)
		if err != nil {
			return err
		}
		if !hasPermission {
			return NewHTTPError(http.StatusForbidden, "forbidden")
		}
		return next(w, r)
	}
}

func RequireRole(roleName string, next HandlerFunc) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		role, ok := AuthenticatedRole(r)
		if !ok {
			return NewHTTPError(http.StatusUnauthorized, "unauthorized")
		}
		if role != roleName {
			return NewHTTPError(http.StatusForbidden, "forbidden")
		}
		return next(w, r)
	}
}

func RequireSelfOrPermission(checker PermissionChecker, permissionName, paramName string, next HandlerFunc) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		userID, ok := AuthenticatedUserID(r)
		if !ok {
			return NewHTTPError(http.StatusUnauthorized, "unauthorized")
		}
		targetID, err := strconv.Atoi(chi.URLParam(r, paramName))
		if err != nil || targetID <= 0 {
			return NewHTTPError(http.StatusBadRequest, "invalid "+paramName)
		}
		if userID == targetID {
			return next(w, r)
		}
		return RequirePermission(checker, permissionName, next)(w, r)
	}
}

