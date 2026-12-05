// Package seo sets the <title>, description, canonical and Open Graph tags
// for crawlers, as app/utils/seo.ts does in the Adonis app, through Laravel
// Go's head package. Pages don't use server-side rendering, so these tags are
// all a crawler sees; the shared app.ts keeps them after hydration with
// Inertia's serverHead option.
package seo

import (
	"cmp"
	"context"
	"regexp"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/head"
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

// Set merges the page's tags, computed from the request path and input, into
// its head.
func Set(r *web.Request, in Input) {
	merge(r, in, true)
}

// merge works out the page's tags the way app/utils/seo.ts does. A canonical
// link (and og:url) is merged only when withCanonical is set, because a head
// layer can't take one away: a page that turns out to be missing (noindex)
// must not inherit the canonical of the URL it was asked for.
func merge(r *web.Request, in Input, withCanonical bool) {
	path := r.URL.Path
	noindex := false
	for _, prefix := range noindexPrefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			noindex = true
		}
	}
	if in.Noindex != nil {
		noindex = *in.Noindex
	}

	title := siteName
	if in.Title != "" {
		title = in.Title + titleSuffix
	}
	description := cmp.Or(in.Description, defaultSummary)
	h := head.Head{
		Title:         title,
		TitleTemplate: "%s",
		Description:   description,
		Type:          cmp.Or(in.OgType, "website"),
		SiteName:      siteName,
		TwitterCard:   "summary",
		Meta: map[string]string{
			"og:title":       cmp.Or(in.OgTitle, title),
			"og:description": cmp.Or(in.OgDescription, description),
		},
	}
	if noindex {
		h.Robots = "noindex,follow"
	} else if withCanonical {
		canonical := CanonicalURL(r, path)
		if in.Canonical != "" {
			canonical = in.Canonical
			if !strings.HasPrefix(in.Canonical, "http") {
				canonical = CanonicalURL(r, in.Canonical)
			}
		}
		h.Canonical = head.CanonicalURL(canonical)
		h.Meta["og:url"] = canonical
	}
	if in.OgImage != "" {
		image := in.OgImage
		if !strings.HasPrefix(in.OgImage, "http") {
			image = SiteURL(r) + "/" + strings.TrimPrefix(in.OgImage, "/")
		}
		h.Images = []head.Image{{URL: image}}
		h.TwitterCard = "summary_large_image"
	}

	head.Merge(r, h)
}

// Defaults gives every page the default tags, as the Adonis Inertia middleware
// does, except the canonical link: each public page's handler calls Set, which
// adds it.
type Defaults struct{}

func (Defaults) Handle(r *web.Request, next web.Next) *web.Response {
	merge(r, Input{}, false)
	return next(r)
}
