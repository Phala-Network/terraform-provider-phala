#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 1 || $# -gt 2 ]]; then
  echo "Usage: $0 <version-or-tag> [changelog-file]" >&2
  exit 1
fi

VERSION="${1#v}"
if [[ ! "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "Invalid release version: $1" >&2
  exit 1
fi

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CHANGELOG="${2:-$ROOT_DIR/CHANGELOG.md}"

# Buffer the whole section so failures never emit partial release notes.
awk -v version="$VERSION" '
  {
    sub(/\r$/, "")
    trimmed = $0
    # Older mawk versions do not greedily match repeated optional spaces.
    for (indent = 0; indent < 3 && substr(trimmed, 1, 1) == " "; indent++) {
      trimmed = substr(trimmed, 2)
    }
    if (match(trimmed, /^```+/) || match(trimmed, /^~~~+/)) {
      marker = substr(trimmed, 1, 1)
      suffix = substr(trimmed, RLENGTH + 1)
      if (fence == "" && (marker != "`" || suffix !~ /`/)) {
        fence = marker
        fence_length = RLENGTH
      } else if (fence == marker && RLENGTH >= fence_length && suffix ~ /^[[:space:]]*$/) {
        fence = ""
      }
      if (active) body = body $0 "\n"
      next
    }
  }
  fence == "" && /^## / {
    active = ($0 == "## [" version "]" || index($0, "## [" version "] - ") == 1)
    if (active) count++
    next
  }
  active {
    body = body $0 "\n"
    if ($0 !~ /^[[:space:]]*#/ && $0 ~ /[^[:space:]#*-]/) substantive = 1
  }
  END {
    if (count != 1) {
      print "Expected exactly one changelog section for " version "; found " count + 0 > "/dev/stderr"
      exit 1
    }
    if (!substantive) {
      print "Changelog section for " version " is empty" > "/dev/stderr"
      exit 1
    }
    sub(/^\n+/, "", body)
    sub(/\n+$/, "", body)
    print body
  }
' "$CHANGELOG"
