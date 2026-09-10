package handlers

import (
	"encoding/xml"
	"net/http"
	"time"

	"spyal/pkg/utils/site"
)

// SEOHandler serves the two files crawlers ask for before anything else.
// Both are generated rather than static because the origin is only known at
// runtime.
type SEOHandler struct{}

func NewSEOHandler() *SEOHandler { return &SEOHandler{} }

// indexable lists the pages worth crawling. Rooms, the login form and the API
// are all deliberately absent: they are per-session or per-user.
//
//nolint:gochecknoglobals
var indexable = []struct {
	path       string
	changefreq string
	priority   string
}{
	{"/", "daily", "1.0"},
	{"/create", "monthly", "0.8"},
	{"/create/remote", "monthly", "0.6"},
	{"/create/local", "monthly", "0.6"},
	{"/games", "hourly", "0.7"},
}

func (h *SEOHandler) Robots(w http.ResponseWriter, r *http.Request) {
	base := site.BaseURL(r)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")

	body := "User-agent: *\n" +
		"Disallow: /room/\n" +
		"Disallow: /login\n" +
		"Disallow: /api/\n" +
		"Disallow: /views/\n" +
		"Disallow: /metrics\n" +
		"Disallow: /poked\n\n"

	if base != "" {
		body += "Sitemap: " + base + "/sitemap.xml\n"
	}

	_, _ = w.Write([]byte(body))
}

type urlEntry struct {
	Loc        string `xml:"loc"`
	LastMod    string `xml:"lastmod,omitempty"`
	ChangeFreq string `xml:"changefreq,omitempty"`
	Priority   string `xml:"priority,omitempty"`
}

type urlSet struct {
	XMLName xml.Name   `xml:"urlset"`
	Xmlns   string     `xml:"xmlns,attr"`
	URLs    []urlEntry `xml:"url"`
}

func (h *SEOHandler) Sitemap(w http.ResponseWriter, r *http.Request) {
	base := site.BaseURL(r)
	today := time.Now().UTC().Format("2006-01-02")

	set := urlSet{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, page := range indexable {
		set.URLs = append(set.URLs, urlEntry{
			Loc:        base + page.path,
			LastMod:    today,
			ChangeFreq: page.changefreq,
			Priority:   page.priority,
		})
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")

	_, _ = w.Write([]byte(xml.Header))

	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	_ = enc.Encode(set)
	_, _ = w.Write([]byte("\n"))
}

// Manifest is the PWA/web app manifest referenced from the layout head.
func (h *SEOHandler) Manifest(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")

	_, _ = w.Write([]byte(`{
  "name": "Spyal - Spyfall në shqip",
  "short_name": "Spyal",
  "description": "Lojë deduktimi për 3-10 lojtarë, online ose në një pajisje të vetme.",
  "lang": "sq",
  "start_url": "/",
  "scope": "/",
  "display": "standalone",
  "background_color": "#131316",
  "theme_color": "#131316",
  "icons": [
    { "src": "/public/icon-192.png", "sizes": "192x192", "type": "image/png" },
    { "src": "/public/icon-512.png", "sizes": "512x512", "type": "image/png" }
  ]
}
`))
}
