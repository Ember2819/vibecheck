package checks

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/Ember2819/vibecheck/core/model"
)

type DesignSlopCheck struct{}

func (c *DesignSlopCheck) Name() string {
	return "Aesthetic Signal"
}

func (c *DesignSlopCheck) Weight() float64 {
	return 0.18
}

var (
	purpleBlueGradient = regexp.MustCompile(`(?:linear|radial)-gradient\([^)]*(?:purple|violet|indigo|blue|#4[A-Fa-f0-9]|#6[Bb]).*?(?:purple|violet|indigo|blue|#8[Bb]|#9[Cc])`)
	glowBoxShadow      = regexp.MustCompile(`box-shadow\s*:\s*\d+px\s+\d+px\s+\d+px\s+(?:#[0-9a-fA-F]{3,8}|rgba?\([^)]+\))`)
	glassmorphism      = regexp.MustCompile(`backdrop-filter\s*:\s*blur\(`)
	gradientText       = regexp.MustCompile(`background-clip\s*:\s*text|text-fill-color\s*:\s*transparent`)
	bounceAnimation    = regexp.MustCompile(`(?:animation|@keyframes)\s*[^{]*\{[^}]*(?:bounce|wiggle|shake|pulse|float)`)
)

var slopBorderPattern = regexp.MustCompile(`border-(?:left|right|top|bottom)\s*:\s*\d+px\s+solid\s*(?:#[0-9a-fA-F]{3,8}|rgba?\([^)]+)`)

func (c *DesignSlopCheck) Run(ctx *model.AnalysisContext) model.CategoryResult {
	res := model.CategoryResult{
		Name:       c.Name(),
		Weight:     c.Weight(),
		Score:      0,
		RawSignals: make(map[string]any),
	}

	html := ctx.HTML
	body := ctx.BodyText
	subScores := make(map[string]int)

	if matches := purpleBlueGradient.FindAllString(html, -1); len(matches) > 0 {
		nudge := min(len(matches)*15, 40)
		subScores["purple_blue_gradient"] = nudge
		res.Findings = append(res.Findings,
			fmt.Sprintf("Detected purple-to-blue gradient on %d element(s) — common default AI palette", len(matches)))
	}

	if matches := glassmorphism.FindAllString(html, -1); len(matches) > 0 {
		nudge := min(len(matches)*15, 40)
		subScores["glassmorphism"] = nudge
		res.Findings = append(res.Findings,
			fmt.Sprintf("Glassmorphism/frosted-glass effect detected on %d element(s) — common AI design pattern", len(matches)))
	}

	if matches := glowBoxShadow.FindAllString(html, -1); len(matches) > 0 {
		nudge := min(len(matches)*10, 30)
		subScores["glow_effects"] = nudge
		res.Findings = append(res.Findings,
			fmt.Sprintf("Colored glow/shadow effects detected on %d element(s) — cyberpunk-by-default AI styling", len(matches)))
	}

	if matches := gradientText.FindAllString(html, -1); len(matches) > 0 {
		nudge := min(len(matches)*20, 40)
		subScores["gradient_text"] = nudge
		res.Findings = append(res.Findings,
			fmt.Sprintf("Gradient text detected on %d element(s) — decorative text gradient is a known AI tell", len(matches)))
	}

	emojiCount := c.countEmojiInHeadings(html)
	if emojiCount > 0 {
		nudge := min(emojiCount*15, 35)
		subScores["emoji_headings"] = nudge
		res.Findings = append(res.Findings,
			fmt.Sprintf("Emoji used as heading/section icon on %d heading(s) — common low-effort AI pattern", emojiCount))
	}

	if matches := slopBorderPattern.FindAllString(html, -1); len(matches) > 0 {
		nudge := min(len(matches)*10, 30)
		subScores["accent_borders"] = nudge
		res.Findings = append(res.Findings,
			fmt.Sprintf("Thick single-side accent borders detected on %d element(s) — recognized AI-UI tell", len(matches)))
	}

	if matches := bounceAnimation.FindAllString(html, -1); len(matches) > 0 {
		nudge := min(len(matches)*10, 25)
		subScores["excessive_animation"] = nudge
		res.Findings = append(res.Findings,
			fmt.Sprintf("Decorative bounce/wiggle/pulse animations detected on %d element(s) — excessive animation typical of AI scaffolds", len(matches)))
	}

	if c.containsCreamBackground(html) {
		subScores["cream_background"] = 15
		res.Findings = append(res.Findings,
			"Cream/beige default-style background detected — reflexive AI-designer palette choice")
	}

	if c.featureGridPattern(html) {
		subScores["feature_grid"] = 15
		res.Findings = append(res.Findings,
			"Generic 3-column feature grid pattern detected — templated AI section structure")
	}

	// Check for emoji used as section markers in body text (🚀 ✨ patterns)
	emojiMarkerCount := c.countEmojiMarkers(body)
	if emojiMarkerCount > 2 {
		nudge := min(emojiMarkerCount*8, 25)
		subScores["emoji_markers"] = nudge
		res.Findings = append(res.Findings,
			fmt.Sprintf("Emoji used as bullet/section markers in text (%d instances) — low-effort AI pattern", emojiMarkerCount))
	}

	cardNesting := c.countCardNesting(html)
	if cardNesting > 2 {
		nudge := min(cardNesting*10, 30)
		subScores["card_nesting"] = nudge
		res.Findings = append(res.Findings,
			fmt.Sprintf("Deep card-nesting detected (cards inside cards, ~%d layers) — hallmark of AI-generated layout", cardNesting))
	}

	var total int
	for _, v := range subScores {
		total += v
	}
	res.Score = min(total, 100)

	res.RawSignals["sub_scores"] = subScores
	res.RawSignals["pattern_count"] = len(subScores)

	if len(subScores) == 0 {
		res.Score = 0
		res.Findings = append(res.Findings,
			"No AI-slop design patterns detected")
	} else if len(subScores) >= 3 && res.Score >= 50 {
		res.Findings = append(res.Findings,
			"Multiple co-occurring AI design patterns — strong signal of vibe-coded site")
	}

	res.Score = min(100, res.Score)
	return res
}

func (c *DesignSlopCheck) containsCreamBackground(html string) bool {
	lower := strings.ToLower(html)
	creamCodes := []string{"#f5f5f0", "#fafaf5", "#fefefe", "#fdfbf7", "#f8f5f0"}
	for _, cc := range creamCodes {
		if strings.Contains(lower, cc) {
			return true
		}
	}
	return false
}

func (c *DesignSlopCheck) featureGridPattern(html string) bool {
	lower := strings.ToLower(html)
	gridIndicators := []string{"grid-cols-3", "grid-cols-1 md:grid-cols-3", "lg:grid-cols-3"}
	for _, gi := range gridIndicators {
		if strings.Contains(lower, gi) {
			hasIcon := strings.Contains(lower, "icon") || strings.Contains(lower, "lucide")
			hasCard := strings.Contains(lower, "rounded-lg") || strings.Contains(lower, "rounded-xl") || strings.Contains(lower, "rounded-2xl")
			if hasIcon && hasCard {
				return true
			}
		}
	}
	return false
}

func (c *DesignSlopCheck) countCardNesting(html string) int {
	lower := strings.ToLower(html)
	cardCount := 0
	cardIndicators := []string{"rounded-lg", "rounded-xl", "rounded-2xl", "bg-card", "shadow-lg", "shadow-xl"}
	for _, ci := range cardIndicators {
		cardCount += strings.Count(lower, ci)
	}
	if cardCount > 0 {
		return cardCount / 3
	}
	return 0
}

func (c *DesignSlopCheck) countEmojiInHeadings(html string) int {
	count := 0
	re := regexp.MustCompile(`<h[1-6][^>]*>(.*?)</h[1-6]>`)
	matches := re.FindAllStringSubmatch(html, -1)
	for _, m := range matches {
		if len(m) > 1 {
			for _, r := range m[1] {
				if unicode.Is(unicode.So, r) || unicode.Is(unicode.Sk, r) {
					count++
					break
				}
			}
		}
	}
	return count
}

func (c *DesignSlopCheck) countEmojiMarkers(text string) int {
	count := 0
	const threshold = 3
	for _, r := range text {
		if unicode.Is(unicode.So, r) {
			count++
			if count >= threshold {
				return count
			}
		}
	}
	return count
}
