package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"
)

type TokenBucketLimiter struct {
	tokens         float64
	maxTokens      float64
	refillRate     float64
	lastRefillTime time.Time
	mutex          sync.Mutex
}

func NewRateLimiter(maxTokens, refillRate float64) *TokenBucketLimiter {
	return &TokenBucketLimiter{
		tokens:         maxTokens,
		maxTokens:      maxTokens,
		refillRate:     refillRate,
		lastRefillTime: time.Now(),
	}
}

type IPRateLimiter struct {
	limiters map[string]*TokenBucketLimiter
	mutex    sync.Mutex
}

func NewIPRateLimiter() *IPRateLimiter {
	return &IPRateLimiter{
		limiters: make(map[string]*TokenBucketLimiter),
	}
}

func (i *IPRateLimiter) GetLimiter(ip string) *TokenBucketLimiter {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	limiter, exists := i.limiters[ip]
	if !exists {
		// Allow 10 requests per minute
		limiter = NewRateLimiter(10, 0.05)
		i.limiters[ip] = limiter
	}

	return limiter
}
func (r *TokenBucketLimiter) refillTokens() {
	now := time.Now()
	duration := now.Sub(r.lastRefillTime).Seconds()
	tokensToAdd := duration * r.refillRate

	r.tokens += tokensToAdd
	if r.tokens > r.maxTokens {
		r.tokens = r.maxTokens
	}
	r.lastRefillTime = now
}

func (r *TokenBucketLimiter) Allow() bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.refillTokens()

	if r.tokens >= 1 {
		r.tokens--
		return true
	}
	return false
}

var ipRateLimiter = NewIPRateLimiter()

func RateLimiter(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			writeError(w, NewHTTPError(http.StatusInternalServerError, "invalid remote address"))
			return
		}

		if !ipRateLimiter.GetLimiter(ip).Allow() {
			writeError(w, NewTooManyRequests("Please try later, Rate limit exceeded"))
			return
		}

		next.ServeHTTP(w, r)
	})
}
