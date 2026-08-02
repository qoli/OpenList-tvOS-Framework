#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
temporary_dir=$(mktemp -d "${TMPDIR:-/tmp}/openlist-frontend-compliance-test.XXXXXX")
trap 'rm -rf "$temporary_dir"' EXIT

safe_file="$temporary_dir/safe.bin"
unsafe_file="$temporary_dir/unsafe.bin"
printf 'ordinary frontend content\n' > "$safe_file"
printf 'itms-services://?action=download-manifest\n' > "$unsafe_file"

"$root_dir/scripts/verify-frontend-compliance.sh" "$safe_file" >/dev/null
if "$root_dir/scripts/verify-frontend-compliance.sh" "$unsafe_file" >"$temporary_dir/output" 2>&1; then
  printf 'expected frontend compliance verification to reject an installer literal\n' >&2
  exit 1
fi
grep -q 'forbidden app-installation literal remains' "$temporary_dir/output"

dist_dir="$temporary_dir/dist"
mkdir -p "$dist_dir/assets"
for file_name in ipa-modern.js ipa-legacy.js plist-modern.js plist-legacy.js; do
  printf 'source fixture for %s\n' "$file_name" > "$dist_dir/assets/$file_name"
done

fixture_lock="$temporary_dir/fixture-lock.json"
jq -n \
  --arg ipa_modern_sha "$(shasum -a 256 "$dist_dir/assets/ipa-modern.js" | awk '{print $1}')" \
  --arg ipa_legacy_sha "$(shasum -a 256 "$dist_dir/assets/ipa-legacy.js" | awk '{print $1}')" \
  --arg plist_modern_sha "$(shasum -a 256 "$dist_dir/assets/plist-modern.js" | awk '{print $1}')" \
  --arg plist_legacy_sha "$(shasum -a 256 "$dist_dir/assets/plist-legacy.js" | awk '{print $1}')" \
  '{frontend: {sanitization: {files: {
    "assets/ipa-modern.js": {sha256: $ipa_modern_sha, replacement: "disabled-es-module"},
    "assets/ipa-legacy.js": {sha256: $ipa_legacy_sha, replacement: "disabled-system-module"},
    "assets/plist-modern.js": {sha256: $plist_modern_sha, replacement: "disabled-es-module"},
    "assets/plist-legacy.js": {sha256: $plist_legacy_sha, replacement: "disabled-system-module"}
  }}}}' > "$fixture_lock"

OPENLIST_TVOS_LOCK_FILE="$fixture_lock" \
  "$root_dir/scripts/sanitize-frontend.sh" "$dist_dir" >/dev/null
grep -Fxq 'const e=()=>null;export{e as default};' "$dist_dir/assets/ipa-modern.js"
grep -Fxq 'System.register([],function(e){return{setters:[],execute:function(){e("default",()=>null)}}});' "$dist_dir/assets/ipa-legacy.js"
"$root_dir/scripts/verify-frontend-compliance.sh" "$dist_dir" >/dev/null

printf 'frontend compliance contract tests passed\n'
