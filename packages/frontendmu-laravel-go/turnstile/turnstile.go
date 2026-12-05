// Package turnstile checks the Cloudflare Turnstile token that the forms which
// send email (registration, password reset) carry, so bots can't spend the
// mail quota.
package turnstile

import (
	"net/url"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/web"

	"app/services"
)

const verifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

// Failed is the message a form shows when its check doesn't pass.
const Failed = "Please complete the security check and try again."

// Passed reports whether token is a fresh Turnstile token for action, issued
// to this site's widget. Without TURNSTILE_SECRET_KEY every request passes.
func Passed(r *web.Request, token, action string) (bool, error) {
	secret := services.From(r).TurnstileSecret
	if secret == "" {
		return true, nil
	}
	if token == "" {
		return false, nil
	}
	type verdict struct {
		Success bool   `json:"success"`
		Action  string `json:"action"`
	}
	res, err := httpclient.Form(url.Values{"secret": {secret}, "response": {token}, "remoteip": {r.IP()}}).
		Timeout(5 * time.Second).
		PostJSON[verdict](r, verifyURL)
	if err != nil {
		return false, err
	}
	return res.Success && res.Action == action, nil
}
