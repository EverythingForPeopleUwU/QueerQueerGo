#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")"
umask 077
exec 9>.update.lock
flock -n 9 || exit 0

if [[ ! -s .approved-image ]]; then
    echo "No staging image digest has been approved."
    exit 0
fi
candidate=$(cat .approved-image)
if [[ ! "$candidate" =~ ^ghcr\.io/everythingforpeopleuwu/queerqueergo@sha256:[0-9a-f]{64}$ ]]; then
    echo "Invalid staging image digest." >&2
    exit 1
fi
previous=$(cat .running-image 2>/dev/null || true)
if [[ "$candidate" == "$previous" ]]; then
  exit 0
fi

start_image() {
  local revision
  revision=$(docker image inspect --format '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$1") || return
  [[ "$revision" =~ ^[0-9a-f]{40}$ ]] || return 1
  QQG_IMAGE="$1" QQG_SOURCE_URL="https://github.com/EverythingForPeopleUwU/QueerQueerGo/tree/$revision" \
    docker compose up -d --wait --wait-timeout 120
}

docker pull "$candidate"
if start_image "$candidate"; then
  printf '%s\n' "$candidate" > .running-image.tmp
  mv .running-image.tmp .running-image
else
  echo "Staging update failed. Inspect Compose status and migrations before restarting." >&2
  exit 1
fi
