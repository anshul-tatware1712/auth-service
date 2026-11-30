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
	limiters   map[string]*TokenBucketLimiter
	maxTokens  float64
	refillRate float64
	mutex      sync.Mutex
}

func NewIPRateLimiter(maxTokens, refillRate float64) *IPRateLimiter {
	return &IPRateLimiter{
		limiters:   make(map[string]*TokenBucketLimiter),
		maxTokens:  maxTokens,
		refillRate: refillRate,
	}
}

func (i *IPRateLimiter) GetLimiter(ip string) *TokenBucketLimiter {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	limiter, exists := i.limiters[ip]
	if !exists {
		limiter = NewRateLimiter(i.maxTokens, i.refillRate)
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

var (
	generalLimiter = NewIPRateLimiter(120, 2)
	authLimiter    = NewIPRateLimiter(10, 0.2)
)

func RateLimiter(next http.Handler) http.Handler {
	return limitByIP(generalLimiter, next)
}

func AuthRateLimiter(next http.Handler) http.Handler {
	return limitByIP(authLimiter, next)
}

func limitByIP(limiter *IPRateLimiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			writeError(w, NewHTTPError(http.StatusInternalServerError, "invalid remote address"))
			return
		}

		if !limiter.GetLimiter(ip).Allow() {
			writeError(w, NewTooManyRequests("Please try later, Rate limit exceeded"))
			return
		}

		next.ServeHTTP(w, r)
	})
}
