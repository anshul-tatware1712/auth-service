package middleware

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
)

var ErrInvalidCredentials = errors.New("invalid email or password")

type HTTPError struct {
	Status  int
	Message string
}

type HandlerFunc func(http.ResponseWriter, *http.Request) error

func (e *HTTPError) Error() string {
	return e.Message
}

func NewHTTPError(status int, message string) error {
	return &HTTPError{Status: status, Message: message}
}
func NewTooManyRequests(message string) error {
	return &HTTPError{Status: http.StatusTooManyRequests, Message: message}
}

func ErrorHandler(next HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := next(w, r); err != nil {
			writeError(w, err)
		}
	}
}

func RecoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("Recovered from panic: %v", recovered)
				writeError(w, fmt.Errorf("handler panic"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "internal server error"

	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		status = httpErr.Status
		message = httpErr.Message
	} else if errors.Is(err, sql.ErrNoRows) {
		status = http.StatusNotFound
		message = "not found"
	} else if errors.Is(err, ErrInvalidCredentials) {
		status = http.StatusUnauthorized
		message = err.Error()
	} else {
		log.Printf("Request failed: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error":  message,
		"status": status,
	})
}
