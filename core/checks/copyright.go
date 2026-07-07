package checks

import (
	"fmt"
	"strings"
	"time"

	"github.com/Ember2819/vibecheck/core/model"
)

type CopyrightCheck struct{}

func (c *CopyrightCheck) Name() string {
	return "Legal Footprint"
}

func (c *CopyrightCheck) Weight() float64 {
	return 0.04
}

func (c *CopyrightCheck) Run(ctx *model.AnalysisContext) model.CategoryResult {
	res := model.CategoryResult{
		Name:       c.Name(),
		Weight:     c.Weight(),
		Score:      0,
		RawSignals: make(map[string]any),
	}

	html := ctx.HTML
	body := ctx.BodyText
	currentYear := time.Now().Year()
	currentYearStr := fmt.Sprintf("%d", currentYear)

	hasCopyrightSymbol := strings.Contains(html, "&copy;") || strings.Contains(html, "\u00a9")
	hasCopyrightWord := strings.Contains(strings.ToLower(html), "copyright")
	hasYear := strings.Contains(html, currentYearStr)
	hasAnyYear := containsYear(html)

	res.RawSignals["has_copyright_symbol"] = hasCopyrightSymbol
	res.RawSignals["has_copyright_word"] = hasCopyrightWord
	res.RawSignals["has_current_year"] = hasYear
	res.RawSignals["has_any_year"] = hasAnyYear

	if !hasCopyrightSymbol && !hasCopyrightWord {
		res.Score = 50
		res.Findings = append(res.Findings,
			"No copyright notice found on the page")
	} else if !hasYear && hasAnyYear {
		res.Score = 30
		res.Findings = append(res.Findings,
			fmt.Sprintf("Copyright date present but not updated to current year (%s)", currentYearStr))
	} else if !hasAnyYear && hasCopyrightSymbol {
		res.Score = 25
		res.Findings = append(res.Findings,
			"Copyright symbol present but no year found")
	} else if hasCopyrightSymbol && hasYear {
		res.Score = 0
		res.Findings = append(res.Findings,
			fmt.Sprintf("Copyright notice present with current year (%s)", currentYearStr))
	}

	emailCount := strings.Count(body, "@")
	hasPhone := containsPhone(body)
	hasAddress := containsAddress(body)

	res.RawSignals["email_mentions"] = emailCount
	res.RawSignals["has_phone"] = hasPhone
	res.RawSignals["has_address"] = hasAddress

	if emailCount == 0 && !hasPhone && !hasAddress {
		res.Score = min(100, res.Score+20)
		res.Findings = append(res.Findings,
			"No contact information (email, phone, or address) found on the page")
	} else if emailCount > 0 || hasPhone {
		res.Findings = append(res.Findings,
			"Contact information present")
	}

	if res.Score == 0 {
		res.Findings = []string{"Copyright and contact info appear legitimate"}
	}

	return res
}

func containsYear(s string) bool {
	for i := 1990; i <= 2030; i++ {
		if strings.Contains(s, fmt.Sprintf("%d", i)) {
			return true
		}
	}
	return false
}

func containsPhone(s string) bool {
	lower := strings.ToLower(s)
	if strings.Contains(lower, "tel:") || strings.Contains(lower, "phone:") || strings.Contains(lower, "call us") {
		return true
	}
	return false
}

func containsAddress(s string) bool {
	lower := strings.ToLower(s)
	keywords := []string{
		"street", "road", "avenue", "boulevard",
		"drive", "lane", "suite", "po box",
		"p.o. box",
	}
	for _, k := range keywords {
		if strings.Contains(lower, k) {
			return true
		}
	}
	return false
}
