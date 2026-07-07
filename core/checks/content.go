package checks

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	"github.com/Ember2819/vibecheck/core/model"
)

type ContentCheck struct{}

func (c *ContentCheck) Name() string {
	return "Copy Patterns"
}

func (c *ContentCheck) Weight() float64 {
	return 0.10
}

var placeholderKeywords = []string{
	"lorem ipsum", "your text here", "coming soon", "sample content",
	"company name", "john doe", "example@email.com", "your company",
	"your brand", "your business", "your website", "your slogan",
	"call to action", "subscribe now", "get started today",
}

var aiHedgingPhrases = []string{
	"it's important to note", "in today's fast-paced world",
	"delve into", "unlock the power of", "seamlessly",
	"elevate your", "game-changing", "in conclusion",
	"in the ever-evolving", "revolutionize your", "empower your",
	"cutting-edge", "best-in-class", "state-of-the-art",
	"transform your", "redefine your", "supercharge your",
	"harness the power", "unlock the potential", "drive results",
	"accelerate growth", "maximize efficiency", "streamline workflow",
	"robust solution", "scalable platform", "innovative approach",
}

var gerundOpeners = regexp.MustCompile(`(?m)^\s*(Discovering|Exploring|Unlocking|Transforming|Revolutionizing|Empowering|Driving|Leveraging|Harnessing|Accelerating|Maximizing|Streamlining)\b`)

func (c *ContentCheck) Run(ctx *model.AnalysisContext) model.CategoryResult {
	res := model.CategoryResult{
		Name:       c.Name(),
		Weight:     c.Weight(),
		Score:      0,
		RawSignals: make(map[string]any),
	}

	body := ctx.BodyText
	if len(body) < 50 {
		res.Score = 40
		res.Findings = append(res.Findings,
			"Very little visible text content on the page (under 50 characters)")
		res.RawSignals["body_length"] = len(body)
		return res
	}

	placeholderCount := 0
	lower := strings.ToLower(body)
	for _, kw := range placeholderKeywords {
		if strings.Contains(lower, kw) {
			placeholderCount++
		}
	}
	res.RawSignals["placeholder_keyword_hits"] = placeholderCount

	if placeholderCount > 2 {
		res.Score = 70
		res.Findings = append(res.Findings,
			fmt.Sprintf("Found %d placeholder text instances — content appears unedited", placeholderCount))
	} else if placeholderCount > 0 {
		res.Score = 30
		res.Findings = append(res.Findings,
			fmt.Sprintf("Found %d placeholder text instance(s) (e.g., 'lorem ipsum', 'your text here')", placeholderCount))
	}

	hedgeCount := 0
	for _, phrase := range aiHedgingPhrases {
		if strings.Contains(lower, phrase) {
			hedgeCount++
		}
	}
	res.RawSignals["ai_hedging_phrase_hits"] = hedgeCount

	if hedgeCount > 3 {
		res.Score = max(res.Score, 65)
		res.Findings = append(res.Findings,
			fmt.Sprintf("Found %d AI-typical hedging/marketing phrases (e.g., 'seamlessly', 'game-changing')", hedgeCount))
	} else if hedgeCount > 1 {
		res.Score = max(res.Score, 35)
		res.Findings = append(res.Findings,
			fmt.Sprintf("Found %d AI-typical marketing phrases in body copy", hedgeCount))
	}

	emdashCount := strings.Count(body, "\u2014") + strings.Count(body, "&mdash;")
	res.RawSignals["emdash_count"] = emdashCount
	sentenceCount := strings.Count(body, ".") + strings.Count(body, "!") + strings.Count(body, "?")
	if sentenceCount > 0 {
		emdashRatio := float64(emdashCount) / float64(sentenceCount)
		res.RawSignals["emdash_per_sentence"] = emdashRatio
		if emdashRatio > 0.15 && emdashCount > 3 {
			res.Score = min(100, res.Score+20)
			res.Findings = append(res.Findings,
				fmt.Sprintf("Excessive em-dash usage (%.0f per sentence) — common in AI-generated prose", emdashRatio*100))
		}
	}

	gerundMatches := gerundOpeners.FindAllString(body, -1)
	res.RawSignals["gerund_openers"] = len(gerundMatches)
	if len(gerundMatches) > 2 {
		res.Score = min(100, res.Score+20)
		res.Findings = append(res.Findings,
			"Multiple paragraphs start with gerunds ('Discovering...', 'Exploring...') — repetitive AI structure")
	}

	paraLens := c.paragraphLengths(body)
	if len(paraLens) > 3 {
		mean, stddev := meanStddev(paraLens)
		res.RawSignals["paragraph_length_mean"] = mean
		res.RawSignals["paragraph_length_stddev"] = stddev
		if stddev < mean*0.3 && mean > 50 {
			res.Score = min(100, res.Score+15)
			res.Findings = append(res.Findings,
				"Suspiciously uniform paragraph lengths (low burstiness) — characteristic of AI text generation")
		}
	}

	if res.Score == 0 {
		res.Findings = append(res.Findings,
			"No obvious placeholder or AI-generated content patterns detected")
	} else if res.Score < 35 {
		res.Findings = append(res.Findings,
			"Some minor content patterns but no strong AI signals")
	}

	return res
}

func (c *ContentCheck) paragraphLengths(text string) []float64 {
	paras := strings.Split(text, "\n")
	var lengths []float64
	for _, p := range paras {
		p = strings.TrimSpace(p)
		if len(p) > 20 {
			lengths = append(lengths, float64(len(p)))
		}
	}
	return lengths
}

func meanStddev(vals []float64) (float64, float64) {
	if len(vals) == 0 {
		return 0, 0
	}
	var sum float64
	for _, v := range vals {
		sum += v
	}
	mean := sum / float64(len(vals))
	var variance float64
	for _, v := range vals {
		d := v - mean
		variance += d * d
	}
	variance /= float64(len(vals))
	return mean, math.Sqrt(variance)
}
