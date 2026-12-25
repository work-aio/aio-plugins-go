#!/bin/bash
# Starts something, for good or for the debugger. The part that is written in Go writes the steps, and they are
# taken here, so that the program is in the place of this script and gets Ctrl+C itself.
#   run.sh run|debug ID       a configuration; without ID the one that fits best
#   run.sh run|debug file F   what fits best for a file
set -euo pipefail
. "$(dirname "$0")/common.sh"

# Called by the steps with the configuration and its name. The program keeps the number of this script.
started() {
  mkdir -p "$running"
  printf '%s\n%s\t%s\n' "$(began $$)" "$1" "$2" > "$running/$$"
}

steps="$(mktemp -t aio-go)"
trap 'rm -f "$steps"' EXIT
/bin/bash "$(dirname "$0")/go.sh" plan "$steps" "$@"
script="$(cat "$steps")"
# Variables with passwords can be in it.
rm -f "$steps"
trap - EXIT
eval "$script"
