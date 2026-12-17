#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
umask 077

cd -- "${1:?Pass the production Compose directory}"
exec 9>/run/lock/qqg-production-update.lock
flock -n 9 || exit 0

repo=ghcr.io/everythingforpeopleuwu/queerqueergo
tag="$repo:production"
failed=.autodeploy-failed-image
timeout 180s docker pull --quiet "$tag"
digests=$(docker image inspect "$tag" --format '{{range .RepoDigests}}{{println .}}{{end}}')
image=$(awk -v prefix="$repo@sha256:" 'index($0,prefix)==1 { print; exit }' <<< "$digests")
[[ "${image#"$repo@sha256:"}" =~ ^[0-9a-f]{64}$ ]] || exit 1
revision=$(docker image inspect "$image" --format '{{index .Config.Labels "org.opencontainers.image.revision"}}')
[[ "$revision" =~ ^[0-9a-f]{40}$ ]] || exit 1
if [[ -f "$failed" ]] && [[ $(<"$failed") == "$image" ]]; then
  echo "Skipped previously failed image $image"
  exit 0
fi

running=$(docker inspect qqg-production-api-1 qqg-production-web-1 \
  --format '{{.Config.Image}} {{.State.Health.Status}}')
if [[ "$running" == "$image healthy"$'\n'"$image healthy" ]] && grep -Fxq "QQG_IMAGE=$image" .env; then
  exit 0
fi

backup_dir=$(mktemp -d "./autodeploy-backup-$(date -u +%Y%m%dT%H%M%SZ)-XXXXXX")
cp -p .env "$backup_dir/env"
timeout 120s docker exec qqg-production-db-1 pg_dump -w -U qqg -d qqg_production -Fc > "$backup_dir/db.dump"
test -s "$backup_dir/db.dump"
timeout 30s docker exec -i qqg-production-db-1 pg_restore -l < "$backup_dir/db.dump" > /dev/null

candidate=$(mktemp .env.autodeploy.XXXXXX)
trap 'rm -f -- "$candidate"' EXIT
awk '!/^QQG_(IMAGE|SOURCE_URL)=/' .env > "$candidate"
printf 'QQG_IMAGE=%s\nQQG_SOURCE_URL=https://github.com/EverythingForPeopleUwU/QueerQueerGo/tree/%s\n' \
  "$image" "$revision" >> "$candidate"

compose=(docker compose)
"${compose[@]}" --env-file "$candidate" config --quiet
if "${compose[@]}" --env-file "$candidate" up -d --wait --wait-timeout 120 </dev/null &&
   curl --fail --silent --show-error --max-time 10 --output /dev/null http://127.0.0.1:5180/creauthorix; then
  chown --reference=.env "$candidate"
  mv -f -- "$candidate" .env
  rm -f -- "$failed"
  echo "Deployed $revision ($image). Backup: $backup_dir"
else
  printf '%s\n' "$image" > "$failed"
  echo "Deployment failed. Restoring previous containers. Backup: $backup_dir" >&2
  "${compose[@]}" up -d --wait --wait-timeout 120 </dev/null || echo "Container rollback failed. Check Compose and migration logs." >&2
  exit 1
fi
