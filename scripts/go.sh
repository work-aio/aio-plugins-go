#!/bin/bash
# Starts the part of the plugin that is written in Go, which gets the versions of this Mac in AIO_VERSIONS.
# It is compiled the first time, and again after an update of the plugin.
set -euo pipefail
. "$(dirname "$0")/common.sh"

AIO_VERSIONS="$(versions)"
sum="$(cat "$plugin"/src/*.go "$plugin/src/go.mod" | shasum | cut -c1-16)"
program="$data/program/$sum"
if [ ! -x "$program" ]; then
  # The newest one, as long as it is new enough.
  go="$(cut -f2- <<< "$AIO_VERSIONS" | awk -F'[.\t]' '$1 > 1 || $2 >= 21' | sort -t. -k1,1nr -k2,2nr -k3,3nr | sed -n 1p | cut -f2)"
  [ -n "$go" ] || fail "This needs Go 1.21 or later. Download one in the Go tab."
  mkdir -p "$data/program"
  work="$(mktemp "$data/program/new.XXXXXX")"
  # Without what the user has set for own projects.
  (cd "$plugin/src" && env -u GOROOT GOENV=off GOFLAGS= GO111MODULE=on GOWORK=off GOTOOLCHAIN=local CGO_ENABLED=0 \
    "$go/bin/go" build -trimpath -o "$work" .) >&2 || { rm -f "$work"; fail "The plugin could not be compiled."; }
  mv "$work" "$program"
fi
export AIO_VERSIONS AIO_DATA="$data"
exec "$program" "$@"
