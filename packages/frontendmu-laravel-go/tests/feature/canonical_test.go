package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"app/tests"
)

func TestCanonicalRedirectsStayOnTheSite(t *testing.T) {
	client := tests.New(t).WithoutRedirects()

	client.Get("/about/?utm_source=newsletter").AssertRedirect("/about")

	for _, path := range []string{"/%2Fexample.org/?utm_source=x", "/%5Cexample.org/?utm_source=x"} {
		res := client.Get(path)
		if location := res.Header.Get("Location"); strings.HasPrefix(location, "//") || strings.HasPrefix(location, `/\`) {
			t.Errorf("GET %s redirects to %q, off the site", path, location)
		}
		if res.Status == http.StatusMovedPermanently {
			t.Errorf("GET %s answers 301", path)
		}
	}
}
