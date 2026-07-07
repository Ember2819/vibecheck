package core

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/Ember2819/vibecheck/core/model"
)

type Fetcher struct {
	HTTPClient      *http.Client
	HeadlessTimeout time.Duration
	MaxPageSize     int64
	UserAgent       string
}

func NewFetcher() *Fetcher {
	return &Fetcher{
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) > 5 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
		HeadlessTimeout: 15 * time.Second,
		MaxPageSize:     10 * 1024 * 1024,
		UserAgent:       "VibeCheck/1.0 (+https://vibecheck.dev; analyzer)",
	}
}

func (f *Fetcher) Fetch(ctx context.Context, rawURL string) (*model.AnalysisContext, error) {
	start := time.Now()
	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	if parsed.Scheme == "" {
		parsed.Scheme = "https"
	}
	if parsed.Host == "" {
		return nil, fmt.Errorf("invalid URL: no host")
	}

	ac := &model.AnalysisContext{
		URL:      parsed.String(),
		MetaTags: make(map[string]string),
		Headers:  make(map[string]string),
		DomMetrics: &model.DOMMetrics{
			HeadingCount: make(map[int]int),
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ac.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", f.UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := f.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching URL: %w", err)
	}
	defer resp.Body.Close()

	ac.StatusCode = resp.StatusCode
	for k, v := range resp.Header {
		ac.Headers[strings.ToLower(k)] = strings.Join(v, ", ")
	}

	limitedReader := io.LimitReader(resp.Body, f.MaxPageSize)
	body, err := io.ReadAll(limitedReader)
	if err != nil {
		return nil, fmt.Errorf("reading body: %w", err)
	}
	ac.HTML = string(body)

	ac.Meta.FetchDurationMs = int(time.Since(start).Milliseconds())
	ac.Meta.RenderMode = "http"

	if err := f.parseDocument(ac); err != nil {
		return nil, fmt.Errorf("parsing document: %w", err)
	}

	if ac.Meta.FetchDurationMs < 100 && strings.Contains(ac.HTML, "<!--") {
		ac.Meta.RenderMode = "static"
	}

	return ac, nil
}

func (f *Fetcher) parseDocument(ac *model.AnalysisContext) error {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(ac.HTML))
	if err != nil {
		return fmt.Errorf("parsing HTML: %w", err)
	}

	ac.PageTitle = strings.TrimSpace(doc.Find("title").First().Text())

	ac.BodyText = strings.TrimSpace(doc.Find("body").Text())

	doc.Find("meta").Each(func(i int, s *goquery.Selection) {
		name, _ := s.Attr("name")
		prop, _ := s.Attr("property")
		content, _ := s.Attr("content")
		key := name
		if key == "" {
			key = prop
		}
		if key != "" {
			ac.MetaTags[key] = content
		}
		if strings.EqualFold(name, "generator") {
			ac.GeneratorTag = content
		}
	})

	doc.Find("link[rel='stylesheet']").Each(func(i int, s *goquery.Selection) {
		if href, ok := s.Attr("href"); ok {
			ac.StylesheetURLs = append(ac.StylesheetURLs, href)
		}
	})

	doc.Find("script").Each(func(i int, s *goquery.Selection) {
		if src, ok := s.Attr("src"); ok {
			ac.ScriptURLs = append(ac.ScriptURLs, src)
		}
	})

	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		if src, ok := s.Attr("src"); ok {
			ac.ImageURLs = append(ac.ImageURLs, src)
		}
	})

	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		if href, ok := s.Attr("href"); ok {
			ac.Links = append(ac.Links, href)
		}
	})

	doc.Find("*").Each(func(i int, s *goquery.Selection) {
		ac.DomMetrics.TotalElements++
		tag := goquery.NodeName(s)
		switch tag {
		case "header", "nav", "main", "footer", "article", "section", "aside", "figure":
			ac.DomMetrics.SemanticElements++
		case "div":
			ac.DomMetrics.DivCount++
		case "button":
			ac.DomMetrics.ButtonCount++
		case "input":
			ac.DomMetrics.InputCount++
		case "a":
			ac.DomMetrics.LinkCount++
		case "img":
			ac.DomMetrics.ImageCount++
		case "form":
			ac.DomMetrics.FormCount++
		case "iframe":
			ac.DomMetrics.IframeCount++
		}
	})

	doc.Find("h1, h2, h3, h4, h5, h6").Each(func(i int, s *goquery.Selection) {
		level := 0
		tag := goquery.NodeName(s)
		fmt.Sscanf(tag, "h%d", &level)
		if level >= 1 && level <= 6 {
			ac.DomMetrics.HeadingCount[level]++
		}
	})

	doc.Find("*").Each(func(i int, s *goquery.Selection) {
		style, exists := s.Attr("style")
		if !exists {
			return
		}
		style = strings.ToLower(style)

		if strings.Contains(style, "font-family") {
			parts := strings.Split(style, ";")
			for _, p := range parts {
				p = strings.TrimSpace(p)
				if strings.HasPrefix(p, "font-family") {
					parts2 := strings.SplitN(p, ":", 2)
					if len(parts2) == 2 {
						font := strings.TrimSpace(parts2[1])
						font = strings.Trim(font, "'\" ")
						ac.FontFamilies = append(ac.FontFamilies, font)
					}
				}
			}
		}
	})

	return nil
}
