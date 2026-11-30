package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func statusAfter(limiter *IPRateLimiter, requests int) int {
	handler := limitByIP(limiter, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	status := http.StatusOK
	for i := 0; i < requests; i++ {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.RemoteAddr = "203.0.113.7:4321"
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		status = recorder.Code
	}
	return status
}

func TestLimitByIPAllowsTheConfiguredBurst(t *testing.T) {
	if got := statusAfter(NewIPRateLimiter(3, 0), 3); got != http.StatusOK {
		t.Fatalf("expected the third request to pass, got %d", got)
	}
}

func TestLimitByIPRejectsBeyondTheBurst(t *testing.T) {
	if got := statusAfter(NewIPRateLimiter(3, 0), 4); got != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after the burst, got %d", got)
	}
}

func TestGeneralLimiterIsMoreGenerousThanTheAuthLimiter(t *testing.T) {
	if generalLimiter.maxTokens <= authLimiter.maxTokens {
		t.Fatal("general traffic must have a larger budget than login attempts")
	}
}
