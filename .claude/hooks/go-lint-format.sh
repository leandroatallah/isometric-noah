#!/usr/bin/env bash
set -euo pipefail

file=$(jq -r '.tool_input.file_path // empty')
[[ -z "$file" ]] && exit 0
[[ "$file" != *.go ]] && exit 0
[[ -f "$file" ]] || exit 0

gofmt -w "$file"
cd "$(dirname "$file")"

# Exit 2 sends stderr back to Claude; other non-zero codes are not shown to it.
if ! output=$(golangci-lint run 2>&1); then
  echo "$output" >&2
  exit 2
fi
