# frontendmu-laravel-go

The coders.mu backend on [Laravel Go](https://laravel.com/go): a port of `packages/frontendmu-adonis` that serves the same Inertia + Vue pages (`resources/js` is a symlink to `../frontendmu-adonis/inertia`) from the same SQLite database.

## Develop

```sh
cp .env.example .env            # then: go run . key:generate
node ../frontendmu-parity/scripts/prepare-db.ts "$PWD/tmp/db.sqlite3"   # Adonis seed + Lucid migrations + test users
npm install
npm run build                   # or `npm run dev` alongside the server
go run . migrate                # adopts the Adonis database
go run .                        # http://localhost:8000
```

`go test ./...` runs the Go tests. The parity suite in `packages/frontendmu-parity` runs the same browser and HTTP checks against both backends and compares every page's Inertia props and head tags:

```sh
pnpm --filter frontendmu-parity test:go      # Laravel Go, compared with Adonis
pnpm --filter frontendmu-parity test:adonis  # Adonis
```

Set `PARITY_STORAGE_URL` (plus `R2_ENDPOINT`, `R2_BUCKET`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`) to run the Go target's uploads against an S3-compatible bucket, such as R2 or a local MinIO serving `PARITY_STORAGE_URL` publicly.

## Schema

`database/migrations` owns the schema. The first migration, `2026_12_05_000000_adopt_adonis_schema`, holds the tables the 28 Lucid migrations created (`CREATE … IF NOT EXISTS`). On the live Adonis database it changes nothing and starts Go's `migrations` table; it refuses to run if Adonis has migrated past it. Until the switch-over, a new Lucid migration means regenerating that SQL file (a Go test fails until you do). Afterwards, write schema changes here as Go migrations.

## Deploy

`Dockerfile` builds a 40 MB image (build context: the repo root). `docker-compose.yml` runs it behind Caddy, reading the Adonis stack's `tmp/` (`db.production.sqlite3`, local uploads) as `/app/data`. Production `.env`, next to the compose file:

| Variable | Value |
|---|---|
| `APP_KEY` | new, from `key:generate --show` (Adonis keys aren't Laravel keys, so everyone signs in again once) |
| `APP_URL` | `https://coders.mu` |
| `DRIVE_DISK`, `R2_*`, `CDN_BASE_URL` | as in the Adonis `.env` |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | as in the Adonis `.env` (same callback path) |
| `PASSWORD_HASHER` | `scrypt` until rollback to Adonis is off the table, then `bcrypt` |

## Switching over

1. Back up `tmp/db.production.sqlite3`.
2. Build and push the image (`ghcr.io/frontendmu/frontend.mu/laravel-go`).
3. `docker compose -f ../frontendmu-adonis/docker-compose.yml down`
4. `docker compose run --rm app migrate --force`
5. `DOMAIN=coders.mu docker compose up -d`

Rolling back is the same in reverse: the baseline migration only adds Go's `migrations` table, and Adonis can still check passwords while `PASSWORD_HASHER=scrypt`. Don't apply new Lucid migrations once Go owns the schema.
