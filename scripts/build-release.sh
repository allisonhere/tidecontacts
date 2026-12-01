#!/usr/bin/env bash
# Build one release binary with its version stamped in:
#   bash scripts/build-release.sh v1.2.3 dist/tidecontacts-linux-x86_64
# The version is what "tidecontacts --version" prints and what the in-app
# updater compares against the latest GitHub release.
set -euo pipefail

version="${1:?Usage: bash scripts/build-release.sh VERSION OUTPUT}"
output="${2:?Usage: bash scripts/build-release.sh VERSION OUTPUT}"

if [[ ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "VERSION must look like v1.2.3 (the updater only understands that form), got: $version" >&2
  exit 1
fi

CGO_ENABLED=0 go build -trimpath \
  -ldflags="-s -w -X github.com/allisonhere/tidecontacts/internal/version.Version=$version" \
  -o "$output" ./cmd/tidecontacts
