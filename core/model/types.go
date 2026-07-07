package model

import "time"

type Report struct {
	URL          string           `json:"url"`
	FetchedAt    time.Time        `json:"fetched_at"`
	OverallScore int              `json:"overall_score"`
	Verdict      string           `json:"verdict"`
	Categories   []CategoryResult `json:"categories"`
	Meta         AnalysisMeta     `json:"meta"`
}

type CategoryResult struct {
	Name       string            `json:"name"`
	Score      int               `json:"score"`
	Weight     float64           `json:"weight"`
	Findings   []string          `json:"findings"`
	RawSignals map[string]any    `json:"raw_signals,omitempty"`
}

type AnalysisMeta struct {
	FetchDurationMs int              `json:"fetch_duration_ms"`
	RenderMode      string           `json:"render_mode"`
	Errors          []string         `json:"errors,omitempty"`
	Warnings        []string         `json:"warnings,omitempty"`
	RawSignals      bool             `json:"raw_signals"`
}

type AnalysisContext struct {
	URL        string
	HTML       string
	BodyText   string
	PageTitle  string
	StatusCode int
	Headers    map[string]string
	Meta       AnalysisMeta

	ConsoleErrors []string
	DomMetrics   *DOMMetrics

	StylesheetURLs []string
	ScriptURLs     []string
	ImageURLs      []string
	FontFamilies   []string

	MetaTags     map[string]string
	Links        []string
	GeneratorTag string

	WhoisInfo *WhoisData
}

type DOMMetrics struct {
	TotalElements    int
	SemanticElements int
	HeadingCount     map[int]int
	DivCount         int
	ButtonCount      int
	InputCount       int
	LinkCount        int
	ImageCount       int
	FormCount        int
	IframeCount      int
}

type WhoisData struct {
	Domain        string
	CreatedDate   string
	Registrar     string
	PrivacyProtect bool
}

type VerdictBand struct {
	Max   int
	Label string
}

var DefaultVerdictBands = []VerdictBand{
	{Max: 34, Label: "Likely Human"},
	{Max: 64, Label: "Mixed Signals"},
	{Max: 100, Label: "Likely AI-Generated"},
}

func DetermineVerdict(score int, bands []VerdictBand) string {
	for _, b := range bands {
		if score <= b.Max {
			return b.Label
		}
	}
	return bands[len(bands)-1].Label
}

type Check interface {
	Name() string
	Weight() float64
	Run(ctx *AnalysisContext) CategoryResult
}
