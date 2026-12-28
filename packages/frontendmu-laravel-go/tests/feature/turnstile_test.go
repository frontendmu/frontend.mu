package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/tests"
	"app/turnstile"
)

func turnstileClient(t *testing.T, verdict map[string]any) (*laraveltest.Client, *httpclienttest.Fake) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TURNSTILE_SITE_KEY": "site-key", "TURNSTILE_SECRET_KEY": "secret-key"}))
	cloudflare := httpclienttest.New(client).Respond("challenges.cloudflare.com/turnstile/v0/siteverify", httpclienttest.JSON(verdict))
	return client, cloudflare
}

func withToken(form url.Values, token string) url.Values {
	out := url.Values{"cf-turnstile-response": {token}}
	for k, v := range form {
		out[k] = v
	}
	return out
}

func TestRegistrationNeedsAPassingTurnstileToken(t *testing.T) {
	cases := []struct {
		name    string
		verdict map[string]any
		token   string
		created bool
	}{
		{"missing token", map[string]any{"success": true, "action": "register"}, "", false},
		{"rejected token", map[string]any{"success": false}, "bad-token", false},
		{"token for another form", map[string]any{"success": true, "action": "forgot-password"}, "other-token", false},
		{"passing token", map[string]any{"success": true, "action": "register"}, "good-token", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, cloudflare := turnstileClient(t, tc.verdict)
			client.Get("/register").AssertProp("turnstileSiteKey", "site-key")

			res := client.Post("/register", withToken(newcomer, tc.token))
			if tc.created {
				res.AssertRedirect("/")
				client.AssertDatabaseHas("users", db.Values{"email": "newcomer@example.test"})
				cloudflare.AssertSent(func(req *httpclienttest.Request) bool {
					body := string(req.Body)
					return strings.Contains(body, "secret=secret-key") && strings.Contains(body, "response=good-token")
				})
				return
			}
			res.AssertInvalidMessage("form", turnstile.Failed)
			client.AssertDatabaseMissing("users", db.Values{"email": "newcomer@example.test"})
			if tc.token == "" {
				cloudflare.AssertSentCount(0)
			}
		})
	}
}

func TestForgotPasswordNeedsAPassingTurnstileToken(t *testing.T) {
	client, _ := turnstileClient(t, map[string]any{"success": false})
	client.Post("/forgot-password", url.Values{"email": {"someone@example.test"}, "cf-turnstile-response": {"bad-token"}}).
		AssertInvalidMessage("form", turnstile.Failed)
}

func TestRefusedTurnstileSecretIsReported(t *testing.T) {
	client, _ := turnstileClient(t, map[string]any{"success": false, "error-codes": []string{"invalid-input-secret"}})
	client.Post("/register", withToken(newcomer, "good-token")).
		AssertInvalidMessage("form", turnstile.Failed).
		AssertReported(turnstile.ErrSecretRefused)
	client.AssertDatabaseMissing("users", db.Values{"email": "newcomer@example.test"})
}

func TestTurnstileOutageRefusesTheForm(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TURNSTILE_SECRET_KEY": "secret-key"}))
	httpclienttest.New(client).Respond("challenges.cloudflare.com/*", httpclienttest.FailedConnection())
	client.Post("/register", withToken(newcomer, "good-token")).AssertInvalidMessage("form", turnstile.Failed)
	client.AssertDatabaseMissing("users", db.Values{"email": "newcomer@example.test"})
}
