#!/bin/sh
# Replaces the Adonis stack with Laravel Go on the production server, once.
# Run it from the server's checkout after the image is on GHCR and .env is in
# place (README.md):
#   packages/frontendmu-laravel-go/switch-over.sh
#
# It stops Adonis, copies its database, migrates a new one and imports the copy.
# If any of that fails, it deletes the new database and starts Adonis again.
set -eu
cd "$(dirname "$0")"
adonis=../frontendmu-adonis

[ -f .env ] || { echo "No .env next to docker-compose.yml (README.md, Deploy)."; exit 1; }
[ ! -e data/coders.sqlite3 ] || { echo "data/coders.sqlite3 exists: Laravel Go is already switched over (deploy.sh updates it)."; exit 1; }

docker compose pull
mkdir -p data

echo "Stopping Adonis..."
docker compose -f "$adonis/docker-compose.yml" down

restore_adonis() {
	echo "Switch-over failed: starting Adonis again."
	rm -f data/coders.sqlite3 data/coders.sqlite3-wal data/coders.sqlite3-shm
	docker compose down || true
	docker compose -f "$adonis/docker-compose.yml" up -d
}
trap restore_adonis EXIT

cp "$adonis/tmp/db.production.sqlite3" "data/adonis-$(date -u +%Y%m%dT%H%M%SZ).sqlite3"
cp "$adonis/tmp/db.production.sqlite3" data/adonis.sqlite3

docker compose run --rm app migrate --force
docker compose run --rm -e ADONIS_DATABASE_URL=sqlite:///app/data/adonis.sqlite3 app adonis:import

# Caddy keeps the TLS certificates the Adonis stack's Caddy obtained.
docker compose up --no-start
docker run --rm \
	-v frontendmu-adonis_caddy_data:/from:ro \
	-v frontendmu-laravel-go_caddy_data:/to \
	caddy:2 cp -a /from/. /to/

docker compose up -d
for _ in $(seq 30); do
	if docker compose exec -T caddy wget -qO /dev/null http://app:8000/up; then
		trap - EXIT
		echo "Laravel Go is serving. Adonis is stopped; its database is untouched."
		exit 0
	fi
	sleep 2
done
echo "Laravel Go didn't answer /up within a minute."
exit 1
