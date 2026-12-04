// Package speakers lists and adds speakers in the back office. A speaker is a
// user who is on at least one session.
package speakers

import (
	"context"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/models"
	"app/policies"
	"app/transform"
)

func Index(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.AccessAdmin()); denied != nil {
		return denied
	}
	speakers, err := model.Query[models.User]().Has("sessions").With("sessions.event").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("admin/speakers/index", inertia.Props{"speakers": transform.AdminSpeakers(speakers)})
}

func Create(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.CreateSpeaker()); denied != nil {
		return denied
	}
	return inertia.Render("admin/speakers/create", inertia.Props{})
}

type SpeakerForm struct {
	Name           string  `json:"name"`
	Email          *string `json:"email"`
	GithubUsername *string `json:"githubUsername"`
	Bio            *string `json:"bio"`
	LinkedinURL    *string `json:"linkedinUrl"`
	TwitterURL     *string `json:"twitterUrl"`
	WebsiteURL     *string `json:"websiteUrl"`
	Featured       bool    `json:"featured"`
}

func (f *SpeakerForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Email),
		rule.Field(&f.GithubUsername, rule.Max(100)),
		rule.Field(&f.Bio, rule.Max(2000)),
		rule.Field(&f.LinkedinURL, rule.URL),
		rule.Field(&f.TwitterURL, rule.URL),
		rule.Field(&f.WebsiteURL, rule.URL),
	)
}

// Store adds a speaker as a member without a password, who can later claim
// the account by signing in with Google.
func Store(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.CreateSpeaker()); denied != nil {
		return denied
	}
	form, err := r.Validate[SpeakerForm]()
	if err != nil {
		return web.Fail(err)
	}

	speaker := models.User{
		Name:           form.Name,
		Email:          form.Email,
		GithubUsername: form.GithubUsername,
		Bio:            form.Bio,
		LinkedinURL:    form.LinkedinURL,
		TwitterURL:     form.TwitterURL,
		WebsiteURL:     form.WebsiteURL,
		Featured:       form.Featured,
		Role:           "member",
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &speaker); err != nil {
			return err
		}
		return models.AttachMemberRole(ctx, &speaker)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/users/"+speaker.ID+"/edit").With("success", "Speaker created successfully!")
}

// Destroy takes the speaker off every session; the user account stays.
func Destroy(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.DeleteSpeaker()); denied != nil {
		return denied
	}
	speaker, err := model.FromRoute[models.User](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	if speaker.ID == models.CurrentUser(r).ID {
		return web.Text("You cannot remove yourself from speakers.").WithStatus(http.StatusBadRequest)
	}
	if _, err := db.Table("session_speakers").WhereEq("speaker_id", speaker.ID).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/speakers").With("success", "Speaker removed from all sessions successfully!")
}
