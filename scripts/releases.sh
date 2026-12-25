#!/bin/bash
# Lists what can be downloaded for this Mac: the last version of each release, the newest first.
set -euo pipefail
. "$(dirname "$0")/common.sh"

machine="$(uname -m | sed 's/x86_64/amd64/')"
curl --disable --fail --silent --show-error --location --proto '=https' --max-time 30 "$list" |
  sed -nE "s/.*\"filename\": *\"go([0-9]+\.[0-9]+(\.[0-9]+)?)\.darwin-$machine\.tar\.gz\".*/\1/p" |
  sort -t. -k1,1nr -k2,2nr -k3,3nr | awk -F. '!seen[$1 "." $2]++'
