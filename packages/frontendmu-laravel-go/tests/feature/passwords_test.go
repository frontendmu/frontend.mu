package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/passwords"
	"app/tests"
)

// The seeded superadmin's hash from packages/frontendmu-adonis/database/db.local.sqlite3,
// written by the Adonis scrypt driver for "password1234".
const adonisHash = "$scrypt$n=16384,r=8,p=1$uTLJDAO6u8MBDaZNk1bAzA$lrTGrYLc8jw+o8K8QutLf/cc9tMykF44RzE4xdlx2gOZewleT8xir7wSIgBFdbHWGv0QnhDdy9obDWqLg4Gcmg"

func TestAdonisScryptHashesLogIn(t *testing.T) {
	client := tests.New(t)
	email := "adonis@example.test"
	user := createUser(t, client, models.User{Name: "Adonis Member", Email: &email, Password: new(adonisHash), Role: "member"})

	client.Post("/login", url.Values{"email": {email}, "password": {"wrong-password"}}).AssertInvalidMessage("login", "Invalid credentials")
	client.Get("/profile").AssertRedirect("/login")

	client.Post("/login", url.Values{"email": {email}, "password": {"password1234"}}).AssertRedirect("/")
	client.Get("/profile").AssertOK()
	// Without PASSWORD_HASHER=bcrypt the hash stays one Adonis can check.
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "password": adonisHash})
}

func TestNewPasswordsStayReadableByAdonis(t *testing.T) {
	hashed, err := passwords.Make(tests.New(t).Context(), "new-password-1234")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hashed, "$scrypt$") || !passwords.Check("new-password-1234", hashed) || passwords.Check("other-password", hashed) {
		t.Fatalf("Make = %q, want a scrypt hash Check agrees with", hashed)
	}
}

func TestBcryptReplacesScryptAtLogin(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"PASSWORD_HASHER": "bcrypt"}))
	email := "adonis@example.test"
	user := createUser(t, client, models.User{Name: "Adonis Member", Email: &email, Password: new(adonisHash), Role: "member"})

	client.Post("/login", url.Values{"email": {email}, "password": {"password1234"}}).AssertRedirect("/")

	upgraded, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(*upgraded.Password, "$2y$") || !passwords.Check("password1234", *upgraded.Password) {
		t.Fatalf("password = %q, want a bcrypt hash of the same password", *upgraded.Password)
	}

	client.NewBrowser().Post("/login", url.Values{"email": {email}, "password": {"password1234"}}).AssertRedirect("/")
	hashed, err := passwords.Make(client.Context(), "new-password-1234")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hashed, "$2y$") {
		t.Errorf("Make = %q, want bcrypt", hashed)
	}
}
