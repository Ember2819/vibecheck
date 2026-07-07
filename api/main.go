package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Ember2819/vibecheck/core"
)

type Config struct {
	Port       string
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
		DatabaseURL: getEnv("DATABASE_URL", ""),
	}

	auth := NewAuthManager()

	s := &Server{
		analyzer:    core.NewAnalyzer(),
		auth:        auth,
		rateLimiter: NewRateLimiter(),
		config:      cfg,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/v1/keys", s.handleCreateKey)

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

	corsHandler := s.corsMiddleware(mux)
	handler := s.rateLimitMiddleware(corsHandler)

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

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey := extractAPIKey(r)

		if apiKey == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing API key"})
			return
		}

		if _, valid := s.auth.ValidateKey(apiKey); !valid {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid API key"})
			return
		}

		next(w, r)
	}
}
