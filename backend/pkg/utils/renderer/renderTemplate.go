package renderer

import (
	"html/template"
	"net/http"
	"os"

	"spyal/auth"
	"spyal/pkg/pages"
	"spyal/pkg/utils/site"
)

// Render writes a page, or just its content fragment when the request came from
// the SPA layer.
//
// CurrentUser is injected here rather than being mirrored into a
// script-readable cookie: the header needs the name, and the session token
// already carries it.
func Render(w http.ResponseWriter, r *http.Request, props map[string]any, templates ...string) error {
	stage := os.Getenv("STAGE")
	if stage == "" {
		stage = "development"
	}
	props["Stage"] = stage
	props["TurnstileSiteKey"] = os.Getenv("TURNSTILE_SITE_KEY")

	username := ""
	if _, name, ok := auth.IdentifyRequest(r); ok {
		username = name
	}
	props["CurrentUser"] = username

	// The head needs both: SiteURL builds absolute asset URLs for Open Graph,
	// CanonicalURL is the page's own address.
	props["SiteURL"] = site.BaseURL(r)
	props["CanonicalURL"] = site.CanonicalURL(r)

	if pages.IsFragment(r) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		templates[0] = pages.LayoutEmpty
	}

	// The layout calls "icon-sprite", so the partial defining it has to be in
	// every parse set.
	templates = append(templates, pages.PartialIcons)

	tmpl, err := template.ParseFiles(templates...)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return err
	}

	if err := tmpl.ExecuteTemplate(w, "base", props); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return err
	}

	return nil
}
