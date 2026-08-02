#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
lock_file="$root_dir/sources.lock.json"
artifact_dir=${1:-"$root_dir/artifacts/Openlistlib.xcframework"}
provenance_file="$root_dir/artifacts/provenance.json"
module_cache="$root_dir/.build/module-cache"

verify_fail() {
  printf 'XCFramework verification failed: %s\n' "$*" >&2
  exit 1
}

require_command() {
  command -v "$1" >/dev/null 2>&1 || verify_fail "required command is unavailable: $1"
}

require_command jq
require_command plutil
require_command shasum
require_command xcrun
require_command lipo
require_command ar
"$root_dir/scripts/check-lock.sh"
[[ -d "$artifact_dir" ]] || verify_fail "XCFramework is missing: $artifact_dir"

info_plist="$artifact_dir/Info.plist"
[[ -f "$info_plist" ]] || verify_fail "XCFramework Info.plist is missing"
libraries_json=$(plutil -extract AvailableLibraries json -o - "$info_plist") || verify_fail "cannot read AvailableLibraries"
[[ $(jq 'length' <<<"$libraries_json") == "2" ]] || verify_fail "expected exactly two XCFramework libraries"

device_id=$(jq -er '.[] | select(.SupportedPlatform == "tvos" and ((.SupportedPlatformVariant // "") == "") and .SupportedArchitectures == ["arm64"]) | .LibraryIdentifier' <<<"$libraries_json") || verify_fail "missing tvOS arm64 device slice"
simulator_id=$(jq -er '.[] | select(.SupportedPlatform == "tvos" and .SupportedPlatformVariant == "simulator" and .SupportedArchitectures == ["arm64"]) | .LibraryIdentifier' <<<"$libraries_json") || verify_fail "missing tvOS arm64 simulator slice"

minimum_tvos=$(jq -er '.build.minimum_tvos' "$lock_file")
go_tags=$(jq -er '.build.go_tags | join(",")' "$lock_file")
for target in "device:$device_id:arm64-apple-tvos${minimum_tvos}:appletvos:TVOS" "simulator:$simulator_id:arm64-apple-tvos${minimum_tvos}-simulator:appletvsimulator:TVOSSIMULATOR"; do
  IFS=: read -r name library_id clang_target sdk platform_name <<<"$target"
  framework_dir="$artifact_dir/$library_id/Openlistlib.framework"
  binary="$framework_dir/Openlistlib"
  module_map="$framework_dir/Modules/module.modulemap"
  [[ -f "$binary" ]] || verify_fail "$name binary is missing: $binary"
  "$root_dir/scripts/verify-frontend-compliance.sh" "$binary" ||
    verify_fail "$name binary contains a forbidden app-installation literal"
  [[ -f "$module_map" ]] || verify_fail "$name module map is missing: $module_map"
  [[ -d "$framework_dir/Headers" ]] || verify_fail "$name public headers are missing"
  "$root_dir/scripts/verify-module-map-name.sh" "$module_map" || verify_fail "$name module map does not declare the exact Openlistlib module"
  grep -Eq '^[[:space:]]*link[[:space:]]+"resolv"[[:space:]]*$' "$module_map" || verify_fail "$name module map does not link libresolv"
  [[ $(lipo -archs "$binary") == "arm64" ]] || verify_fail "$name binary has unexpected architectures"
  slice_temp=$(mktemp -d "${TMPDIR:-/tmp}/openlist-tvos-verify.XXXXXX") || verify_fail "cannot create $name inspection directory"
  thin_archive="$slice_temp/Openlistlib.a"
  lipo -thin arm64 "$binary" -output "$thin_archive" || verify_fail "cannot thin $name static archive"
  (
    cd "$slice_temp"
    ar -x "$thin_archive"
  ) || verify_fail "cannot extract $name static archive"
  [[ -f "$slice_temp/go.o" ]] || verify_fail "$name static archive does not contain go.o"
  build_metadata=$(xcrun vtool -show-build "$slice_temp/go.o") || verify_fail "cannot inspect $name Go object metadata"
  grep -q "platform $platform_name" <<<"$build_metadata" || verify_fail "$name binary is not $platform_name"
  grep -q "minos $minimum_tvos" <<<"$build_metadata" || verify_fail "$name minimum OS is not tvOS $minimum_tvos"
  rm -rf "$slice_temp"
  mkdir -p "$module_cache/$name"
  printf '@import Openlistlib;\n' | xcrun --sdk "$sdk" clang -fmodules -fmodules-cache-path="$module_cache/$name" -F "$(dirname "$framework_dir")" -target "$clang_target" -isysroot "$(xcrun --sdk "$sdk" --show-sdk-path)" -x objective-c -fsyntax-only - || verify_fail "$name Objective-C module import failed"
done

mkdir -p "$(dirname "$provenance_file")"
jq -n \
  --arg built_at "$(date -u '+%Y-%m-%dT%H:%M:%SZ')" \
  --arg artifact "$(basename "$artifact_dir")" \
  --arg artifact_sha256 "$("$root_dir/scripts/artifact-digest.sh" "$artifact_dir")" \
  --arg artifact_digest_format "sha256-manifest-v1-relative-paths" \
  --arg source_lock_sha256 "$(shasum -a 256 "$lock_file" | awk '{print $1}')" \
  --arg go_version "$(GOTOOLCHAIN=$(jq -er '.build.go_toolchain' "$lock_file") go version)" \
  --arg xcode_version "$(xcodebuild -version | tr '\n' ';' | sed 's/;$//')" \
  --arg appletvos_sdk "$(xcrun --sdk appletvos --show-sdk-version)" \
  --arg appletvsimulator_sdk "$(xcrun --sdk appletvsimulator --show-sdk-version)" \
  --arg build_command "gomobile-netbird bind -target=tvos/arm64,tvossimulator/arm64 -tvosversion=$minimum_tvos -tags=$go_tags -o artifacts/Openlistlib.xcframework ./openlistlib" \
  --arg wrapper_test_command "go test -tags=$go_tags ./openlistlib" \
  --argjson sources "$(jq '{openlist_core, frontend, mobile_wrapper, gomobile_tvos, build}' "$lock_file")" \
  --argjson libraries "$libraries_json" \
  '{schema_version: 1, built_at: $built_at, artifact: $artifact, artifact_sha256: $artifact_sha256, artifact_digest_format: $artifact_digest_format, source_lock_sha256: $source_lock_sha256, toolchain: {go: $go_version, xcode: $xcode_version, appletvos_sdk: $appletvos_sdk, appletvsimulator_sdk: $appletvsimulator_sdk}, command: $build_command, wrapper_test_command: $wrapper_test_command, sources: $sources, available_libraries: $libraries}' > "$provenance_file"

printf 'XCFramework verification passed: %s\n' "$artifact_dir"
printf 'provenance written: %s\n' "$provenance_file"
