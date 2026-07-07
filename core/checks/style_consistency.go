package checks

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Ember2819/vibecheck/core/model"
)

type StyleConsistencyCheck struct{}

func (c *StyleConsistencyCheck) Name() string {
	return "Design Cohesion"
}

func (c *StyleConsistencyCheck) Weight() float64 {
	return 0.12
}

var fontStackPattern = regexp.MustCompile(`font-family\s*:\s*['"]?([^;'"]+)`)

var colorPattern = regexp.MustCompile(`(?:color|background-color|background|border-color|outline-color)\s*:\s*(#[0-9a-fA-F]{3,8}|rgba?\([^)]+\)|hsla?\([^)]+\))`)

var borderRadiusPattern = regexp.MustCompile(`border-radius\s*:\s*(\d+px|\d+%|0)`)

var spacingPattern = regexp.MustCompile(`(?:margin|padding)\s*:\s*(\d+px)`)

func (c *StyleConsistencyCheck) Run(ctx *model.AnalysisContext) model.CategoryResult {
	return c.analyze(ctx)
}

func (c *StyleConsistencyCheck) analyze(ctx *model.AnalysisContext) model.CategoryResult {
	res := model.CategoryResult{
		Name:       c.Name(),
		Weight:     c.Weight(),
		Score:      0,
		RawSignals: make(map[string]any),
	}

	html := ctx.HTML

	fontCount := len(ctx.FontFamilies)
	htmlFonts := fontStackPattern.FindAllString(html, -1)
	fontCount += len(htmlFonts)
	res.RawSignals["font_family_count"] = fontCount

	if fontCount > 2 {
		res.Score += 25
		res.Findings = append(res.Findings,
			fmt.Sprintf("Multiple font families detected (%d) — inconsistent typography", fontCount))
	} else if fontCount == 0 {
		res.Score += 5
	}

	colors := colorPattern.FindAllString(html, -1)
	uniqueColors := make(map[string]bool)
	for _, cMatch := range colors {
		parts := strings.SplitN(cMatch, ":", 2)
		if len(parts) == 2 {
			v := strings.TrimSpace(parts[1])
			uniqueColors[v] = true
		}
	}
	res.RawSignals["unique_colors"] = len(uniqueColors)
	if len(uniqueColors) > 12 {
		res.Score += 25
		res.Findings = append(res.Findings,
			fmt.Sprintf("Highly inconsistent color scheme (%d distinct colors)", len(uniqueColors)))
	} else if len(uniqueColors) > 8 {
		res.Score += 15
		res.Findings = append(res.Findings,
			fmt.Sprintf("Moderately inconsistent color palette (%d distinct colors)", len(uniqueColors)))
	}

	borderRadii := borderRadiusPattern.FindAllString(html, -1)
	uniqueRadii := make(map[string]bool)
	for _, br := range borderRadii {
		parts := strings.SplitN(br, ":", 2)
		if len(parts) == 2 {
			v := strings.TrimSpace(parts[1])
			uniqueRadii[v] = true
		}
	}
	res.RawSignals["unique_border_radii"] = len(uniqueRadii)
	if len(uniqueRadii) > 4 {
		res.Score += 20
		res.Findings = append(res.Findings,
			fmt.Sprintf("Inconsistent border-radius usage (%d different values)", len(uniqueRadii)))
	}

	spacings := spacingPattern.FindAllString(html, -1)
	uniqueSpacings := make(map[string]bool)
	for _, sp := range spacings {
		parts := strings.SplitN(sp, ":", 2)
		if len(parts) == 2 {
			v := strings.TrimSpace(parts[1])
			uniqueSpacings[v] = true
		}
	}
	res.RawSignals["unique_spacing_values"] = len(uniqueSpacings)
	if len(uniqueSpacings) > 10 {
		res.Score += 15
		res.Findings = append(res.Findings,
			fmt.Sprintf("Inconsistent spacing scale (%d distinct margin/padding values)", len(uniqueSpacings)))
	}

	if res.Score >= 50 {
		res.Findings = append(res.Findings,
			"Overall style consistency is poor — suggests assembled rather than designed")
	} else if res.Score > 20 {
		res.Findings = append(res.Findings,
			"Some style inconsistencies detected")
	} else {
		res.Score = 5
		res.Findings = append(res.Findings,
			"Style appears consistent and intentional")
	}

	res.Score = min(100, res.Score)
	return res
}
