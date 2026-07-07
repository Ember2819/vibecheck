package main

import (
	"context"
	"embed"
	"encoding/json"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Ember2819/vibecheck/core"
)

//go:embed templates/index.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

type PageData struct {
	Result *ResultData
	Error  string
	URL    string
}

type ResultData struct {
	URL          string
	OverallScore int
	Verdict      string
	Categories   []CategoryDisplay
}

type CategoryDisplay struct {
	Name     string
	Score    int
	Findings []string
}

func verdictClass(verdict string) string {
	switch verdict {
	case "Likely Human":
		return "human"
	case "Mixed Signals":
		return "mixed"
	case "Likely AI-Generated":
		return "ai"
	default:
		return "unknown"
	}
}

func scoreColor(score int) string {
	switch {
	case score <= 33:
		return "#2e7d32"
	case score <= 66:
		return "#e65100"
	default:
		return "#c62828"
	}
}

func main() {
	analyzer := core.NewAnalyzer()

	port := getEnv("PORT", "3000")

	funcMap := template.FuncMap{
		"verdictClass": verdictClass,
		"scoreColor":   scoreColor,
	}

	tmpl := template.Must(template.New("index.html").Funcs(funcMap).ParseFS(templateFS, "templates/index.html"))

	staticSub, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatalf("static fs: %v", err)
	}

	mux := http.NewServeMux()

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		tmpl.Execute(w, nil)
	})

	mux.HandleFunc("/analyze", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost && r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		targetURL := r.URL.Query().Get("url")
		if r.Method == http.MethodPost {
			targetURL = r.FormValue("url")
		}

		if targetURL == "" {
			tmpl.Execute(w, PageData{Error: "Please enter a URL"})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		report, err := analyzer.Analyze(ctx, targetURL)
		if err != nil {
			tmpl.Execute(w, PageData{
				URL:   targetURL,
				Error: "Analysis failed: " + err.Error(),
			})
			return
		}

		categories := make([]CategoryDisplay, len(report.Categories))
		for i, cat := range report.Categories {
			categories[i] = CategoryDisplay{
				Name:     cat.Name,
				Score:    cat.Score,
				Findings: cat.Findings,
			}
		}

		data := PageData{
			Result: &ResultData{
				URL:          report.URL,
				OverallScore: report.OverallScore,
				Verdict:      report.Verdict,
				Categories:   categories,
			},
		}

		if strings.Contains(r.Header.Get("Accept"), "application/json") || r.URL.Query().Get("format") == "json" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(data)
			return
		}

		tmpl.Execute(w, data)
	})

	log.Printf("Web server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
