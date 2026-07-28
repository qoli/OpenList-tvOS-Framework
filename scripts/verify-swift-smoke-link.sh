#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
derived_data=$(mktemp -d "${TMPDIR:-/tmp}/openlist-tvos-smoke-link.XXXXXX")
trap 'rm -rf "$derived_data"' EXIT

xcodebuild \
  -project "$root_dir/Samples/OpenListTvOSSmoke/OpenListTvOSSmoke.xcodeproj" \
  -scheme OpenListTvOSSmoke \
  -configuration Debug \
  -destination 'generic/platform=tvOS Simulator' \
  -derivedDataPath "$derived_data" \
  build \
  ARCHS=arm64 \
  ONLY_ACTIVE_ARCH=YES \
  CODE_SIGNING_ALLOWED=NO

printf 'OpenList Swift tvOS Simulator link smoke passed.\n'
