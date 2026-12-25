#!/bin/bash
# Downloads a version of Go from go.dev, and only keeps it when its checksum is right.
set -euo pipefail
. "$(dirname "$0")/common.sh"

version="${1:-}"
[[ "$version" =~ ^[0-9]+\.[0-9]+(\.[0-9]+)?$ ]] || fail "\"$version\" is not a version of Go."
target="$downloads/go$version"
[ ! -e "$target" ] || fail "Go $version is downloaded already."
file="go$version.darwin-$(uname -m | sed 's/x86_64/amd64/').tar.gz"
mkdir -p "$downloads"
work="$(mktemp -d "$data/download.XXXXXX")"
trap 'rm -r "$work"' EXIT

curl --disable --fail --silent --show-error --location --proto '=https' --max-time 30 --output "$work/list" "$list"
expected="$(awk -v file="\"$file\"" 'index($0, "\"filename\"") { here = index($0, file) } here && /"sha256"/ { gsub(/[^0-9a-f]/, "", $2); print $2; exit }' "$work/list")"
[[ "$expected" =~ ^[0-9a-f]{64}$ ]] || fail "There is no Go $version for this Mac."

echo "Downloading Go ${version}…"
curl --disable --fail --location --progress-bar --proto '=https' --output "$work/go.tar.gz" "https://go.dev/dl/$file"
[ "$(shasum -a 256 "$work/go.tar.gz" | cut -d' ' -f1)" = "$expected" ] || fail "The download is damaged: its checksum is wrong. Nothing was installed."

echo "Unpacking…"
tar -xzf "$work/go.tar.gz" -C "$work"
[ -x "$work/go/bin/go" ] || fail "There is no Go in the download."
mv "$work/go" "$target"
echo "Go $version is ready: $target"
