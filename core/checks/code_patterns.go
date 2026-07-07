package checks

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Ember2819/vibecheck/core/model"
)

type CodePatternsCheck struct{}

func (c *CodePatternsCheck) Name() string {
	return "Framework Tell"
}

func (c *CodePatternsCheck) Weight() float64 {
	return 0.12
}

var knownFrameworks = map[string]string{
	"react":       "React",
	"next.js":     "Next.js",
	"vue":         "Vue",
	"angular":     "Angular",
	"svelte":      "Svelte",
	"tailwind":    "Tailwind CSS",
	"bootstrap":   "Bootstrap",
	"jquery":      "jQuery",
	"shadcn":      "shadcn/ui",
	"lucide":      "Lucide Icons",
	"fontawesome": "Font Awesome",
}

var defaultConfigSignatures = []string{
	"tailwind.config.js",
	"tailwind.config.ts",
	"next.config.js",
	"vite.config.ts",
	"tsconfig.json",
}

var defaultBoilerplateHTML = []string{
	`<div id="root">`,
	`<div id="app">`,
	`<script type="module" src="/src/main.tsx`,
	`<script type="module" src="/src/App.tsx`,
}

func (c *CodePatternsCheck) Run(ctx *model.AnalysisContext) model.CategoryResult {
	res := model.CategoryResult{
		Name:       c.Name(),
		Weight:     c.Weight(),
		Score:      0,
		RawSignals: make(map[string]any),
	}

	html := ctx.HTML
	detectedFrameworks := make(map[string]bool)

	for kw, name := range knownFrameworks {
		if strings.Contains(strings.ToLower(html), kw) {
			detectedFrameworks[name] = true
		}
	}

	res.RawSignals["detected_frameworks"] = detectedFrameworks

	if detectedFrameworks["shadcn/ui"] || detectedFrameworks["Lucide Icons"] {
		res.Score = 25
		res.Findings = append(res.Findings,
			"Uses popular component/icon libraries (shadcn, lucide) — common in AI scaffolds but also legitimate sites")
	}

	libCount := len(detectedFrameworks)
	res.RawSignals["library_count"] = libCount
	if libCount > 4 {
		res.Score = max(res.Score, 40)
		res.Findings = append(res.Findings,
			fmt.Sprintf("Heavy library usage detected (%d frameworks/libraries) — typical of scaffolded projects", libCount))
	} else if libCount > 2 {
		res.Score = max(res.Score, 20)
	}

	configFilesFound := []string{}
	for _, sig := range defaultConfigSignatures {
		if strings.Contains(html, sig) {
			configFilesFound = append(configFilesFound, sig)
		}
	}
	res.RawSignals["config_files_exposed"] = configFilesFound
	if len(configFilesFound) > 1 {
		res.Score = min(100, res.Score+15)
		res.Findings = append(res.Findings,
			fmt.Sprintf("Source/config file references exposed (%s) — suggests unhardened build output", strings.Join(configFilesFound, ", ")))
	}

	boilerplateCount := 0
	for _, bp := range defaultBoilerplateHTML {
		if strings.Contains(html, bp) {
			boilerplateCount++
		}
	}
	res.RawSignals["boilerplate_html_patterns"] = boilerplateCount
	if boilerplateCount > 0 {
		res.Score = min(100, res.Score+20)
		res.Findings = append(res.Findings,
			"Default boilerplate HTML structure detected — scaffold template not customized")
	}

	tailwindClasses := c.countTailwindClasses(html)
	res.RawSignals["tailwind_class_count"] = tailwindClasses
	if tailwindClasses > 50 {
		customCSS := c.countCustomCSSSelectors(html)
		res.RawSignals["custom_css_selectors"] = customCSS
		if customCSS < 5 {
			res.Score = min(100, res.Score+20)
			res.Findings = append(res.Findings,
				fmt.Sprintf("Heavy Tailwind usage with almost no custom CSS (%d utility classes vs %d custom selectors) — typical AI-scaffold output", tailwindClasses, customCSS))
		}
	}

	if res.Score == 0 {
		res.Score = 5
		res.Findings = append(res.Findings,
			"No unusual code pattern signals detected")
	}

	return res
}

func (c *CodePatternsCheck) countTailwindClasses(html string) int {
	re := regexp.MustCompile(`class=["'][^"']*(?:flex|grid|mx-|my-|px-|py-|p-\d|m-\d|text-|bg-|rounded|shadow|font-|items-|justify-|gap-|space-|w-\d|h-\d|max-w-|min-h-)[^"']*["']`)
	matches := re.FindAllString(html, -1)
	return len(matches)
}

func (c *CodePatternsCheck) countCustomCSSSelectors(html string) int {
	re := regexp.MustCompile(`<style[^>]*>[^<]*\.(?:class-\w+|[a-z]+__[a-z]+)`)
	matches := re.FindAllString(html, -1)
	return len(matches)
}
