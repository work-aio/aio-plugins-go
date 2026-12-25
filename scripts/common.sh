# Used by the other scripts. The bash of macOS is version 3.2.

# Not in the folder of the plugin: an update replaces that one.
data="$HOME/Library/Application Support/aio-go"
downloads="$data/versions"
plugin="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
list="https://go.dev/dl/?mode=json&include=all"

# What was started in the project that this runs in; see running.sh.
running="$data/running/$(pwd -P | shasum | cut -c1-24)"

# When a program was started. Together with its number that tells it from all others.
began() {
  LC_ALL=C /bin/ps -o lstart= -p "$1" 2> /dev/null || true
}

fail() {
  echo "$1" >&2
  exit 1
}

# All versions of Go on this Mac, each as: source, version, folder. The one of a terminal comes first.
versions() {
  local folder program real version source seen=$'\n'
  program="$(type -P go || true)"
  for folder in "PATH:$program" "$downloads"/* /usr/local/go "$HOME"/sdk/go* "$HOME"/go/sdk/go* \
    "$HOME"/go/pkg/mod/golang.org/toolchain@* /opt/homebrew/opt/go*/libexec /usr/local/opt/go*/libexec \
    "$HOME"/.goenv/versions/* "$HOME"/.gvm/gos/* "$HOME"/.g/versions/* \
    "$HOME"/.asdf/installs/golang/*/go "$HOME"/.local/share/mise/installs/go/*; do
    source=Installed
    case "$folder" in
      PATH:) continue ;;
      PATH:*)
        # Some programs called "go" only start another one, and cannot be used by their folder.
        source=Terminal
        folder="$(dirname "$(dirname "$(realpath "${folder#PATH:}")")")"
        ;;
      "$downloads"/*) source=Downloaded ;;
      */homebrew/* | /usr/local/opt/*) source=Homebrew ;;
      */toolchain@*) source=Toolchain ;;
    esac
    [ -x "$folder/bin/go" ] && [ -f "$folder/VERSION" ] || continue
    real="$(cd "$folder" && pwd -P)"
    case "$seen" in *$'\n'"$real"$'\n'*) continue ;; esac
    seen="$seen$real"$'\n'
    version="$(sed -n '1s/^go\([0-9][^ ]*\).*/\1/p' "$folder/VERSION")"
    [ -n "$version" ] || continue
    printf '%s\t%s\t%s\n' "$source" "$version" "$real"
  done
}
