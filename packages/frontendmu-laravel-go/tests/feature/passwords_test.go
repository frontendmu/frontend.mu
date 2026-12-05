package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/models"
	"app/passwords"
	"app/tests"
)

// The seeded superadmin's hash from packages/frontendmu-adonis/database/db.local.sqlite3,
// written by the Adonis scrypt driver for "password1234".
const adonisHash = "$scrypt$n=16384,r=8,p=1$uTLJDAO6u8MBDaZNk1bAzA$lrTGrYLc8jw+o8K8QutLf/cc9tMykF44RzE4xdlx2gOZewleT8xir7wSIgBFdbHWGv0QnhDdy9obDWqLg4Gcmg"

func TestImportedScryptHashesLogInAndBecomeBcrypt(t *testing.T) {
	client := tests.New(t)
	email := "adonis@example.test"
	user := createUser(t, client, models.User{Name: "Adonis Member", Email: &email, Password: new(adonisHash)})

	client.Post("/login", url.Values{"email": {email}, "password": {"wrong-password"}}).AssertInvalidMessage("login", "Invalid credentials")
	client.Get("/profile").AssertRedirect("/login")

	// Back to /profile, which sent the guest to log in.
	client.Post("/login", url.Values{"email": {email}, "password": {"password1234"}}).AssertRedirect("/profile")
	client.Get("/profile").AssertOK()

	upgraded, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(*upgraded.Password, "$2y$") || !passwords.Check("password1234", *upgraded.Password) {
		t.Fatalf("password = %q, want a bcrypt hash of the same password", *upgraded.Password)
	}
	client.NewBrowser().Post("/login", url.Values{"email": {email}, "password": {"password1234"}}).AssertRedirect("/")
}

func TestPasswordReset(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	email := "adonis@example.test"
	createUser(t, client, models.User{Name: "Adonis Member", Email: &email, Password: new(adonisHash)})

	// Unknown emails get the same answer and no mail.
	client.Post("/forgot-password", url.Values{"email": {"nobody@example.test"}}).
		AssertRedirect("/").
		AssertSessionHas("success", "If that email has an account, we've sent it a reset link.")
	if sent := emails.Queued[auth.ResetPasswordEmail](); len(sent) != 0 {
		t.Fatalf("queued %d reset emails for an unknown address", len(sent))
	}

	client.Post("/forgot-password", url.Values{"email": {email}}).
		AssertSessionHas("success", "If that email has an account, we've sent it a reset link.")
	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.Get(link.RequestURI()).AssertInertia("auth/reset-password").AssertProp("expired", false).AssertProp("email", email)
	client.Get("/reset-password/not-the-token?email="+url.QueryEscape(email)).AssertProp("expired", true)

	reset := url.Values{"token": {token}, "email": {email}, "password": {"brand-new-pass-1"}, "password_confirmation": {"brand-new-pass-1"}}
	client.Post("/reset-password", reset).
		AssertRedirect("/login").
		AssertSessionHas("success", "Your password has been reset. Sign in with it.")
	// The link works once.
	client.Post("/reset-password", reset).AssertInvalidMessage("email", "This password reset token is invalid.")

	client.Post("/login", url.Values{"email": {email}, "password": {"password1234"}}).AssertInvalidMessage("login", "Invalid credentials")
	client.Post("/login", url.Values{"email": {email}, "password": {"brand-new-pass-1"}}).AssertRedirect("/")
	client.Get("/forgot-password").AssertRedirect("/")
}

// Production offers resets only once mail really goes out.
func TestPasswordResetsWaitForRealMailInProduction(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production", "APP_URL": "http://example.com", "MAIL_MAILER": "log"}))
	client.Get("/forgot-password").AssertNotFound()
	client.Get("/login").AssertProp("auth.providers.passwordReset", false)

	client = tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production", "APP_URL": "http://example.com", "MAIL_MAILER": "resend", "RESEND_API_KEY": "re_test"}))
	client.Get("/forgot-password").AssertOK()
	client.Get("/login").AssertProp("auth.providers.passwordReset", true)
}
