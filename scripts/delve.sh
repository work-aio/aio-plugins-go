#!/bin/bash
# Installs Delve, the debugger for Go, for this plugin alone.
set -euo pipefail
. "$(dirname "$0")/common.sh"

go="$(versions | cut -f2- | sort -t. -k1,1nr -k2,2nr -k3,3nr | sed -n 1p | cut -f2)"
[ -n "$go" ] || fail "Download Go in the Go tab first."
mkdir -p "$data/delve"
echo "Installing Delve…"
cd "$data"
env -u GOROOT GOFLAGS= GOWORK=off GOBIN="$data/delve" "$go/bin/go" install github.com/go-delve/delve/cmd/dlv@latest
"$data/delve/dlv" version
