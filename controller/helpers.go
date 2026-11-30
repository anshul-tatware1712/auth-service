package controller

import (
	"auth-service/middleware"
	"auth-service/utils"
	"database/sql"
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

func readRequest(r *http.Request, request any) error {
	if err := utils.ReadJsonRequest(r, request); err != nil {
		return middleware.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := utils.Validator.Struct(request); err != nil {
		return middleware.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return nil
}

func respond(w http.ResponseWriter, data any, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return middleware.NewHTTPError(http.StatusNotFound, "not found")
	}
	if err != nil {
		return err
	}
	return utils.WriteJsonToSuccessResponse(w, data)
}

func respondEmpty(w http.ResponseWriter, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return middleware.NewHTTPError(http.StatusNotFound, "not found")
	}
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
