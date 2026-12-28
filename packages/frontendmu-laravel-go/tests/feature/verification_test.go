package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

var newcomer = url.Values{
	"name": {"New Member"}, "email": {"newcomer@example.test"},
	"password": {"newcomer-pass-1"}, "confirm_password": {"newcomer-pass-1"},
}

func TestNewMembersVerifyTheirEmailBeforeTheyRsvp(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	event := createEvent(t, client, models.Event{SeatsAvailable: new(int64(10)), AcceptingRsvp: true})

	client.Post("/register", newcomer).
		AssertRedirect("/").
		AssertSessionHas("success", "Account created successfully! Check your inbox to verify your email.")
	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want 1", len(sent))
	}

	client.Get("/").AssertProp("auth.user.mustVerifyEmail", true)
	client.Get("/email/verify").AssertInertia("auth/verify-email").AssertProp("email", "newcomer@example.test")
	client.PostJSON("/api/events/"+event.ID+"/rsvp", map[string]any{"meal": "veg", "contactMethod": "phone", "phone": "+230 5123 4567"}).
		AssertStatus(http.StatusForbidden).
		AssertJSONPath("code", "EMAIL_UNVERIFIED")

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(link.RequestURI()).AssertRedirect("/").AssertSessionHas("success", "Your email is verified. Thanks!")

	client.Get("/").AssertProp("auth.user.mustVerifyEmail", false)
	client.Get("/email/verify").AssertRedirect("/")
	client.PostJSON("/api/events/"+event.ID+"/rsvp", map[string]any{"meal": "veg", "contactMethod": "phone", "phone": "+230 5123 4567"}).
		AssertCreated().
		AssertJSONPath("rsvp.status", "confirmed")
}

func TestAVerificationLinkOpenedLoggedOutResumesAfterLogin(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.Post("/register", newcomer)
	client.Post("/logout", nil)
	link, err := url.Parse(emails.Queued[auth.VerificationEmail]()[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.Get(link.RequestURI()).AssertRedirect("/login")
	client.Post("/login", url.Values{"email": {"newcomer@example.test"}, "password": {"newcomer-pass-1"}}).
		AssertRedirect(link.RequestURI())
	client.Get(link.RequestURI()).AssertRedirect("/")
	client.Get("/").AssertProp("auth.user.mustVerifyEmail", false)
}

func TestATamperedVerificationLinkLeadsBackToTheNotice(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.Post("/register", newcomer)

	link, err := url.Parse(emails.Queued[auth.VerificationEmail]()[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	query := link.Query()
	query.Set("signature", query.Get("signature")+"00")
	link.RawQuery = query.Encode()

	client.Get(link.RequestURI()).AssertRedirect("/email/verify")
	client.Get("/").AssertProp("auth.user.mustVerifyEmail", true)
}

func TestAPasswordResetVerifiesTheEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.Post("/register", newcomer)
	client.Post("/logout", nil)

	client.Post("/forgot-password", url.Values{"email": {"newcomer@example.test"}})
	link, err := url.Parse(emails.Queued[auth.ResetPasswordEmail]()[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.Post("/reset-password", url.Values{
		"token": {link.Path[len("/reset-password/"):]}, "email": {"newcomer@example.test"},
		"password": {"another-pass-12"}, "password_confirmation": {"another-pass-12"},
	}).AssertRedirect("/login")

	user, err := model.Query[models.User]().WhereEq("email", "newcomer@example.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.EmailVerifiedAt == nil {
		t.Fatal("email_verified_at is still empty after the reset")
	}
}

// Production without a real mailer can't send links, so it asks for none.
func TestNoVerificationWhileProductionWritesMailToTheLog(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production", "APP_URL": "http://example.com", "MAIL_MAILER": "log"}))
	emails := mailtest.New(client)
	event := createEvent(t, client, models.Event{SeatsAvailable: new(int64(10)), AcceptingRsvp: true})

	client.Post("/register", newcomer).AssertSessionHas("success", "Account created successfully!")
	if sent := emails.Queued[auth.VerificationEmail](); len(sent) != 0 {
		t.Fatalf("queued %d verification emails, want none", len(sent))
	}
	client.Get("/").AssertProp("auth.user.mustVerifyEmail", false)
	client.PostJSON("/api/events/"+event.ID+"/rsvp", map[string]any{"meal": "veg", "contactMethod": "email"}).AssertCreated()
}
