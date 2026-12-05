// Package sponsors manages sponsors and their logos in the back office.
package sponsors

import (
	"context"
	"log/slog"
	"slices"

	"github.com/google/uuid"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/media"
	"app/models"
	"app/policies"
	"app/transform"
)

const keyPrefix = "sponsors/"

func Index(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.AccessAdmin()); denied != nil {
		return denied
	}
	status := r.URL.Query().Get("status")
	query := model.Query[models.Sponsor]().OrderBy("name")
	if slices.Contains([]string{"active", "inactive"}, status) {
		query = query.WhereEq("status", status)
	} else {
		status = "all"
	}
	sponsors, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("admin/sponsors/index", inertia.Props{"sponsors": transform.SponsorSummaries(sponsors), "statusFilter": status})
}

func Create(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.CreateSponsor()); denied != nil {
		return denied
	}
	return inertia.Render("admin/sponsors/create", inertia.Props{})
}

// SponsorForm arrives as multipart form data, because it can carry logo files.
type SponsorForm struct {
	Name          string      `json:"name"`
	Website       *string     `json:"website"`
	Description   *string     `json:"description"`
	LogoURL       *string     `json:"logoUrl"`
	LogomarkURL   *string     `json:"logomarkUrl"`
	LogoFile      *web.Upload `json:"logoFile"`
	LogomarkFile  *web.Upload `json:"logomarkFile"`
	ClearLogo     bool        `json:"clearLogo"`
	ClearLogomark bool        `json:"clearLogomark"`
	SponsorTypes  []string    `json:"sponsorTypes"`
	LogoBg        *string     `json:"logoBg"`
	Status        *string     `json:"status"`
}

func (f *SponsorForm) Rules() validation.Rules {
	logo := []validation.Rule{rule.File, rule.Extensions("svg", "png", "jpg", "jpeg", "webp"), rule.Max(2048)}
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Website, rule.URL),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.LogoFile, logo...),
		rule.Field(&f.LogomarkFile, logo...),
		rule.Field(&f.LogoBg, rule.Max(20)),
		rule.Field(&f.Status, rule.In("active", "inactive")),
	)
}

// A logoChange is what the form does to one logo: its new URL, whether this
// request stored that file, and the old URL it replaces.
type logoChange struct {
	url, replaced *string
	stored        bool
}

// changeLogo works out a logo's new URL: an uploaded file wins, then a typed
// URL, then the current one. Nothing is deleted yet.
func changeLogo(ctx context.Context, upload *web.Upload, typed, current *string, clear bool) (logoChange, error) {
	switch {
	case clear:
		return logoChange{replaced: current}, nil
	case upload != nil:
		name := uuid.NewString() + "." + upload.Extension()
		if _, err := upload.StoreAs(ctx, storage.Use(media.Disk), "sponsors", name); err != nil {
			return logoChange{url: current}, err
		}
		return logoChange{url: new(media.URL(ctx, keyPrefix+name)), replaced: current, stored: true}, nil
	case typed != nil && (current == nil || *typed != *current):
		return logoChange{url: typed, replaced: current}, nil
	}
	return logoChange{url: current}, nil
}

// save applies the form, including both logos, and persists the sponsor.
// Replaced logos are deleted only once it's saved; if anything fails, the
// files this request stored are removed and the old ones stay.
func save(r *web.Request, form *SponsorForm, sponsor *models.Sponsor, persist func(context.Context, *models.Sponsor) error) error {
	logo, err := changeLogo(r, form.LogoFile, form.LogoURL, sponsor.LogoURL, form.ClearLogo)
	if err != nil {
		return err
	}
	mark, err := changeLogo(r, form.LogomarkFile, form.LogomarkURL, sponsor.LogomarkURL, form.ClearLogomark)
	if err == nil {
		form.apply(sponsor, logo.url, mark.url)
		err = persist(r, sponsor)
	}
	if err != nil {
		for _, change := range []logoChange{logo, mark} {
			if change.stored {
				forget(r, change.url)
			}
		}
		return err
	}
	forget(r, logo.replaced)
	forget(r, mark.replaced)
	return nil
}

// forget deletes a logo this app stored. A failed delete is only logged: the
// database row is what counts.
func forget(ctx context.Context, url *string) {
	if url == nil {
		return
	}
	if key := media.KeyFromURL(ctx, *url, keyPrefix); key != "" {
		if err := storage.Use(media.Disk).Delete(ctx, key); err != nil {
			slog.ErrorContext(ctx, "deleting a sponsor logo failed", "key", key, "error", err)
		}
	}
}

// apply copies the form onto the sponsor, as the Adonis controller merges it.
func (f *SponsorForm) apply(s *models.Sponsor, logoURL, logomarkURL *string) {
	s.Name, s.Website, s.Description, s.LogoBg = f.Name, f.Website, f.Description, f.LogoBg
	s.LogoURL, s.LogomarkURL = logoURL, logomarkURL
	s.SponsorTypes = db.JSON[[]string]{V: f.SponsorTypes}
	if s.SponsorTypes.V == nil {
		s.SponsorTypes.V = []string{}
	}
	s.Status = "active"
	if f.Status != nil {
		s.Status = *f.Status
	}
}

func Store(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.CreateSponsor()); denied != nil {
		return denied
	}
	form, err := r.Validate[SponsorForm]()
	if err != nil {
		return web.Fail(err)
	}
	var sponsor models.Sponsor
	if err := save(r, &form, &sponsor, model.Create[models.Sponsor]); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/sponsors/"+sponsor.ID+"/edit").With("success", "Sponsor created successfully!")
}

func Edit(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.EditSponsor()); denied != nil {
		return denied
	}
	sponsor, err := model.Query[models.Sponsor]().WhereEq("id", r.PathValue("id")).With("events").First(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("admin/sponsors/edit", inertia.Props{
		"sponsor": transform.AdminSponsor{Sponsor: transform.NewSponsor(&sponsor), EventCount: len(sponsor.Events)},
	})
}

func Update(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.EditSponsor()); denied != nil {
		return denied
	}
	sponsor, err := model.FromRoute[models.Sponsor](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[SponsorForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := save(r, &form, &sponsor, model.Save[models.Sponsor]); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/sponsor/"+sponsor.ID).With("success", "Sponsor updated successfully!")
}

func Destroy(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.DeleteSponsor()); denied != nil {
		return denied
	}
	sponsor, err := model.FromRoute[models.Sponsor](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &sponsor); err != nil {
		return web.Fail(err)
	}
	forget(r, sponsor.LogoURL)
	forget(r, sponsor.LogomarkURL)
	return web.Redirect("/admin/sponsors").With("success", "Sponsor deleted successfully!")
}
