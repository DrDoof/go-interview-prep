package solutions

import (
	"net/http"
	"sync"
	"time"
)

// TokenBucketLimiter implements per-IP rate limiting.
type TokenBucketLimiter struct {
	mu       sync.Mutex
	buckets  map[string]*tokenBucket
	rate     int
	interval time.Duration
}

type tokenBucket struct {
	tokens   int
	lastFill time.Time
}

func NewTokenBucketLimiter(rate int, interval time.Duration) *TokenBucketLimiter {
	return &TokenBucketLimiter{
		buckets:  make(map[string]*tokenBucket),
		rate:     rate,
		interval: interval,
	}
}

func (l *TokenBucketLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.buckets[key]
	now := time.Now()
	if !ok {
		l.buckets[key] = &tokenBucket{tokens: l.rate - 1, lastFill: now}
		return true
	}
	elapsed := now.Sub(b.lastFill)
	refill := int(elapsed/l.interval) * l.rate
	if refill > 0 {
		b.tokens = min(b.tokens+refill, l.rate)
		b.lastFill = now
	}
	if b.tokens > 0 {
		b.tokens--
		return true
	}
	return false
}

func (l *TokenBucketLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.Allow(r.RemoteAddr) {
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
