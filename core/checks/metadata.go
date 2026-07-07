package checks

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Ember2819/vibecheck/core/model"
)

type MetadataCheck struct{}

func (c *MetadataCheck) Name() string {
	return "Page ID"
}

func (c *MetadataCheck) Weight() float64 {
	return 0.06
}

var genericTitles = []string{
	"my website", "react app", "vite app", "next app",
	"document", "my app", "new project", "untitled",
	"index", "home",
}

var langAttrRe = regexp.MustCompile(`<html[^>]*\slang=["']([^"']+)`)

func (c *MetadataCheck) Run(ctx *model.AnalysisContext) model.CategoryResult {
	res := model.CategoryResult{
		Name:       c.Name(),
		Weight:     c.Weight(),
		Score:      0,
		RawSignals: make(map[string]any),
	}

	title := ctx.PageTitle
	res.RawSignals["page_title"] = title

	if title == "" {
		res.Score += 40
		res.Findings = append(res.Findings, "No page <title> set — basic SEO oversight")
	} else {
		lowerTitle := strings.ToLower(title)
		isGeneric := false
		for _, gt := range genericTitles {
			if strings.Contains(lowerTitle, gt) {
				isGeneric = true
				break
			}
		}
		if isGeneric {
			res.Score += 50
			res.Findings = append(res.Findings,
				fmt.Sprintf("Generic/unedited page title: '%s' — strong scaffold signal", title))
		} else {
			res.Findings = append(res.Findings,
				fmt.Sprintf("Page title appears customized: '%s'", title))
		}
	}

	desc := ctx.MetaTags["description"]
	res.RawSignals["meta_description"] = desc

	if desc == "" {
		res.Score += 20
		res.Findings = append(res.Findings, "No meta description set — common AI-scaffold oversight")
	} else {
		lowerDesc := strings.ToLower(desc)
		if strings.Contains(lowerDesc, "welcome to my") || strings.Contains(lowerDesc, "built with") {
			res.Score += 30
			res.Findings = append(res.Findings, fmt.Sprintf("Generic meta description: '%s'", desc))
		}
	}

	ogTags := []string{"og:title", "og:description", "og:image", "og:url"}
	missingOG := 0
	for _, og := range ogTags {
		if ctx.MetaTags[og] == "" {
			missingOG++
		}
	}
	res.RawSignals["missing_og_tags"] = missingOG

	switch missingOG {
	case 4:
		res.Score += 25
		res.Findings = append(res.Findings,
			"No Open Graph tags found — social sharing metadata completely missing")
	case 2, 3:
		res.Score += 15
		res.Findings = append(res.Findings,
			fmt.Sprintf("Incomplete Open Graph tags (%d of 4 missing)", missingOG))
	default:
		if missingOG == 0 && res.Score == 0 {
			res.Findings = append(res.Findings, "Open Graph metadata is complete")
		}
	}

	htmlLang := ""
	if matches := langAttrRe.FindStringSubmatch(ctx.HTML); len(matches) > 1 {
		htmlLang = matches[1]
	}
	res.RawSignals["html_lang"] = htmlLang
	if htmlLang == "" {
		res.Score += 10
		res.Findings = append(res.Findings,
			"No <html lang> attribute set — accessibility concern")
	}

	res.Score = min(100, res.Score)
	if res.Score >= 60 {
		res.Findings = append(res.Findings,
			"Multiple metadata signals suggest AI scaffolding")
	} else if res.Score == 0 {
		res.Findings = append(res.Findings,
			"Metadata appears properly configured")
	}

	return res
}
