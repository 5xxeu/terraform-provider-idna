#!/usr/bin/env bash
# Prints the CHANGELOG.md section of a version ("v0.1.1" or "0.1.1"), for the GitHub
# release. Fails when there is no section, so a release does not get an empty text.
set -euo pipefail

version="${1:?usage: release-notes.sh <version>}"
version="${version#v}"
notes=$(awk -v head="## [${version}]" '
  index($0, "## [") == 1 { found = index($0, head) == 1; next }
  /^\[[^]]*\]: / { next }
  found
' "$(dirname "$0")/../../CHANGELOG.md")
if [ -z "${notes//[[:space:]]/}" ]; then
  echo "CHANGELOG.md has no section for ${version}" >&2
  exit 1
fi
printf '%s\n' "$notes"
