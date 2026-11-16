package middleware

import (
	"context"
	"net/http"

	"auth-service/dto"
	"auth-service/utils"
)

type authRequestContextKey struct{}

func AuthRequestValidator(next HandlerFunc) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		req := &dto.AuthRequest{}
		if err := utils.ReadJsonRequest(r, req); err != nil {
			return NewHTTPError(http.StatusBadRequest, "invalid request body")
		}
		if err := utils.Validator.Struct(req); err != nil {
			return NewHTTPError(http.StatusBadRequest, err.Error())
		}
		ctx := context.WithValue(r.Context(), authRequestContextKey{}, req)
		return next(w, r.WithContext(ctx))
	}
}

func ValidatedAuthRequest(r *http.Request) *dto.AuthRequest {
	req, _ := r.Context().Value(authRequestContextKey{}).(*dto.AuthRequest)
	return req
}
