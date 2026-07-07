package core

import (
	"context"
	"time"

	"github.com/Ember2819/vibecheck/core/checks"
	"github.com/Ember2819/vibecheck/core/model"
)

type Analyzer struct {
	Fetcher       *Fetcher
	ScoringConfig ScoringConfig
	IncludeRaw    bool
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		Fetcher:       NewFetcher(),
		ScoringConfig: DefaultScoringConfig(),
		IncludeRaw:    false,
	}
}

var allChecks = []model.Check{
	&checks.DomainCheck{},
	&checks.SourceCodeCheck{},
	&checks.ImagesCheck{},
	&checks.CopyrightCheck{},
	&checks.ContentCheck{},
	&checks.CodePatternsCheck{},
	&checks.StyleConsistencyCheck{},
	&checks.DesignSlopCheck{},
	&checks.MetadataCheck{},
	&checks.BoilerplateFingerprintCheck{},
	&checks.StructureSemanticsCheck{},
	&checks.TrustSignalsCheck{},
}

func (a *Analyzer) Analyze(ctx context.Context, rawURL string) (*model.Report, error) {
	start := time.Now()

	ac, err := a.Fetcher.Fetch(ctx, rawURL)
	if err != nil {
		return nil, err
	}

	ac.Meta.RawSignals = a.IncludeRaw

	var categoryResults []model.CategoryResult
	for _, check := range allChecks {
		result := check.Run(ac)
		if !a.IncludeRaw {
			result.RawSignals = nil
		}
		categoryResults = append(categoryResults, result)
	}

	overallScore, verdict := CalculateScore(categoryResults, a.ScoringConfig)

	meta := ac.Meta

	report := &model.Report{
		URL:          rawURL,
		FetchedAt:    start,
		OverallScore: overallScore,
		Verdict:      verdict,
		Categories:   categoryResults,
		Meta:         meta,
	}

	return report, nil
}
