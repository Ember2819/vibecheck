package checks

import (
	"fmt"
	"strings"

	"github.com/Ember2819/vibecheck/core/model"
)

type ImagesCheck struct{}

func (c *ImagesCheck) Name() string {
	return "Visual Tell"
}

func (c *ImagesCheck) Weight() float64 {
	return 0.04
}

var defaultFavicons = []string{
	"favicon.ico",
	"favicon.svg",
	"next.svg",
	"vite.svg",
	"react.svg",
	"vercel.svg",
	"tailwind-icon",
}

var stockPhotoPatterns = []string{
	"unsplash.com/photo-",
	"images.unsplash.com/",
	"stock.adobe.com",
	"shutterstock.com",
	"istockphoto.com",
	"pexels.com/photo/",
	"pixabay.com/",
	"placeholder.com",
	"via.placeholder.com",
}

func (c *ImagesCheck) Run(ctx *model.AnalysisContext) model.CategoryResult {
	res := model.CategoryResult{
		Name:       c.Name(),
		Weight:     c.Weight(),
		Score:      0,
		RawSignals: make(map[string]any),
	}

	imageCount := len(ctx.ImageURLs)
	res.RawSignals["image_count"] = imageCount
	res.RawSignals["dom_image_count"] = ctx.DomMetrics.ImageCount

	if imageCount == 0 && ctx.DomMetrics.ImageCount == 0 {
		res.Score = 40
		res.Findings = append(res.Findings,
			"No images found on the page — unusual for a content-rich site")
		return res
	}

	stockCount := 0
	for _, img := range ctx.ImageURLs {
		for _, sp := range stockPhotoPatterns {
			if strings.Contains(img, sp) {
				stockCount++
				break
			}
		}
	}
	res.RawSignals["stock_photo_count"] = stockCount
	if stockCount > 2 {
		nudge := min(stockCount*10, 40)
		res.Score = nudge
		res.Findings = append(res.Findings,
			fmt.Sprintf("Found %d stock/placeholder images (Unsplash, placeholder.com, etc.)", stockCount))
	}

	if imageCount > 0 && ctx.DomMetrics.ImageCount > 0 {
		res.Score = max(res.Score, 0)
		res.Findings = append(res.Findings,
			fmt.Sprintf("Found %d image(s) on the page with no strong AI signal detected", imageCount))
	}

	faviconWarning := c.checkFavicon(ctx)
	if faviconWarning != "" {
		res.Score = min(100, res.Score+60)
		res.Findings = append(res.Findings, faviconWarning)
	}

	ogImage := ctx.MetaTags["og:image"]
	if ogImage == "" {
		res.Score = min(100, res.Score+10)
		res.Findings = append(res.Findings,
			"No Open Graph social preview image set — common oversight in AI-scaffolded sites")
	} else {
		res.RawSignals["og_image"] = ogImage
	}

	if res.Score == 0 {
		res.Score = 5
		res.Findings = append(res.Findings,
			"Images appear appropriately used with no strong AI indicators")
	}

	return res
}

func (c *ImagesCheck) checkFavicon(ctx *model.AnalysisContext) string {
	html := strings.ToLower(ctx.HTML)
	for _, icon := range defaultFavicons {
		if strings.Contains(html, icon) {
			return fmt.Sprintf("Default framework favicon ('%s') left unreplaced — strong AI-scaffold signal", icon)
		}
	}
	return ""
}
