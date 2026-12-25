#!/bin/bash
# Removes a version of Go that download.sh put there. Never touches another one. The input is its folder.
set -euo pipefail
. "$(dirname "$0")/common.sh"

read -r folder || true
name="$(basename "$folder")"
[[ "$name" =~ ^go[0-9.]+$ ]] && [ -d "$downloads/$name" ] && [ "$folder" = "$(cd "$downloads/$name" && pwd -P)" ] ||
  fail "This version was not downloaded here."
rm -r "$downloads/$name"
