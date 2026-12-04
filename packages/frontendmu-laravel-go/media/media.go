// Package media stores uploads (meetup photos, sponsor logos) on the same
// storage as the Adonis drive: Cloudflare R2 behind CDN_BASE_URL in
// production (DRIVE_DISK=r2), a local directory served at /uploads otherwise.
package media

import (
	"context"
	"strings"

	"go.laravel.com/config"
)

// Disk is the name of the uploads disk configured in bootstrap.
const Disk = "uploads"

// ConfigureDisk adds the uploads disk. Locally it defaults to the Adonis app's
// tmp/uploads, so both backends see the same files.
func ConfigureDisk(cfg *config.Config, env *config.Env) {
	if env.String("DRIVE_DISK", "fs") == "r2" {
		cfg.Filesystems.Disks[Disk] = config.S3Disk{
			Bucket:   env.Require("R2_BUCKET"),
			Region:   "auto",
			Endpoint: env.Require("R2_ENDPOINT"),
			// R2 takes both URL styles; path-style also works against MinIO,
			// which the parity suite's storage check can run on.
			PathStyle: true,
			URL:       env.Require("CDN_BASE_URL"),
			Credentials: config.AWSCredentials{
				AccessKeyID:     env.Require("R2_ACCESS_KEY_ID"),
				SecretAccessKey: env.Require("R2_SECRET_ACCESS_KEY"),
			},
		}
		return
	}
	cfg.Filesystems.Disks[Disk] = config.LocalDisk{
		Root:   env.String("UPLOADS_ROOT", "../frontendmu-adonis/tmp/uploads"),
		Mount:  "/uploads",
		Public: true,
	}
}

// Remote reports whether uploads go to R2 rather than the local directory.
func Remote(ctx context.Context) bool {
	_, local := config.From(ctx).Filesystems.Disks[Disk].(config.LocalDisk)
	return !local
}

// URL is the address stored in the database for a key: the CDN URL on R2, or
// the site-relative /uploads path locally, as the Adonis drive returns them.
func URL(ctx context.Context, key string) string {
	if disk, ok := config.From(ctx).Filesystems.Disks[Disk].(config.S3Disk); ok {
		return strings.TrimSuffix(disk.URL, "/") + "/" + key
	}
	return "/uploads/" + key
}

// KeyFromURL recovers the storage key of a URL this app stored under prefix
// (like "sponsors/"), including the legacy /uploads/ form old local-disk
// deployments wrote, or "" for an external URL an admin typed in.
func KeyFromURL(ctx context.Context, url, prefix string) string {
	for _, base := range []string{URL(ctx, ""), "/uploads/"} {
		if url != "" && strings.HasPrefix(url, base+prefix) {
			return strings.TrimPrefix(url, base)
		}
	}
	return ""
}
