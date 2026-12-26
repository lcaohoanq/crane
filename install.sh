#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")" && pwd -P)
target=${CRANE_BIN_DIR:-"$HOME/.local/bin"}
mkdir -p "$target"
target=$(cd "$target" && pwd -P)
if [[ -e "$target/crane" || -L "$target/crane" ]]; then
  if [[ ! -L "$target/crane" || $(readlink "$target/crane") != "$root/bin/crane" ]]; then
    echo "Already exists: $target/crane. Choose another CRANE_BIN_DIR." >&2
    exit 1
  fi
fi
cd "$root"
if [[ ! -x bin/crane ]]; then make build; fi
./bin/crane init
if [[ ! -L "$target/crane" ]]; then ln -s "$root/bin/crane" "$target/crane"; fi
printf 'Ready. Keep %s in place and add %s to PATH.\n' "$root" "$target"
