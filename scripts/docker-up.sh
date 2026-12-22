#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

export APP_VERSION="$(git describe --tags --always --dirty)"
export GIT_COMMIT="$(git rev-parse --short HEAD)"

if [[ "${1:-}" == "--production" ]]; then
    shift
    docker compose -f docker-compose.yml -f docker-compose.prod.yml up --build "$@"
else
    docker compose -f docker-compose.yml up --build "$@"
fi
