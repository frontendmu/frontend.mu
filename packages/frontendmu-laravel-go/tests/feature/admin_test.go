package feature_test

import (
	"net/url"
	"testing"

	"app/models"
	"app/tests"
)

func TestADeniedAdminVisitGoesBackButNotToASignInForm(t *testing.T) {
	client := tests.New(t)
	ada := createUser(t, client, models.User{Name: "Ada", Email: new("ada@example.test")})
	// A POST, since Inertia first compares asset versions on a GET.
	visit := client.ActingAs(&ada).WithHeader("X-Inertia", "true")

	visit.From("/meetups").Post("/admin/events", url.Values{}).AssertRedirect("/meetups")
	// Signing in or up to reach /admin leads there with that form as the referer.
	visit.From("/login").Post("/admin/events", url.Values{}).AssertRedirect("/")
	visit.From("/register?next=/admin").Post("/admin/events", url.Values{}).AssertRedirect("/")
	visit.Post("/admin/events", url.Values{}).AssertRedirect("/")
}
