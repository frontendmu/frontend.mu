package feature_test

import (
	"net/url"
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

func createUser(t *testing.T, client *laraveltest.Client, user models.User) models.User {
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	return user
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
	client := googleClient(t)
	email := "speaker@example.test"
	speaker := createUser(t, client, models.User{Name: "Imported Speaker", Email: &email, Role: "viewer"})

	client.FakeSocial(social.Google, googleProfile("google-2", email)).
		Get("/auth/google/callback").
		AssertRedirect("/")

	client.AssertDatabaseHas("users", db.Values{"id": speaker.ID, "google_id": "google-2", "name": "Imported Speaker"})
	client.AssertDatabaseHas("user_roles", db.Values{"user_id": speaker.ID})
}

func TestGoogleRefusesAnAccountThatHasAPassword(t *testing.T) {
	client := googleClient(t)
	email := "member@example.test"
	hashed, err := passwords.Make("member-pass-1234")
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

func TestAdonisScryptHashesLogIn(t *testing.T) {
	client := tests.New(t)
	email := "adonis@example.test"
	// The seeded superadmin's hash from packages/frontendmu-adonis/database/db.local.sqlite3,
	// written by the Adonis scrypt driver for "password1234".
	hashed := "$scrypt$n=16384,r=8,p=1$uTLJDAO6u8MBDaZNk1bAzA$lrTGrYLc8jw+o8K8QutLf/cc9tMykF44RzE4xdlx2gOZewleT8xir7wSIgBFdbHWGv0QnhDdy9obDWqLg4Gcmg"
	createUser(t, client, models.User{Name: "Adonis Member", Email: &email, Password: &hashed, Role: "member"})

	client.Post("/login", url.Values{"email": {email}, "password": {"wrong-password"}}).AssertInvalidMessage("login", "Invalid credentials")
	client.Get("/profile").AssertRedirect("/login")

	client.Post("/login", url.Values{"email": {email}, "password": {"password1234"}}).AssertRedirect("/")
	client.Get("/profile").AssertOK()
}

func TestNewPasswordsStayReadableByAdonis(t *testing.T) {
	hashed, err := passwords.Make("new-password-1234")
	if err != nil {
		t.Fatal(err)
	}
	if !passwords.Check("new-password-1234", hashed) || passwords.Check("other-password", hashed) {
		t.Fatalf("Check(%q) disagrees with Make", hashed)
	}
}
