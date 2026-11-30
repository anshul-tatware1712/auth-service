package controller

import (
	"auth-service/middleware"
	"auth-service/utils"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

func requestID(r *http.Request, name string) (int, error) {
	id, err := strconv.Atoi(chi.URLParam(r, name))
	if err != nil || id <= 0 {
		return 0, middleware.NewHTTPError(http.StatusBadRequest, "invalid "+name)
	}
	return id, nil
}

func requestName(r *http.Request) (string, error) {
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if name == "" {
		return "", middleware.NewHTTPError(http.StatusBadRequest, "name is required")
	}
	return name, nil
}

func validatedRequest[T any](r *http.Request) (*T, error) {
	request, ok := middleware.ValidatedRequest[T](r)
	if !ok {
		return nil, errors.New("request validation middleware is missing")
	}
	return request, nil
}

func respond(w http.ResponseWriter, data any, err error) error {
	if err != nil {
		return err
	}
	return utils.WriteJsonToSuccessResponse(w, data)
}

func respondEmpty(w http.ResponseWriter, err error) error {
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
