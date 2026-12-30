#!/usr/bin/env bash
# Reads the staged change, as a commit hook does. A change of a rate needs a line in NOTES.md.
set -euo pipefail
files=$(git diff --cached --name-only HEAD)
if grep -q '^rates/' <<<"$files" && ! grep -qx 'NOTES.md' <<<"$files"; then
  echo "NOTES.md: the staged change edits rates/, and NOTES.md has no new line. Add one line that says what changed." >&2
  exit 1
fi
