#!/usr/bin/env bash

set -euo pipefail

BIN_NAME="one-ssh"
PATH_LINE='export PATH="$PATH:$(go env GOPATH)/bin"'

removed_any=false

remove_file_if_exists() {
  local target="$1"
  if [[ -f "$target" ]]; then
    rm -f "$target"
    echo "Removed: $target"
    removed_any=true
  fi
}

clean_path_line() {
  local file="$1"

  if [[ ! -f "$file" ]]; then
    return
  fi

  if grep -Fq "$PATH_LINE" "$file"; then
    local tmp
    tmp="$(mktemp)"
    grep -Fv "$PATH_LINE" "$file" > "$tmp"
    mv "$tmp" "$file"
    echo "Updated: $file"
    removed_any=true
  fi
}

if [[ -n "${GOBIN:-}" ]]; then
  remove_file_if_exists "$GOBIN/$BIN_NAME"
fi

if command -v go >/dev/null 2>&1; then
  GOPATH_BIN="$(go env GOPATH)/bin"
  remove_file_if_exists "$GOPATH_BIN/$BIN_NAME"
fi

clean_path_line "$HOME/.zshrc"
clean_path_line "$HOME/.zprofile"

if [[ "$removed_any" == false ]]; then
  echo "No one-ssh installation artifacts were found."
else
  echo "Uninstall complete."
fi
