#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
lock_file=${OPENLIST_TVOS_LOCK_FILE:-"$root_dir/sources.lock.json"}

fail() {
  printf 'invalid source lock: %s\n' "$*" >&2
  exit 1
}

require_command() {
  command -v "$1" >/dev/null 2>&1 || fail "required command is unavailable: $1"
}

require_string() {
  local query=$1
  local name=$2
  local value
  value=$(jq -er "$query | strings | select(length > 0)" "$lock_file") || fail "missing $name"
  printf '%s' "$value"
}

require_command jq
[[ -f "$lock_file" ]] || fail "lock file not found: $lock_file"
jq -e . "$lock_file" >/dev/null || fail "not valid JSON: $lock_file"

[[ $(jq -er '.schema_version' "$lock_file") == "1" ]] || fail "schema_version must be 1"

[[ $(require_string '.openlist_core.repository' 'openlist_core.repository') == "https://github.com/OpenListTeam/OpenList.git" ]] || fail "unexpected OpenList repository"
[[ $(require_string '.openlist_core.tag' 'openlist_core.tag') == "v4.2.3" ]] || fail "unexpected OpenList tag"
[[ $(require_string '.openlist_core.commit' 'openlist_core.commit') == "a92d59d35c6c24930fba95a24e10d949480efe67" ]] || fail "unexpected OpenList commit"
[[ $(jq -er '.openlist_core.patches | length' "$lock_file") == "2" ]] || fail "unexpected OpenList core patch count"
while IFS=$'\t' read -r core_patch core_patch_sha core_patch_purpose; do
  [[ -n $core_patch && -n $core_patch_sha && -n $core_patch_purpose ]] || fail "incomplete OpenList core patch lock"
  [[ $core_patch_sha != "PENDING" ]] || fail "missing OpenList core patch digest"
  [[ -f "$root_dir/$core_patch" ]] || fail "OpenList core patch is missing: $core_patch"
  [[ $(shasum -a 256 "$root_dir/$core_patch" | awk '{print $1}') == "$core_patch_sha" ]] || fail "OpenList core patch digest mismatch"
done < <(jq -r '.openlist_core.patches[] | "\(.path)\t\(.sha256)\t\(.purpose)"' "$lock_file")

[[ $(require_string '.frontend.release_tag' 'frontend.release_tag') == "v4.2.3" ]] || fail "unexpected frontend release tag"
[[ $(require_string '.frontend.asset' 'frontend.asset') == "openlist-frontend-dist-v4.2.3.tar.gz" ]] || fail "unexpected frontend asset"
[[ $(require_string '.frontend.url' 'frontend.url') == "https://github.com/OpenListTeam/OpenList-Frontend/releases/download/v4.2.3/openlist-frontend-dist-v4.2.3.tar.gz" ]] || fail "unexpected frontend URL"
frontend_sha=$(require_string '.frontend.sha256' 'frontend.sha256')
[[ $frontend_sha == "9cb7683c221376194bc8a299d4d091c882348c3b314dd66acf71278189ee8889" ]] || fail "unexpected frontend SHA-256"
frontend_sanitization_script=$(require_string '.frontend.sanitization.script' 'frontend.sanitization.script')
frontend_sanitization_script_sha=$(require_string '.frontend.sanitization.script_sha256' 'frontend.sanitization.script_sha256')
[[ $frontend_sanitization_script == "scripts/sanitize-frontend.sh" ]] || fail "unexpected frontend sanitization script"
[[ $frontend_sanitization_script_sha != "PENDING" ]] || fail "missing frontend sanitization script digest"
[[ -f "$root_dir/$frontend_sanitization_script" ]] || fail "frontend sanitization script is missing"
[[ $(shasum -a 256 "$root_dir/$frontend_sanitization_script" | awk '{print $1}') == "$frontend_sanitization_script_sha" ]] || fail "frontend sanitization script digest mismatch"
[[ $(jq -er '.frontend.sanitization.files | length' "$lock_file") == "10" ]] || fail "unexpected frontend sanitization file count"
while IFS=$'\t' read -r relative_path expected_sha action; do
  [[ $relative_path == assets/* && $relative_path != *../* ]] || fail "invalid frontend sanitization path: $relative_path"
  [[ $expected_sha =~ ^[0-9a-f]{64}$ ]] || fail "invalid frontend installer module digest: $relative_path"
  [[ $action == "remove-installer-preview" || $action == "remove-trollstore-label" ]] || fail "invalid frontend sanitization action: $relative_path"
done < <(jq -r '.frontend.sanitization.files | to_entries[] | "\(.key)\t\(.value.sha256)\t\(.value.action)"' "$lock_file")

[[ $(require_string '.mobile_wrapper.repository' 'mobile_wrapper.repository') == "https://github.com/OpenListTeam/OpenList-Mobile.git" ]] || fail "unexpected wrapper repository"
[[ $(require_string '.mobile_wrapper.commit' 'mobile_wrapper.commit') == "04f7dbbcd03dbf440750c9a7cb83c12b26a338f2" ]] || fail "unexpected wrapper commit"
[[ $(require_string '.mobile_wrapper.source_path' 'mobile_wrapper.source_path') == "openlist-lib/openlistlib" ]] || fail "unexpected wrapper source path"

while IFS=$'\t' read -r relative_path expected_sha; do
  [[ -n $relative_path && -n $expected_sha && $expected_sha != "PENDING" ]] || fail "missing wrapper file digest"
  wrapper_file="$root_dir/wrapper/$relative_path"
  [[ -f $wrapper_file ]] || fail "required wrapper file is missing: wrapper/$relative_path"
  actual_sha=$(shasum -a 256 "$wrapper_file" | awk '{print $1}')
  [[ $actual_sha == "$expected_sha" ]] || fail "wrapper digest mismatch: wrapper/$relative_path"
done < <(jq -r '.mobile_wrapper.files | to_entries[] | "\(.key)\t\(.value)"' "$lock_file")

[[ $(require_string '.gomobile_tvos.repository' 'gomobile_tvos.repository') == "https://github.com/netbirdio/gomobile-tvos-fork.git" ]] || fail "unexpected gomobile repository"
[[ $(require_string '.gomobile_tvos.commit' 'gomobile_tvos.commit') == "a56582c0e7c97feda06c4f8a74995129e6b3f89a" ]] || fail "unexpected gomobile commit"
gomobile_patch=$(require_string '.gomobile_tvos.patch' 'gomobile_tvos.patch')
gomobile_patch_sha=$(require_string '.gomobile_tvos.patch_sha256' 'gomobile_tvos.patch_sha256')
[[ $gomobile_patch_sha != "PENDING" ]] || fail "missing gomobile patch digest"
[[ -f "$root_dir/$gomobile_patch" ]] || fail "gomobile patch is missing: $gomobile_patch"
[[ $(shasum -a 256 "$root_dir/$gomobile_patch" | awk '{print $1}') == "$gomobile_patch_sha" ]] || fail "gomobile patch digest mismatch"
[[ $(require_string '.build.go_toolchain' 'build.go_toolchain') == "go1.26.4" ]] || fail "unexpected Go toolchain"
[[ $(require_string '.build.minimum_tvos' 'build.minimum_tvos') == "18.0" ]] || fail "unexpected minimum tvOS"
[[ $(jq -cer '.build.go_tags' "$lock_file") == '["mobile"]' ]] || fail "unexpected Go build tags"
[[ $(jq -cer '.build.system_libraries' "$lock_file") == '["resolv"]' ]] || fail "unexpected system libraries"
[[ $(jq -cer '.build.targets' "$lock_file") == '["tvos/arm64","tvossimulator/arm64"]' ]] || fail "unexpected target set"

printf 'source lock is valid: %s\n' "$lock_file"
