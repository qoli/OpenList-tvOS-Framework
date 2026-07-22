#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
temporary_dir=$(mktemp -d "${TMPDIR:-/tmp}/openlist-artifact-digest-test.XXXXXX")
trap 'rm -rf "$temporary_dir"' EXIT

original="$temporary_dir/original checkout/Openlistlib.xcframework"
relocated="$temporary_dir/relocated checkout/Openlistlib.xcframework"
mkdir -p "$original/Slice With Spaces/Openlistlib.framework/Headers"
printf 'plist fixture\n' > "$original/Info.plist"
printf 'binary fixture\n' > "$original/Slice With Spaces/Openlistlib.framework/Openlistlib"
printf 'header fixture\n' > "$original/Slice With Spaces/Openlistlib.framework/Headers/Openlistlib.h"

absolute_digest=$("$root_dir/scripts/artifact-digest.sh" "$original")
relative_digest=$(
  cd "$(dirname "$original")"
  "$root_dir/scripts/artifact-digest.sh" "$(basename "$original")"
)
[[ "$absolute_digest" == "$relative_digest" ]] || {
  printf 'artifact digest changed between absolute and relative paths\n' >&2
  exit 1
}

mkdir -p "$(dirname "$relocated")"
cp -R "$original" "$relocated"
relocated_digest=$("$root_dir/scripts/artifact-digest.sh" "$relocated")
[[ "$absolute_digest" == "$relocated_digest" ]] || {
  printf 'artifact digest changed after relocating an identical XCFramework\n' >&2
  exit 1
}

printf 'modified binary fixture\n' > "$relocated/Slice With Spaces/Openlistlib.framework/Openlistlib"
modified_digest=$("$root_dir/scripts/artifact-digest.sh" "$relocated")
[[ "$absolute_digest" != "$modified_digest" ]] || {
  printf 'artifact digest did not change after file content changed\n' >&2
  exit 1
}

printf 'relative-path artifact digest contract tests passed\n'
