package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func serve(origin, method string) *httptest.ResponseRecorder {
	handler := CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	request := httptest.NewRequest(method, "/login", nil)
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestCORSAllowsConfiguredOrigin(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000, https://brokebnb.test")
	recorder := serve("https://brokebnb.test", http.MethodGet)

	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "https://brokebnb.test" {
		t.Fatalf("expected origin to be echoed, got %q", got)
	}
	if recorder.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatal("expected credentials to be allowed")
	}
}

func TestCORSAnswersPreflightWithoutReachingHandler(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "")
	recorder := serve("http://localhost:3000", http.MethodOptions)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", recorder.Code)
	}
}

func TestCORSIgnoresUnknownOrigin(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
	recorder := serve("https://evil.test", http.MethodGet)

	if recorder.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("unknown origin must not receive CORS headers")
	}
}
