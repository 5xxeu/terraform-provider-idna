#!/usr/bin/env bash
# Installs a pinned GoReleaser on a linux/amd64 runner. The release runs it next to the
# signing key, so the archive is checked against a hash kept here, not against the
# checksum file downloaded with it. To update: take the archive hash from checksums.txt
# of the new release after "cosign verify-blob" of that file (see goreleaser.com,
# verifying artifacts), then change both lines.
set -euo pipefail

version=v2.18.2
sha256=0a96edc9d9bc594e4a41cc4d59467c182062910ab24d9d1f6dd7b667d32606d3

dir="${RUNNER_TEMP:?}/goreleaser"
archive=goreleaser_Linux_x86_64.tar.gz
mkdir -p "$dir"
curl -fsSL --retry 3 -o "$dir/$archive" \
  "https://github.com/goreleaser/goreleaser/releases/download/${version}/${archive}"
echo "${sha256}  ${dir}/${archive}" | sha256sum --check
tar -xzf "$dir/$archive" -C "$dir" goreleaser
echo "$dir" >> "${GITHUB_PATH:?}"
