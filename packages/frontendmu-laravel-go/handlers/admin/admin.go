// Package admin is the back office: the dashboard here, and one package per
// resource below it. Each handler checks its own ability, as the Adonis
// controllers do with bouncer.
package admin

import (
	"errors"
	"net/http"
	"net/url"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// Authorize returns nil when the user may act. A denied Inertia visit goes
// back with a flash error, as the Adonis exception handler does; anything
// else gets the denial's 403.
func Authorize(r *web.Request, ability auth.Ability[models.User]) *web.Response {
	err := auth.Authorize(r, ability)
	if err == nil {
		return nil
	}
	if denial := (*auth.Denial)(nil); errors.As(err, &denial) && r.Header.Get("X-Inertia") != "" {
		back := web.Back()
		if !canGoBack(r) {
			back = web.Redirect("/")
		}
		return back.With("error", "You are not authorized to perform this action.")
	}
	return web.Fail(err)
}

// canGoBack reports whether a denied visit has a page to return to. Signing in
// or up can lead here, and going back to that form would look as if it had
// failed. A page that denies its own reload would redirect to itself forever.
func canGoBack(r *web.Request) bool {
	from, err := url.Parse(r.Referer())
	if err != nil {
		return false
	}
	switch from.Path {
	case "", "/login", "/register":
		return false
	}
	return r.Method != http.MethodGet || from.Path != r.URL.Path
}

func Dashboard(r *web.Request) *web.Response {
	if denied := Authorize(r, policies.AccessAdmin()); denied != nil {
		return denied
	}

	events := map[string]int{}
	var err error
	if events["total"], err = model.Query[models.Event]().Count(r); err != nil {
		return web.Fail(err)
	}
	for _, status := range []string{"published", "draft", "cancelled"} {
		if events[status], err = model.Query[models.Event]().WhereEq("status", status).Count(r); err != nil {
			return web.Fail(err)
		}
	}
	users, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	speakers, err := db.Table("event_session_user").CountDistinct(r, "user_id")
	if err != nil {
		return web.Fail(err)
	}
	sponsors, err := model.Query[models.Sponsor]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/index", inertia.Props{
		"stats": map[string]any{"events": events, "users": users, "speakers": speakers, "sponsors": sponsors},
	})
}
