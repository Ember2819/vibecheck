package core

import "github.com/Ember2819/vibecheck/core/model"

type ScoringConfig struct {
	Weights      map[string]float64
	VerdictBands []model.VerdictBand
}

func DefaultScoringConfig() ScoringConfig {
	return ScoringConfig{
		Weights: map[string]float64{
			"Aesthetic Signal":      0.25,
			"Design Cohesion":       0.15,
			"Source DNA":            0.10,
			"Framework Tell":        0.10,
			"Scaffold Signature":    0.10,
			"Copy Patterns":         0.08,
			"Page ID":               0.06,
			"Legal Footprint":       0.04,
			"Credibility Check":     0.04,
			"HTML Hygiene":          0.04,
			"Visual Tell":           0.03,
			"Domain Profile":        0.01,
		},
		VerdictBands: model.DefaultVerdictBands,
	}
}

func CalculateScore(results []model.CategoryResult, config ScoringConfig) (int, string) {
	var totalWeight float64
	var weightedSum float64
	maxScore := 0

	for _, r := range results {
		w, ok := config.Weights[r.Name]
		if !ok {
			w = r.Weight
		}
		weightedSum += float64(r.Score) * w
		totalWeight += w
		if r.Score > maxScore {
			maxScore = r.Score
		}
	}

	if totalWeight == 0 {
		return 0, "Insufficient Data"
	}

	overall := int(weightedSum / totalWeight)

	if maxScore > 50 {
		overall = int(float64(overall)*0.4 + float64(maxScore)*0.6)
	}

	if overall < 0 {
		overall = 0
	}
	if overall > 100 {
		overall = 100
	}

	verdict := model.DetermineVerdict(overall, config.VerdictBands)
	return overall, verdict
}
