#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
temporary_dir=$(mktemp -d "${TMPDIR:-/tmp}/openlist-frontend-compliance-test.XXXXXX")
trap 'rm -rf "$temporary_dir"' EXIT

safe_file="$temporary_dir/safe.bin"
printf 'ordinary frontend content\n' > "$safe_file"

"$root_dir/scripts/verify-frontend-compliance.sh" "$safe_file" >/dev/null
for forbidden_literal in 'itms-services' 'apple-magnifier' 'download-manifest' 'TrollStore' '/i/:link_name' 'software-package' 'org.oplist.'; do
  unsafe_file="$temporary_dir/unsafe-$(printf '%s' "$forbidden_literal" | shasum | awk '{print $1}').bin"
  printf '%s\n' "$forbidden_literal" > "$unsafe_file"
  if "$root_dir/scripts/verify-frontend-compliance.sh" "$unsafe_file" >"$temporary_dir/output" 2>&1; then
    printf 'expected frontend compliance verification to reject %s\n' "$forbidden_literal" >&2
    exit 1
  fi
  grep -q "forbidden app-installation literal remains: $forbidden_literal" "$temporary_dir/output"
done

dist_dir="$temporary_dir/dist"
mkdir -p "$dist_dir/assets"
for file_name in ipa-modern.js ipa-legacy.js plist-modern.js plist-legacy.js; do
  printf 'source fixture for %s\n' "$file_name" > "$dist_dir/assets/$file_name"
done
for file_name in entry-en-modern.js entry-en-legacy.js entry-zh-modern.js entry-zh-legacy.js entry-tw-modern.js entry-tw-legacy.js; do
  printf 'translation fixture with TrollStore for %s\n' "$file_name" > "$dist_dir/assets/$file_name"
done

fixture_lock="$temporary_dir/fixture-lock.json"
jq -n \
  --arg ipa_modern_sha "$(shasum -a 256 "$dist_dir/assets/ipa-modern.js" | awk '{print $1}')" \
  --arg ipa_legacy_sha "$(shasum -a 256 "$dist_dir/assets/ipa-legacy.js" | awk '{print $1}')" \
  --arg plist_modern_sha "$(shasum -a 256 "$dist_dir/assets/plist-modern.js" | awk '{print $1}')" \
  --arg plist_legacy_sha "$(shasum -a 256 "$dist_dir/assets/plist-legacy.js" | awk '{print $1}')" \
  --arg entry_en_modern_sha "$(shasum -a 256 "$dist_dir/assets/entry-en-modern.js" | awk '{print $1}')" \
  --arg entry_en_legacy_sha "$(shasum -a 256 "$dist_dir/assets/entry-en-legacy.js" | awk '{print $1}')" \
  --arg entry_zh_modern_sha "$(shasum -a 256 "$dist_dir/assets/entry-zh-modern.js" | awk '{print $1}')" \
  --arg entry_zh_legacy_sha "$(shasum -a 256 "$dist_dir/assets/entry-zh-legacy.js" | awk '{print $1}')" \
  --arg entry_tw_modern_sha "$(shasum -a 256 "$dist_dir/assets/entry-tw-modern.js" | awk '{print $1}')" \
  --arg entry_tw_legacy_sha "$(shasum -a 256 "$dist_dir/assets/entry-tw-legacy.js" | awk '{print $1}')" \
  '{frontend: {sanitization: {files: {
    "assets/ipa-modern.js": {sha256: $ipa_modern_sha, action: "remove-installer-preview"},
    "assets/ipa-legacy.js": {sha256: $ipa_legacy_sha, action: "remove-installer-preview"},
    "assets/plist-modern.js": {sha256: $plist_modern_sha, action: "remove-installer-preview"},
    "assets/plist-legacy.js": {sha256: $plist_legacy_sha, action: "remove-installer-preview"},
    "assets/entry-en-modern.js": {sha256: $entry_en_modern_sha, action: "remove-trollstore-label"},
    "assets/entry-en-legacy.js": {sha256: $entry_en_legacy_sha, action: "remove-trollstore-label"},
    "assets/entry-zh-modern.js": {sha256: $entry_zh_modern_sha, action: "remove-trollstore-label"},
    "assets/entry-zh-legacy.js": {sha256: $entry_zh_legacy_sha, action: "remove-trollstore-label"},
    "assets/entry-tw-modern.js": {sha256: $entry_tw_modern_sha, action: "remove-trollstore-label"},
    "assets/entry-tw-legacy.js": {sha256: $entry_tw_legacy_sha, action: "remove-trollstore-label"}
  }}}}' > "$fixture_lock"

OPENLIST_TVOS_LOCK_FILE="$fixture_lock" \
  "$root_dir/scripts/sanitize-frontend.sh" "$dist_dir" >/dev/null
[[ ! -e "$dist_dir/assets/ipa-modern.js" ]]
[[ ! -e "$dist_dir/assets/ipa-legacy.js" ]]
[[ ! -e "$dist_dir/assets/plist-modern.js" ]]
[[ ! -e "$dist_dir/assets/plist-legacy.js" ]]
grep -Fq 'Unavailable' "$dist_dir/assets/entry-en-modern.js"
"$root_dir/scripts/verify-frontend-compliance.sh" "$dist_dir" >/dev/null

printf 'frontend compliance contract tests passed\n'
