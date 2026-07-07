package checks

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Ember2819/vibecheck/core/model"
)

type StructureSemanticsCheck struct{}

func (c *StructureSemanticsCheck) Name() string {
	return "HTML Hygiene"
}

func (c *StructureSemanticsCheck) Weight() float64 {
	return 0.04
}

func (c *StructureSemanticsCheck) Run(ctx *model.AnalysisContext) model.CategoryResult {
	res := model.CategoryResult{
		Name:       c.Name(),
		Weight:     c.Weight(),
		Score:      0,
		RawSignals: make(map[string]any),
	}

	dm := ctx.DomMetrics
	if dm == nil {
		res.Findings = append(res.Findings, "No DOM metrics available")
		return res
	}

	res.RawSignals["total_elements"] = dm.TotalElements
	res.RawSignals["semantic_elements"] = dm.SemanticElements
	res.RawSignals["div_count"] = dm.DivCount
	res.RawSignals["heading_structure"] = dm.HeadingCount

	if dm.TotalElements > 0 {
		semanticRatio := float64(dm.SemanticElements) / float64(dm.TotalElements)
		divRatio := float64(dm.DivCount) / float64(dm.TotalElements)
		res.RawSignals["semantic_ratio"] = semanticRatio
		res.RawSignals["div_ratio"] = divRatio

		if semanticRatio < 0.02 && divRatio > 0.3 {
			res.Score += 30
			res.Findings = append(res.Findings,
				"Nearly all structure uses <div> tags — no semantic landmarks (<header>, <nav>, <main>, <footer>)")
		} else if semanticRatio < 0.05 {
			res.Score += 15
			res.Findings = append(res.Findings,
				"Very few semantic HTML elements used — heavy div-soup structure")
		} else {
			res.Findings = append(res.Findings,
				"Semantic HTML landmarks are present")
		}
	}

	headingIssues := c.checkHeadingHierarchy(dm.HeadingCount)
	res.RawSignals["heading_issues"] = headingIssues
	if headingIssues > 0 {
		res.Score = min(100, res.Score+headingIssues*10)
		res.Findings = append(res.Findings,
			fmt.Sprintf("Heading hierarchy issues detected (%d problem(s)) — implies copy-pasted AI section blocks", headingIssues))
	}

	hasAria := c.checkAriaLabels(ctx.HTML)
	res.RawSignals["has_aria_labels"] = hasAria
	interactiveCount := dm.ButtonCount + dm.LinkCount + dm.InputCount
	if interactiveCount > 5 && !hasAria {
		res.Score = min(100, res.Score+10)
		res.Findings = append(res.Findings,
			"No aria-labels found on interactive elements — accessibility oversight")
	}

	if res.Score == 0 {
		res.Findings = append(res.Findings,
			"Document structure and semantics appear well-formed")
	}

	return res
}

func (c *StructureSemanticsCheck) checkHeadingHierarchy(headings map[int]int) int {
	issues := 0

	if headings[1] == 0 {
		issues++
	}
	if headings[1] > 1 {
		issues++
	}

	var levels []int
	for lvl, count := range headings {
		if count > 0 {
			levels = append(levels, lvl)
		}
	}
	sort.Ints(levels)

	for i := 0; i < len(levels)-1; i++ {
		if levels[i+1]-levels[i] > 1 {
			issues++
		}
	}

	return issues
}

func (c *StructureSemanticsCheck) checkAriaLabels(html string) bool {
	return strings.Contains(html, "aria-label") || strings.Contains(html, "aria-labelledby")
}
