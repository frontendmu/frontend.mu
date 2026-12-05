// Package security holds the response headers and URL canonicalisation the
// Adonis app gets from @adonisjs/shield and its canonical URL middleware.
package security

import (
	"crypto/rand"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"go.laravel.com/vite"
	"go.laravel.com/web"
)

const contentSecurityPolicy = "default-src 'self';" +
	// Cloudflare Turnstile (registration, password reset) loads its script
	// and runs its challenge in a frame from challenges.cloudflare.com.
	"script-src 'self' 'nonce-%s' https://challenges.cloudflare.com;" +
	"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com;" +
	"img-src 'self' data: blob: https://avatars.githubusercontent.com https://github.com https://lh3.googleusercontent.com https://cdn.jsdelivr.net https://images.weserv.nl https://cdn.coders.mu;" +
	"font-src 'self' https://fonts.gstatic.com;" +
	// Presigned PUTs go straight to the R2 endpoint.
	"connect-src 'self' https://fonts.googleapis.com https://fonts.gstatic.com https://*.r2.cloudflarestorage.com;" +
	"frame-src https://challenges.cloudflare.com;object-src 'none';base-uri 'self';form-action 'self'"

// Headers sets the CSP (with a per-request nonce for the root view's inline
// script and Vite tags), frame, HSTS and sniffing headers.
type Headers struct{}

func (Headers) Handle(r *web.Request, next web.Next) *web.Response {
	nonce := rand.Text()
	res := next(r.WithContext(vite.WithCSPNonce(r.Context(), nonce)))

	return res.
		WithHeader("Content-Security-Policy", strings.Replace(contentSecurityPolicy, "%s", nonce, 1)).
		WithHeader("X-Frame-Options", "DENY").
		WithHeader("Strict-Transport-Security", "max-age=15552000").
		WithHeader("X-Content-Type-Options", "nosniff")
}

var trackingParam = regexp.MustCompile(`(?i)^(utm_[a-z_]+|fbclid|gclid|mc_[a-z0-9_]+|ref|trk)$`)

// CanonicalURL 301-redirects page GETs to their canonical form, so crawlers and
// shares converge on one URL: no trailing slash (except "/") and no tracking
// parameters. Inertia visits, /api/ and /auth/ (OAuth callbacks) are left alone.
type CanonicalURL struct{}

func (CanonicalURL) Handle(r *web.Request, next web.Next) *web.Response {
	// The kernel trims trailing slashes from r.URL, so read the URI as sent.
	sent, err := url.ParseRequestURI(r.RequestURI)
	if err != nil || r.Method != http.MethodGet || r.Header.Get("X-Inertia") != "" ||
		strings.HasPrefix(sent.Path, "/api/") || strings.HasPrefix(sent.Path, "/auth/") {
		return next(r)
	}
	path := sent.Path

	canonicalPath := path
	if len(path) > 1 && strings.HasSuffix(path, "/") {
		canonicalPath = strings.TrimRight(path, "/")
	}

	query := sent.RawQuery
	dropped := false
	if query != "" {
		params, _ := url.ParseQuery(query)
		kept := url.Values{}
		// Keep the original order of the parameters that stay.
		var order []string
		for _, pair := range strings.Split(query, "&") {
			key, _ := url.QueryUnescape(strings.SplitN(pair, "=", 2)[0])
			if trackingParam.MatchString(key) {
				dropped = true
				continue
			}
			if _, seen := kept[key]; !seen {
				order = append(order, key)
				kept[key] = params[key]
			}
		}
		query = encodeInOrder(kept, order)
	}

	// A decoded path like //example.org (sent as /%2Fexample.org) or
	// /\example.org would make the Location point at another site.
	if !dropped && canonicalPath == path || strings.HasPrefix(canonicalPath, "//") || strings.HasPrefix(canonicalPath, `/\`) {
		return next(r)
	}
	target := canonicalPath
	if query != "" {
		target += "?" + query
	}
	return web.Redirect(target).WithStatus(http.StatusMovedPermanently)
}

// encodeInOrder encodes like URLSearchParams.toString: keys in their original
// order, spaces as "+".
func encodeInOrder(values url.Values, order []string) string {
	var parts []string
	for _, key := range order {
		for _, value := range values[key] {
			parts = append(parts, url.QueryEscape(key)+"="+url.QueryEscape(value))
		}
	}
	return strings.Join(parts, "&")
}
