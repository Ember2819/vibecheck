package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Ember2819/vibecheck/core/model"
)

type AnalyzeRequest struct {
	URL string `json:"url"`
}

type AnalyzeResponse struct {
	Report *model.Report `json:"report,omitempty"`
	Error  string        `json:"error,omitempty"`
}

func (s *Server) handleAnalyzePOST(w http.ResponseWriter, r *http.Request) {
	var req AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, AnalyzeResponse{Error: "invalid JSON body"})
		return
	}

	if req.URL == "" {
		writeJSON(w, http.StatusBadRequest, AnalyzeResponse{Error: "url is required"})
		return
	}

	report, err := s.runAnalysis(r, req.URL)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, AnalyzeResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, AnalyzeResponse{Report: report})
}

func (s *Server) handleAnalyzeGET(w http.ResponseWriter, r *http.Request) {
	targetURL := r.URL.Query().Get("url")
	if targetURL == "" {
		writeJSON(w, http.StatusBadRequest, AnalyzeResponse{Error: "url query parameter is required"})
		return
	}

	report, err := s.runAnalysis(r, targetURL)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, AnalyzeResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, AnalyzeResponse{Report: report})
}

func (s *Server) runAnalysis(r *http.Request, targetURL string) (*model.Report, error) {
	parsed, err := url.Parse(targetURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, errInvalidURL
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	s.analyzer.IncludeRaw = s.shouldIncludeRaw(r)
	report, err := s.analyzer.Analyze(ctx, targetURL)
	if err != nil {
		return nil, err
	}

	if !s.shouldIncludeRaw(r) {
		for i := range report.Categories {
			report.Categories[i].RawSignals = nil
		}
	}

	return report, nil
}

func (s *Server) shouldIncludeRaw(r *http.Request) bool {
	includeRaw := r.Header.Get("X-Include-Raw")
	if includeRaw == "" {
		includeRaw = r.URL.Query().Get("raw_signals")
	}
	return strings.EqualFold(includeRaw, "true")
}

func (s *Server) handleCreateKey(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	key, err := s.auth.GenerateKey()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate key"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"api_key": key,
		"tier":    "free",
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

var errInvalidURL = &jsonError{message: "invalid URL"}

type jsonError struct {
	message string
}

func (e *jsonError) Error() string {
	return e.message
}
