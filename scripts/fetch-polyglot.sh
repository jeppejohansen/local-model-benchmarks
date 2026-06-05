#!/usr/bin/env bash
set -euo pipefail

root="${1:-data/polyglot}"
mkdir -p "$root"

clone_or_update() {
  local name="$1"
  local url="$2"
  local dest="$root/$name"
  if [[ -d "$dest/.git" ]]; then
    git -C "$dest" pull --ff-only
  else
    git clone --depth 1 "$url" "$dest"
  fi
}

clone_or_update python https://github.com/exercism/python.git
clone_or_update go https://github.com/exercism/go.git
clone_or_update javascript https://github.com/exercism/javascript.git
clone_or_update java https://github.com/exercism/java.git
clone_or_update cpp https://github.com/exercism/cpp.git
clone_or_update rust https://github.com/exercism/rust.git

echo "polyglot corpus ready at $root"
