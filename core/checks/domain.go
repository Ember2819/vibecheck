package checks

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/Ember2819/vibecheck/core/model"
)

type DomainCheck struct{}

func (c *DomainCheck) Name() string {
	return "Domain Profile"
}

func (c *DomainCheck) Weight() float64 {
	return 0.03
}

var numPattern = regexp.MustCompile(`\d{4}`)

var spamTLDs = map[string]bool{
	".xyz": true, ".top": true, ".loan": true, ".click": true,
	".work": true, ".date": true, ".review": true, ".trade": true,
	".men": true, ".win": true, ".bid": true, ".download": true,
	".party": true, ".racing": true, ".online": true, ".site": true,
}

func (c *DomainCheck) Run(ctx *model.AnalysisContext) model.CategoryResult {
	res := model.CategoryResult{
		Name:       c.Name(),
		Weight:     c.Weight(),
		Score:      0,
		RawSignals: make(map[string]any),
	}

	parsed, err := url.Parse(ctx.URL)
	if err != nil {
		res.Findings = append(res.Findings, "Could not parse URL for domain analysis")
		return res
	}

	hostname := parsed.Hostname()
	domainParts := strings.Split(hostname, ".")
	if len(domainParts) < 2 {
		res.Findings = append(res.Findings, "Domain appears to be a raw IP or local address")
		return res
	}

	res.RawSignals["domain"] = hostname
	res.RawSignals["tld"] = "." + domainParts[len(domainParts)-1]
	res.RawSignals["subdomain_parts"] = len(domainParts)

	tld := "." + domainParts[len(domainParts)-1]
	if spamTLDs[tld] {
		res.Score += 20
		res.Findings = append(res.Findings,
			"TLD '"+tld+"' is statistically associated with automated/AI-generated sites")
	}

	if len(domainParts) > 3 {
		res.Score += 10
		res.Findings = append(res.Findings,
			"Deep subdomain structure (more than 3 levels) often indicates programmatic generation")
	}

	if strings.Contains(hostname, "-") {
		res.Score += 5
		res.Findings = append(res.Findings,
			"Hyphenated domain name pattern detected (common in auto-generated domains)")
	}

	path := parsed.Path
	if strings.Contains(path, "/post-") || strings.Contains(path, "/article-") || strings.Contains(path, "/blog/") {
		if numPattern.MatchString(path) {
			res.Score += 10
			res.Findings = append(res.Findings,
				"URL path pattern suggests programmatic content generation (numbered posts/articles)")
		}
	}

	if res.Score == 0 {
		res.Findings = append(res.Findings,
			"Domain '"+hostname+"' doesn't show obvious AI-generation patterns")
	}

	res.RawSignals["domain_score"] = res.Score
	return res
}
