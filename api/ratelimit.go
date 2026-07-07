package main

import (
	"net/http"
	"sync"
	"time"
)

type RateLimiter struct {
	mu       sync.Mutex
	buckets  map[string]*tokenBucket
}

type tokenBucket struct {
	tokens     float64
	lastRefill time.Time
	maxTokens  float64
	refillRate float64
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string]*tokenBucket),
	}
}

func (rl *RateLimiter) Allow(key string, ratePerSecond float64) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	bucket, exists := rl.buckets[key]
	if !exists {
		bucket = &tokenBucket{
			tokens:     ratePerSecond,
			maxTokens:  ratePerSecond,
			refillRate: ratePerSecond,
			lastRefill: time.Now(),
		}
		rl.buckets[key] = bucket
	}

	now := time.Now()
	elapsed := now.Sub(bucket.lastRefill).Seconds()
	bucket.tokens = min(bucket.maxTokens, bucket.tokens+elapsed*bucket.refillRate)
	bucket.lastRefill = now

	if bucket.tokens >= 1 {
		bucket.tokens--
		return true
	}

	return false
}

func (s *Server) rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("Authorization")
		if apiKey == "" {
			apiKey = r.URL.Query().Get("api_key")
		}
		if apiKey == "" {
			next.ServeHTTP(w, r)
			return
		}

		tier, _ := s.auth.ValidateKey(apiKey)
		limits := tierLimits[tier]
		rateKey := "rl:" + apiKey

		if !s.rateLimiter.Allow(rateKey, limits.RatePerSecond) {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{
				"error": "rate limit exceeded. Try again shortly.",
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}
