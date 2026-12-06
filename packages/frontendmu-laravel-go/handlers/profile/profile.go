// Package profile shows and updates the signed-in member's profile.
package profile

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rbac"
	"app/transform"
)

// User is UserTransformer's forProfile variant.
type User struct {
	ID             string      `json:"id"`
	Name           string      `json:"name"`
	Email          *string     `json:"email"`
	GithubUsername *string     `json:"githubUsername"`
	AvatarURL      *string     `json:"avatarUrl"`
	Bio            *string     `json:"bio"`
	LinkedinURL    *string     `json:"linkedinUrl"`
	TwitterURL     *string     `json:"twitterUrl"`
	WebsiteURL     *string     `json:"websiteUrl"`
	Roles          []rbac.Role `json:"roles"`
	Phone          *string     `json:"phone"`
	MealPreference *string     `json:"mealPreference"`
	ContactMethod  *string     `json:"contactMethod"`
}

type rsvpMeetup struct {
	ID     string `json:"id"`
	Slug   string `json:"slug"`
	Title  string `json:"title"`
	Date   string `json:"date"`
	Status string `json:"status"`
}

func Show(r *web.Request) *web.Response {
	user, err := model.Query[models.User]().
		WhereEq("id", models.CurrentUser(r).ID).
		With("roles").
		WithQuery("rsvps", func(q *model.Builder[models.Rsvp]) *model.Builder[models.Rsvp] {
			return q.With("event").OrderByDesc("created_at")
		}).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	roles := make([]rbac.Role, len(user.Roles))
	for i, role := range user.Roles {
		roles[i] = rbac.Role{ID: role.ID, Name: role.Name}
	}
	meetups := []rsvpMeetup{}
	for _, rsvp := range user.Rsvps {
		if e := rsvp.Event; e != nil {
			meetups = append(meetups, rsvpMeetup{ID: e.ID, Slug: e.Slug, Title: e.Title, Date: transform.ShortDate(e.EventDate), Status: rsvp.Status})
		}
	}

	return inertia.Render("profile", inertia.Props{
		"user": User{
			ID:             user.ID,
			Name:           user.Name,
			Email:          user.Email,
			GithubUsername: user.GithubUsername,
			AvatarURL:      user.Avatar(),
			Bio:            user.Bio,
			LinkedinURL:    user.LinkedinURL,
			TwitterURL:     user.TwitterURL,
			WebsiteURL:     user.WebsiteURL,
			Roles:          roles,
			Phone:          user.Phone,
			MealPreference: user.MealPreference,
			ContactMethod:  user.ContactMethod,
		},
		"rsvpMeetups": meetups,
	})
}

// UpdateProfile holds the profile form. Empty optional fields arrive as nil
// (Laravel converts empty strings), which clears the column.
type UpdateProfile struct {
	Name           string  `json:"name"`
	GithubUsername *string `json:"githubUsername"`
	Bio            *string `json:"bio"`
	LinkedinURL    *string `json:"linkedinUrl"`
	TwitterURL     *string `json:"twitterUrl"`
	WebsiteURL     *string `json:"websiteUrl"`
	Phone          *string `json:"phone"`
	MealPreference *string `json:"mealPreference"`
	ContactMethod  *string `json:"contactMethod"`
}

func (f *UpdateProfile) Rules() validation.Rules {
	byPhone := f.ContactMethod != nil && *f.ContactMethod == "phone"
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.GithubUsername, rule.Max(100)),
		rule.Field(&f.Bio, rule.Max(2000)),
		rule.Field(&f.LinkedinURL, rule.URL, rule.Max(500)),
		rule.Field(&f.TwitterURL, rule.URL, rule.Max(500)),
		rule.Field(&f.WebsiteURL, rule.URL, rule.Max(500)),
		rule.Field(&f.Phone, append([]validation.Rule{rule.When(byPhone, rule.Required)}, models.PhoneRules...)...),
		rule.Field(&f.MealPreference, rule.In(models.Meals...)),
		rule.Field(&f.ContactMethod, rule.In(models.ContactMethods...)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, models.CurrentUser(r), db.Values{
		"name":            form.Name,
		"github_username": form.GithubUsername,
		"bio":             form.Bio,
		"linkedin_url":    form.LinkedinURL,
		"twitter_url":     form.TwitterURL,
		"website_url":     form.WebsiteURL,
		"phone":           form.Phone,
		"meal_preference": form.MealPreference,
		"contact_method":  form.ContactMethod,
	}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/profile").With("success", "Profile updated successfully!")
}
