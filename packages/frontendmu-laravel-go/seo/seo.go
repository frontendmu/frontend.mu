// Package seo renders the <title>, description, canonical and Open Graph tags
// into the root view for crawlers, as app/utils/seo.ts does in the Adonis app.
// Pages don't use server-side rendering, so these tags are all a crawler sees.
package seo

import (
	"cmp"
	"context"
	"regexp"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const (
	siteName       = "coders.mu"
	titleSuffix    = " · coders.mu"
	canonicalHost  = "https://coders.mu"
	defaultSummary = "A community of frontend, backend, and full-stack developers in Mauritius. Monthly meetups, talks, and open conversations on the craft."
)

var (
	noindexPrefixes = []string{"/admin", "/profile", "/login", "/register", "/auth"}
	httpURL         = regexp.MustCompile(`(?i)^https?://`)
)

// Meta is what the root view (resources/views/app.html) renders.
type Meta struct {
	Title         string
	Description   string
	Canonical     string
	OgTitle       string
	OgDescription string
	OgImage       string
	OgType        string
	Noindex       bool
}

// Input overrides the defaults for one page. Empty fields keep the default.
// Canonical and OgImage may be site paths.
type Input struct {
	Title         string
	Description   string
	Canonical     string
	OgTitle       string
	OgDescription string
	OgImage       string
	OgType        string
	Noindex       *bool
}

// SiteURL is APP_URL without its trailing slash, or https://coders.mu.
func SiteURL(ctx context.Context) string {
	url := config.From(ctx).App.URL
	if !httpURL.MatchString(url) {
		url = canonicalHost
	}
	return strings.TrimSuffix(url, "/")
}

// CanonicalURL makes a site path absolute.
func CanonicalURL(ctx context.Context, path string) string {
	base := SiteURL(ctx)
	if path == "" || path == "/" {
		return base + "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return base + path
}

// Set computes the page's meta from the request path and input, and hands it
// to the root view.
func Set(r *web.Request, in Input) {
	path := r.URL.Path
	noindex := false
	for _, prefix := range noindexPrefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			noindex = true
		}
	}

	meta := Meta{
		Title:       siteName,
		Description: cmp.Or(in.Description, defaultSummary),
		Canonical:   CanonicalURL(r, path),
		OgType:      cmp.Or(in.OgType, "website"),
		Noindex:     noindex,
	}
	if in.Title != "" {
		meta.Title = in.Title + titleSuffix
	}
	if in.Canonical != "" {
		meta.Canonical = in.Canonical
		if !strings.HasPrefix(in.Canonical, "http") {
			meta.Canonical = CanonicalURL(r, in.Canonical)
		}
	}
	if in.OgImage != "" {
		meta.OgImage = in.OgImage
		if !strings.HasPrefix(in.OgImage, "http") {
			meta.OgImage = SiteURL(r) + "/" + strings.TrimPrefix(in.OgImage, "/")
		}
	}
	meta.OgTitle = cmp.Or(in.OgTitle, meta.Title)
	meta.OgDescription = cmp.Or(in.OgDescription, meta.Description)
	if in.Noindex != nil {
		meta.Noindex = *in.Noindex
	}

	inertia.ViewData(r, "seo", meta)
}

// Defaults gives every page the default meta, so handlers only call Set when
// they have something to add, as the Adonis Inertia middleware does.
type Defaults struct{}

func (Defaults) Handle(r *web.Request, next web.Next) *web.Response {
	Set(r, Input{})
	return next(r)
}
