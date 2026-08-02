#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
lock_file="$root_dir/sources.lock.json"
work_root="$root_dir/.build/work"
staging_dir="$work_root/openlist.staging"
source_dir="$work_root/openlist"
download_dir="$root_dir/.build/downloads"

fail() {
  printf 'materialization failed: %s\n' "$*" >&2
  exit 1
}

require_command() {
  command -v "$1" >/dev/null 2>&1 || fail "required command is unavailable: $1"
}

require_command curl
require_command git
require_command jq
require_command rg
require_command shasum
require_command tar
"$root_dir/scripts/check-lock.sh"

core_repository=$(jq -er '.openlist_core.repository' "$lock_file")
core_tag=$(jq -er '.openlist_core.tag' "$lock_file")
core_commit=$(jq -er '.openlist_core.commit' "$lock_file")
frontend_asset=$(jq -er '.frontend.asset' "$lock_file")
frontend_url=$(jq -er '.frontend.url' "$lock_file")
frontend_sha=$(jq -er '.frontend.sha256' "$lock_file")

mkdir -p "$work_root" "$download_dir"
rm -rf "$staging_dir"

git clone --quiet --depth 1 --branch "$core_tag" "$core_repository" "$staging_dir"
[[ $(git -C "$staging_dir" rev-parse HEAD) == "$core_commit" ]] || fail "OpenList checkout does not match locked commit"
[[ $(git -C "$staging_dir" describe --exact-match --tags HEAD) == "$core_tag" ]] || fail "OpenList checkout does not match locked tag"
while IFS=$'\t' read -r core_patch core_patch_purpose; do
  git -C "$staging_dir" apply --check "$root_dir/$core_patch" ||
    fail "OpenList core patch does not apply to locked commit: $core_patch_purpose"
  git -C "$staging_dir" apply "$root_dir/$core_patch" ||
    fail "failed to apply locked OpenList core patch: $core_patch_purpose"
done < <(jq -r '.openlist_core.patches[] | "\(.path)\t\(.purpose)"' "$lock_file")
if rg -n 'initial password is|fmt\.Printf\(.*adminPassword' "$staging_dir/internal/bootstrap/data/user.go" >/dev/null; then
  fail "OpenList core patch did not suppress initial admin password output"
fi
if rg -n -F 'g.GET("/i/:link_name", handles.Plist)' "$staging_dir/server/router.go" >/dev/null ||
  rg -n -F 'func Plist(c *gin.Context)' "$staging_dir/server/handles/helper.go" >/dev/null; then
  fail "OpenList core still exposes the app-installation manifest endpoint"
fi
"$root_dir/scripts/verify-frontend-compliance.sh" "$staging_dir/server/router.go"
"$root_dir/scripts/verify-frontend-compliance.sh" "$staging_dir/server/handles/helper.go"

frontend_archive="$download_dir/$frontend_asset"
frontend_partial="$frontend_archive.partial"
rm -f "$frontend_partial"
curl --fail --location --silent --show-error --proto '=https' --tlsv1.2 --retry 0 --output "$frontend_partial" "$frontend_url"
[[ $(shasum -a 256 "$frontend_partial" | awk '{print $1}') == "$frontend_sha" ]] || fail "frontend SHA-256 does not match lock"
mv -f "$frontend_partial" "$frontend_archive"

rm -rf "$staging_dir/public/dist"
mkdir -p "$staging_dir/public/dist"
tar -xzf "$frontend_archive" -C "$staging_dir/public/dist"
find "$staging_dir/public/dist" -type f -print -quit | grep -q . || fail "frontend archive extracted no files"
"$root_dir/scripts/sanitize-frontend.sh" "$staging_dir/public/dist"

cp -R "$root_dir/wrapper/openlistlib" "$staging_dir/openlistlib"
[[ -f "$staging_dir/openlistlib/server.go" ]] || fail "wrapper copy is incomplete"

rm -rf "$source_dir"
mv "$staging_dir" "$source_dir"

printf 'materialized OpenList source: %s\n' "$source_dir"
