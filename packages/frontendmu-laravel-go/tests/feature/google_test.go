package feature_test

import (
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/passwords"
	"app/tests"
)

func googleClient(t *testing.T) *laraveltest.Client {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"GOOGLE_CLIENT_ID":     "test-client",
		"GOOGLE_CLIENT_SECRET": "test-secret",
	}))
	err := db.Table("roles").Insert(client.Context(), db.Values{"name": "member", "created_at": "2026-01-01 00:00:00"})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func googleProfile(id, email string) *social.Profile {
	return &social.Profile{ID: id, Name: "Ada Lovelace", Email: email, EmailVerified: true, Avatar: "https://lh3.googleusercontent.com/ada"}
}

func TestGoogleSignUpCreatesAMember(t *testing.T) {
	client := googleClient(t)

	client.FakeSocial(social.Google, googleProfile("google-1", "ada@example.test")).
		Get("/auth/google/callback").
		AssertRedirect("/").
		AssertSessionHas("success", "Welcome back, Ada Lovelace!")

	client.AssertDatabaseHas("users", db.Values{
		"email":      "ada@example.test",
		"google_id":  "google-1",
		"role":       "member",
		"avatar_url": "https://lh3.googleusercontent.com/ada",
		"password":   nil,
	})
	user, err := model.Query[models.User]().WhereEq("email", "ada@example.test").With("roles").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(user.Roles) != 1 || user.Roles[0].Name != "member" {
		t.Errorf("roles = %v, want [member]", user.Roles)
	}
	client.Get("/profile").AssertOK()
}

func TestGoogleLinksAnUnclaimedAccount(t *testing.T) {
	for _, tc := range []struct{ name, email, hd string }{
		{"gmail address", "speaker@gmail.com", ""},
		{"Workspace address", "speaker@company.test", "company.test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := googleClient(t)
			speaker := createUser(t, client, models.User{Name: "Imported Speaker", Email: &tc.email, Role: "viewer"})
			profile := googleProfile("google-2", tc.email)
			profile.Raw = map[string]any{"hd": tc.hd}

			client.FakeSocial(social.Google, profile).
				Get("/auth/google/callback").
				AssertRedirect("/")

			client.AssertDatabaseHas("users", db.Values{"id": speaker.ID, "google_id": "google-2", "name": "Imported Speaker"})
			client.AssertDatabaseHas("user_roles", db.Values{"user_id": speaker.ID})
		})
	}
}

// An address Google doesn't host may have changed owners since Google verified
// it, and an account already linked to one Google identity keeps it.
func TestGoogleDoesNotClaimAccountsItCannotVouchFor(t *testing.T) {
	for _, tc := range []struct {
		name, email string
		googleID    *string
	}{
		{"address Google doesn't host", "speaker@example.test", nil},
		{"linked to another Google account", "speaker@gmail.com", new("google-original")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := googleClient(t)
			speaker := createUser(t, client, models.User{Name: "Imported Speaker", Email: &tc.email, GoogleID: tc.googleID, Role: "viewer"})

			client.FakeSocial(social.Google, googleProfile("google-2", tc.email)).
				Get("/auth/google/callback").
				AssertRedirect("/login")

			client.AssertDatabaseHas("users", db.Values{"id": speaker.ID, "google_id": tc.googleID})
			client.Get("/profile").AssertRedirect("/login")
		})
	}
}

func TestGoogleRefusesAnAccountThatHasAPassword(t *testing.T) {
	client := googleClient(t)
	email := "member@example.test"
	hashed, err := passwords.Make(client.Context(), "member-pass-1234")
	if err != nil {
		t.Fatal(err)
	}
	member := createUser(t, client, models.User{Name: "Password Member", Email: &email, Password: &hashed, Role: "member"})

	client.FakeSocial(social.Google, googleProfile("google-3", email)).
		Get("/auth/google/callback").
		AssertRedirect("/login")

	client.AssertDatabaseHas("users", db.Values{"id": member.ID, "google_id": nil})
	client.Get("/profile").AssertRedirect("/login")
}
