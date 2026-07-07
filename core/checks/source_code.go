package checks

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Ember2819/vibecheck/core/model"
)

type SourceCodeCheck struct{}

func (c *SourceCodeCheck) Name() string {
	return "Source DNA"
}

func (c *SourceCodeCheck) Weight() float64 {
	return 0.15
}

var generatorPatterns = []string{
	`<meta[^>]*name=["']generator["'][^>]*content=["']([^"']+)["']`,
	`<!--\s*Built\s+(by|with)\s+(AI|v0|bolt|lovable|replit)`,
	`<!--\s*Generated\s+by`,
	`<!--\s*Created\s+with\s+AI`,
}

var placeholderComments = []string{
	"TODO", "FIXME", "add your content here",
	"your text here", "replace this", "placeholder",
	"sample content", "company name", "john doe",
}

var leftoverScaffoldPatterns = []string{
	`<!--\s*Add your content here`,
	`<!--\s*TODO:`,
	`<!--\s*FIXME:`,
	`<!--\s*Replace this`,
	`//\s*TODO:`,
	`//\s*Add your`,
	`<!--\s*Your content goes here`,
}

var knownGenerators = map[string]int{
	"v0.dev":         95,
	"v0":             95,
	"bolt.new":       95,
	"bolt":           90,
	"lovable.dev":    95,
	"lovable":        90,
	"builder.io":     80,
	"replit":         75,
	"framer":         70,
	"webflow":        60,
	"wix":            50,
	"squarespace":    45,
	"wordpress.com":  30,
	"wordpress":      25,
}

func (c *SourceCodeCheck) Run(ctx *model.AnalysisContext) model.CategoryResult {
	res := model.CategoryResult{
		Name:       c.Name(),
		Weight:     c.Weight(),
		Score:      0,
		RawSignals: make(map[string]any),
	}

	html := ctx.HTML
	hasMinified := c.isMinified(html)
	hasInline := c.hasInlineScripts(html)

	res.RawSignals["html_length"] = len(html)
	res.RawSignals["is_minified"] = hasMinified
	res.RawSignals["has_inline_scripts"] = hasInline

	if gen := ctx.GeneratorTag; gen != "" {
		genLower := strings.ToLower(gen)
		confidence := 50
	for pattern, genScore := range knownGenerators {
		if strings.Contains(genLower, strings.ToLower(pattern)) {
			if genScore > confidence {
				confidence = genScore
			}
		}
	}
		if confidence >= 80 {
			res.Score = confidence
			res.Findings = append(res.Findings,
				fmt.Sprintf("Generator meta tag found: '%s' — strong indicator of AI/tool scaffolding", gen))
			res.RawSignals["generator"] = gen
			res.RawSignals["generator_confidence"] = confidence
			return res
		}
		res.Score = confidence
		res.Findings = append(res.Findings,
			fmt.Sprintf("Generator meta tag found: '%s' — suggests site builder/platform origin", gen))
		res.RawSignals["generator"] = gen
		res.RawSignals["generator_confidence"] = confidence
	}

	for _, pattern := range generatorPatterns {
		re := regexp.MustCompile(pattern)
		if matches := re.FindStringSubmatch(html); len(matches) > 1 {
			res.Score = 85
			res.Findings = append(res.Findings,
				fmt.Sprintf("Found AI-generation artifact: '%s'", matches[0]))
			res.RawSignals["ai_artifact_found"] = matches[1]
			break
		}
	}

	commentCount := strings.Count(html, "<!--")
	placeholderCount := 0
	for _, pc := range placeholderComments {
		if strings.Contains(strings.ToLower(html), strings.ToLower(pc)) {
			placeholderCount++
		}
	}

	res.RawSignals["comment_count"] = commentCount
	res.RawSignals["placeholder_count"] = placeholderCount

	if placeholderCount > 3 {
		res.Score = max(res.Score, 70)
		res.Findings = append(res.Findings,
			fmt.Sprintf("Found %d placeholder/leftover comments — unedited scaffold output", placeholderCount))
	} else if placeholderCount > 0 {
		res.Score = max(res.Score, 40)
		res.Findings = append(res.Findings,
			fmt.Sprintf("Found %d placeholder comment(s) (e.g., TODO, 'add your content')", placeholderCount))
	}

	scaffoldHits := 0
	for _, sp := range leftoverScaffoldPatterns {
		re := regexp.MustCompile(sp)
		if re.MatchString(html) {
			scaffoldHits++
		}
	}
	res.RawSignals["scaffold_comment_hits"] = scaffoldHits

	if scaffoldHits > 0 {
		res.Score = max(res.Score, 60)
		res.Findings = append(res.Findings,
			fmt.Sprintf("Found %d scaffold-generated comment(s) left unedited", scaffoldHits))
	}

	external := len(ctx.ScriptURLs)
	totalScripts := external + c.countScriptTags(html)
	if totalScripts > 0 {
		ratio := float64(external) / float64(totalScripts)
		res.RawSignals["external_script_ratio"] = ratio
		if ratio > 0.8 && totalScripts > 5 {
			res.Score = min(100, res.Score+15)
			res.Findings = append(res.Findings,
				fmt.Sprintf("High ratio of external to inline scripts (%.0f%% external)", ratio*100))
		}
	}

	consoleErrCount := len(ctx.ConsoleErrors)
	res.RawSignals["console_errors"] = consoleErrCount
	if consoleErrCount > 3 {
		res.Score = min(100, res.Score+20)
		res.Findings = append(res.Findings,
			fmt.Sprintf("Page emits %d console errors — often indicates unedited AI scaffolding", consoleErrCount))
	}

	if res.Score == 0 {
		res.Score = 10
		res.Findings = append(res.Findings,
			"No obvious AI-generation artifacts found in source code")
	}

	return res
}

func (c *SourceCodeCheck) isMinified(html string) bool {
	lines := strings.Split(html, "\n")
	if len(lines) < 3 {
		return true
	}
	nonEmpty := 0
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			nonEmpty++
		}
	}
	return nonEmpty < 3
}

func (c *SourceCodeCheck) hasInlineScripts(html string) bool {
	return strings.Contains(html, "<script>") || strings.Contains(html, "<script ")
}

func (c *SourceCodeCheck) countScriptTags(html string) int {
	return strings.Count(html, "<script")
}
