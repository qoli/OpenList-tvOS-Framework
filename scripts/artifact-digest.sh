#!/usr/bin/env bash
set -euo pipefail

digest_fail() {
  printf 'artifact digest failed: %s\n' "$*" >&2
  exit 1
}

[[ $# == 1 ]] || digest_fail "usage: $0 <xcframework-directory>"

artifact_dir=$1
[[ -d "$artifact_dir" ]] || digest_fail "XCFramework is missing: $artifact_dir"
command -v shasum >/dev/null 2>&1 || digest_fail "required command is unavailable: shasum"

artifact_dir=$(cd "$artifact_dir" && pwd -P)
manifest_file=$(mktemp "${TMPDIR:-/tmp}/openlist-artifact-manifest.XXXXXX") || digest_fail "cannot create manifest"
trap 'rm -f "$manifest_file"' EXIT

# The digest is the SHA-256 of a path-sorted manifest. Every path is relative
# to the XCFramework root, so an identical tree has the same identity after a
# checkout or artifact relocation. The path remains part of the identity so a
# renamed or missing framework member cannot collide with the original tree.
(
  cd "$artifact_dir"
  find . -type f -print | LC_ALL=C sort | while IFS= read -r relative_path; do
    file_sha256=$(shasum -a 256 "$relative_path" | awk '{print $1}')
    printf '%s  %s\n' "$file_sha256" "${relative_path#./}"
  done
) > "$manifest_file"

[[ -s "$manifest_file" ]] || digest_fail "XCFramework contains no files: $artifact_dir"
shasum -a 256 "$manifest_file" | awk '{print $1}'
