#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

assert_notes() {
  local version="$1" expected="$2"
  bash "$ROOT_DIR/scripts/release-notes.sh" "$version" "$TMP_DIR/CHANGELOG.md" > "$TMP_DIR/actual"
  printf '%s\n' "$expected" > "$TMP_DIR/expected"
  diff -u "$TMP_DIR/expected" "$TMP_DIR/actual"
}

assert_failure() {
  local diagnostic="$1"
  shift
  if bash "$ROOT_DIR/scripts/release-notes.sh" "$@" > "$TMP_DIR/actual" 2> "$TMP_DIR/error"; then
    echo "Expected release note extraction to fail: $*" >&2
    exit 1
  fi
  test ! -s "$TMP_DIR/actual"
  grep -F "$diagnostic" "$TMP_DIR/error" > /dev/null
}

printf '%s\n' \
  '# Changelog' \
  '## [Unreleased]' \
  '- Not released.' \
  '## [0.3.20] - 2026-12-10' \
  '- Not the requested version.' \
  '## [0.3.2] - 2026-12-09' \
  '' \
  '### Fixed' \
  '' \
  '- Keep launch tokens.' \
  '' \
  '```hcl' \
  '## This heading is inside a code block.' \
  '```' \
  '' \
  '## [0.3.0-beta.5]' \
  '- Beta changes.' > "$TMP_DIR/CHANGELOG.md"

expected=$'### Fixed\n\n- Keep launch tokens.\n\n```hcl\n## This heading is inside a code block.\n```'
assert_notes v0.3.2 "$expected"
assert_notes 0.3.2 "$expected"
assert_notes v0.3.0-beta.5 '- Beta changes.'
assert_failure 'found 0' v0.3.1 "$TMP_DIR/CHANGELOG.md"
assert_failure 'Invalid release version' Unreleased "$TMP_DIR/CHANGELOG.md"
assert_failure 'Usage:'
assert_failure 'Usage:' v0.3.2 file extra
assert_failure 'Invalid release version' 'v0.3.2/invalid'
assert_failure '' v0.3.2 "$TMP_DIR/missing.md"

# Duplicate sections must fail without leaking the first section to stdout.
printf '\n## [0.3.2]\n- Duplicate.\n' >> "$TMP_DIR/CHANGELOG.md"
assert_failure 'found 2' v0.3.2 "$TMP_DIR/CHANGELOG.md"

printf '## [0.3.2]\n\n## [0.3.1]\n- Older changes.\n' > "$TMP_DIR/CHANGELOG.md"
assert_failure 'is empty' v0.3.2 "$TMP_DIR/CHANGELOG.md"
printf '## [0.3.2]\n\n### Fixed\n  \n---\n' > "$TMP_DIR/CHANGELOG.md"
assert_failure 'is empty' v0.3.2 "$TMP_DIR/CHANGELOG.md"

printf '## [0.3.2]\r\n\r\n- Windows line endings.\r\n' > "$TMP_DIR/CHANGELOG.md"
assert_notes v0.3.2 '- Windows line endings.'
printf '## [0.3.2]\n- Final line without newline.' > "$TMP_DIR/CHANGELOG.md"
assert_notes v0.3.2 '- Final line without newline.'

# Both fence styles allow up to three leading spaces on opening and closing lines.
for indent in '' ' ' '  ' '   '; do
  for fence in '```' '~~~'; do
    printf '%s\n' \
      '## [0.3.2]' \
      '- Keep the indented example.' \
      "${indent}${fence}markdown" \
      '## Not a release heading.' \
      "${indent}${fence}" \
      '## [0.3.1]' \
      '- Older changes.' > "$TMP_DIR/CHANGELOG.md"
    expected=$(printf '%s\n' \
      '- Keep the indented example.' \
      "${indent}${fence}markdown" \
      '## Not a release heading.' \
      "${indent}${fence}")
    assert_notes v0.3.2 "$expected"
    assert_notes v0.3.1 '- Older changes.'
  done
done

printf '%s\n' \
  '## [0.3.2]' \
  '- Keep the whole example.' \
  ' ````markdown' \
  '```hcl' \
  '## [0.3.1]' \
  '```' \
  '## Still inside the outer fence.' \
  '   ````' \
  '  ~~~markdown' \
  '## Inside an indented tilde fence.' \
  '~~~ not a closing fence' \
  '## Still inside the tilde fence.' \
  '~~~~' \
  '- Final note.' \
  '## [0.3.1]' \
  '- Older changes.' > "$TMP_DIR/CHANGELOG.md"
expected=$'- Keep the whole example.\n ````markdown\n```hcl\n## [0.3.1]\n```\n## Still inside the outer fence.\n   ````\n  ~~~markdown\n## Inside an indented tilde fence.\n~~~ not a closing fence\n## Still inside the tilde fence.\n~~~~\n- Final note.'
assert_notes v0.3.2 "$expected"
assert_notes v0.3.1 '- Older changes.'

# Exercise the default file path, independent of the caller working directory.
(cd "$TMP_DIR" && bash "$ROOT_DIR/scripts/release-notes.sh" v0.3.2 > "$TMP_DIR/actual")
grep -F 'removed clear-launch-token API' "$TMP_DIR/actual" > /dev/null

printf '%s\n' 'Release note extraction tests passed.'
