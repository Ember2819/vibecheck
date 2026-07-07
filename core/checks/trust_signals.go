package checks

import (
	"net/url"
	"strings"

	"github.com/Ember2819/vibecheck/core/model"
)

type TrustSignalsCheck struct{}

func (c *TrustSignalsCheck) Name() string {
	return "Credibility Check"
}

func (c *TrustSignalsCheck) Weight() float64 {
	return 0.04
}

var policyPaths = []string{
	"/privacy", "/privacy-policy", "/privacy.html",
	"/terms", "/terms-of-service", "/terms.html",
	"/contact", "/about",
}

func (c *TrustSignalsCheck) Run(ctx *model.AnalysisContext) model.CategoryResult {
	res := model.CategoryResult{
		Name:       c.Name(),
		Weight:     c.Weight(),
		Score:      0,
		RawSignals: make(map[string]any),
	}

	html := ctx.HTML
	body := ctx.BodyText
	links := ctx.Links

	pagesFound := []string{}
	for _, pp := range policyPaths {
		for _, link := range links {
			linkLower := strings.ToLower(link)
			if strings.HasSuffix(linkLower, pp) || strings.Contains(linkLower, pp) {
				pagesFound = append(pagesFound, pp)
				break
			}
		}
		textLower := strings.ToLower(html)
		if strings.Contains(textLower, pp) || strings.Contains(textLower, strings.TrimPrefix(pp, "/")) {
			pagesFound = append(pagesFound, pp)
		}
	}

	uniquePages := unique(pagesFound)
	res.RawSignals["policy_pages_found"] = uniquePages

	if len(uniquePages) < 2 {
		res.Score += 25
		res.Findings = append(res.Findings,
			"Few or no Privacy/ToS/Contact pages found — trust infrastructure missing")
	} else {
		res.Findings = append(res.Findings,
			"Found policy/contact pages: "+strings.Join(uniquePages, ", "))
	}

	hasRobots := strings.Contains(html, "robots.txt") || strings.Contains(strings.ToLower(ctx.URL), "robots.txt")
	hasSitemap := strings.Contains(html, "sitemap") || strings.Contains(strings.ToLower(ctx.URL), "sitemap")

	res.RawSignals["has_robots_txt"] = hasRobots
	res.RawSignals["has_sitemap_xml"] = hasSitemap

	if !hasRobots && !hasSitemap {
		res.Score = min(100, res.Score+15)
		res.Findings = append(res.Findings,
			"No robots.txt or sitemap.xml found — unusual for a maintained site")
	} else {
		res.Findings = append(res.Findings,
			"robots.txt or sitemap.xml present")
	}

	socialLinks := c.findSocialLinks(links)
	res.RawSignals["social_links"] = socialLinks

	if len(socialLinks) == 0 {
		res.Score = min(100, res.Score+15)
		res.Findings = append(res.Findings,
			"No social media links found on the page")
	} else {
		res.Findings = append(res.Findings,
			"Social media links present (or referenced in page)")
	}

	hasRealEmail := strings.Contains(body, "@") && !strings.Contains(body, "example@email.com")
	res.RawSignals["has_real_email"] = hasRealEmail
	if !hasRealEmail {
		res.Score = min(100, res.Score+10)
		res.Findings = append(res.Findings,
			"No working email contact found")
	}

	if res.Score == 0 {
		res.Findings = append(res.Findings,
			"Trust signals appear adequate")
	}

	return res
}

func (c *TrustSignalsCheck) findSocialLinks(links []string) []string {
	socialDomains := []string{
		"twitter.com", "x.com", "github.com", "linkedin.com",
		"facebook.com", "instagram.com", "youtube.com",
		"tiktok.com", "discord.com", "reddit.com",
	}
	var found []string
	for _, link := range links {
		parsed, err := url.Parse(link)
		if err != nil {
			continue
		}
		host := parsed.Hostname()
		for _, sd := range socialDomains {
			if strings.Contains(host, sd) {
				found = append(found, sd)
			}
		}
	}
	return unique(found)
}

func unique(items []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	return result
}
