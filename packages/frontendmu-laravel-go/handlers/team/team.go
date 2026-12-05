package team

import (
	"cmp"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/httpclient"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/speakers"
	"app/models"
	"app/seo"
	"app/services"
	"app/transform"
)

type member struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Role     string  `json:"role"`
	ImageURL *string `json:"imageUrl"`
	Linkedin *string `json:"linkedin"`
}

func members(r *web.Request, column, defaultRole string) ([]member, error) {
	users, err := model.Query[models.User]().WhereEq(column, true).OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}
	out := make([]member, len(users))
	for i, u := range users {
		role := defaultRole
		if u.Title != nil {
			role = cmp.Or(*u.Title, defaultRole)
		}
		out[i] = member{ID: u.ID, Name: u.Name, Role: role, ImageURL: u.Avatar(), Linkedin: u.LinkedinURL}
	}
	return out, nil
}

// contributors reads the GitHub contributors list. Production fetches the
// latest copy from GitHub, for at most three seconds and only while the
// visitor waits; anything else falls back to the bundled database/data copy.
func contributors(r *web.Request) (json.RawMessage, error) {
	if config.From(r).App.Env == config.Production {
		res, err := httpclient.Timeout(3*time.Second).Get(r, services.From(r).ContributorsURL)
		if err == nil && res.Status == http.StatusOK && json.Valid(res.Body) {
			return res.Body, nil
		}
	}
	return os.ReadFile("database/data/contributors.json")
}

func Show(r *web.Request) *web.Response {
	seo.Set(r, seo.Input{
		Title:       "Team",
		Description: "The organizers and community members who keep coders.mu meetups going, plus the contributors behind the open-source site itself.",
		Canonical:   "/team",
	})

	organizers, err := members(r, "is_organizer", "Organizer")
	if err != nil {
		return web.Fail(err)
	}
	community, err := members(r, "is_community_member", "Community Member")
	if err != nil {
		return web.Fail(err)
	}
	contributors, err := contributors(r)
	if err != nil {
		return web.Fail(err)
	}
	speakerList, err := speakers.All(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("team", inertia.Props{
		"organizers":       organizers,
		"communityMembers": community,
		"speakers":         transform.Speakers(speakerList),
		"contributors":     contributors,
	})
}
