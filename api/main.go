package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Ember2819/vibecheck/core"
)

type Config struct {
	Port       string
	StripeKey  string
	DatabaseURL string
}

type Server struct {
	analyzer    *core.Analyzer
	auth        *AuthManager
	rateLimiter *RateLimiter
	config      Config
}

func main() {
	cfg := Config{
		Port:        getEnv("PORT", "8080"),
		StripeKey:   getEnv("STRIPE_KEY", ""),
		DatabaseURL: getEnv("DATABASE_URL", ""),
	}

	auth := NewAuthManager()
	auth.apiKeys["vc_dev_free"] = APIKeyEntry{Key: "vc_dev_free", Tier: TierFree, Active: true, CreatedAt: time.Now()}
	auth.apiKeys["vc_dev_pro"] = APIKeyEntry{Key: "vc_dev_pro", Tier: TierPro, Active: true, CreatedAt: time.Now()}

	s := &Server{
		analyzer:    core.NewAnalyzer(),
		auth:        auth,
		rateLimiter: NewRateLimiter(),
		config:      cfg,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/v1/analyze", s.authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			s.handleAnalyzePOST(w, r)
		case http.MethodGet:
			s.handleAnalyzeGET(w, r)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	}))
	mux.HandleFunc("/health", s.handleHealth)

	handler := s.rateLimitMiddleware(mux)

	log.Printf("API server starting on port %s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, handler); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func extractAPIKey(r *http.Request) string {
	key := r.Header.Get("Authorization")
	if key == "" {
		return r.URL.Query().Get("api_key")
	}
	if len(key) > 7 && key[:7] == "Bearer " {
		return key[7:]
	}
	return key
}

func (s *Server) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey := extractAPIKey(r)

		if apiKey == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing API key"})
			return
		}

		if tier, valid := s.auth.ValidateKey(apiKey); !valid {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid API key"})
			return
		} else {
			limits := tierLimits[tier]
			if !limits.IncludeRawSignals {
				r.Header.Set("X-Include-Raw", "false")
			}
		}

		next(w, r)
	}
}
