#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 2 ]]; then
  printf 'Usage: %s PREVIOUS_IMAGE CANDIDATE_IMAGE\n' "$0" >&2
  exit 2
fi

cd -- "$(dirname -- "${BASH_SOURCE[0]}")"
umask 077
workspace=$(mktemp -d)
project="qqg-rollback-$$"
port=5193
export QQG_ORIGIN="http://localhost:$port"
export QQG_STAGING_PORT="$port"
export QQG_DB_PASSWORD
QQG_DB_PASSWORD=$(openssl rand -hex 32)
export QQG_AUTH_BRIDGE_KEY= QQG_SOURCE_URL=

cp compose.yml "$workspace/"
touch "$workspace/api.env" "$workspace/web.env"

compose() {
  QQG_IMAGE="$active" docker compose -f "$workspace/compose.yml" -p "$project" "$@"
}

current_image_id() {
  local container
  container=$(compose ps -q web) || return
  docker inspect --format '{{.Image}}' "$container"
}

boot() {
  active=$1
  compose up -d --wait --wait-timeout 120
  curl --fail --silent --show-error --output /dev/null "$QQG_ORIGIN/creauthorix"
  [[ "$(current_image_id)" == "$(docker image inspect --format '{{.Id}}' "$active")" ]]
}

catalog_records() {
  compose exec -T --interactive=false db psql -X -v ON_ERROR_STOP=1 -U qqg -d qqg_staging -At     -c "SELECT slug, name FROM catalog_creators ORDER BY slug"
}

active=$1
before=$(docker image inspect --format '{{.Id}}' "$1")
after=$(docker image inspect --format '{{.Id}}' "$2")
if [[ "$before" == "$after" ]]; then
  printf 'Use two distinct image IDs. Retagging alone does not test a rollback.\n' >&2
  exit 2
fi

cleanup() {
  compose down --volumes || return
  rm -f -- "$workspace/compose.yml" "$workspace/api.env" "$workspace/web.env"
  rmdir -- "$workspace"
}
trap cleanup EXIT

printf '1/3 Start previous image and seed the isolated database\n'
boot "$1"
compose run --rm --no-deps migrate qqg-setup -demo
records=$(catalog_records)
[[ -n "$records" ]]

printf '2/3 Start candidate image\n'
boot "$2"
[[ "$(catalog_records)" == "$records" ]]

printf '3/3 Restore previous image\n'
boot "$1"
[[ "$(catalog_records)" == "$records" ]]
printf 'Rollback passed. Previous image is healthy and sample records match.\n'
