#!/bin/sh
# Pulls the newest Laravel Go image on the production server, backs up the
# database, migrates it and restarts the stack. The Deploy Laravel Go workflow
# runs it after pushing the image (and logging in to GHCR); by hand:
#   packages/frontendmu-laravel-go/deploy.sh
set -eu
cd "$(dirname "$0")"

if [ ! -f data/coders.sqlite3 ]; then
	echo "Laravel Go doesn't serve this server yet (no data/coders.sqlite3): run switch-over.sh first. Nothing deployed."
	exit 0
fi

docker compose pull

mkdir -p data/backups
docker compose run --rm app db:backup "/app/data/backups/coders-$(date -u +%Y%m%dT%H%M%SZ).sqlite3"
# Keep the ten newest backups.
ls -1t data/backups/coders-*.sqlite3 | tail -n +11 | xargs -r rm --

# A failed migration stops here, with the running containers untouched.
docker compose run --rm app migrate --force
docker compose up -d
# Caddy holds the Caddyfile it started with (git replaces the file, which a
# single-file bind mount doesn't follow), so restart it when the file changed.
if ! docker compose exec -T caddy cat /etc/caddy/Caddyfile | cmp -s - Caddyfile; then
	docker compose restart caddy
fi
docker image prune -f
