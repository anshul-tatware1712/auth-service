package middleware

import (
	"context"
	"net/http"

	"auth-service/dto"
	"auth-service/utils"
)

type requestContextKey[T any] struct{}

func AuthRequestValidator(next HandlerFunc) HandlerFunc {
	return RequestValidator[dto.AuthRequest](next)
}

func RegisterRequestValidator(next HandlerFunc) HandlerFunc {
	return RequestValidator[dto.RegisterRequest](next)
}

func RequestValidator[T any](next HandlerFunc) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		req := new(T)
		if err := utils.ReadJsonRequest(r, req); err != nil {
			return NewHTTPError(http.StatusBadRequest, "invalid request body")
		}
		if err := utils.Validator.Struct(req); err != nil {
			return NewHTTPError(http.StatusBadRequest, err.Error())
		}
		ctx := context.WithValue(r.Context(), requestContextKey[T]{}, req)
		return next(w, r.WithContext(ctx))
	}
}

func ValidatedAuthRequest(r *http.Request) *dto.AuthRequest {
	req, _ := ValidatedRequest[dto.AuthRequest](r)
	return req
}

func ValidatedRegisterRequest(r *http.Request) *dto.RegisterRequest {
	req, _ := ValidatedRequest[dto.RegisterRequest](r)
	return req
}

func ValidatedRequest[T any](r *http.Request) (*T, bool) {
	req, ok := r.Context().Value(requestContextKey[T]{}).(*T)
	return req, ok
}
