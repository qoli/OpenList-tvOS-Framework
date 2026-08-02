#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
temporary_dir=$(mktemp -d)
trap 'rm -rf "$temporary_dir"' EXIT

"$root_dir/scripts/check-lock.sh" >/dev/null

invalid_lock="$temporary_dir/invalid-lock.json"
jq '.build.targets = ["tvos/arm64"]' "$root_dir/sources.lock.json" > "$invalid_lock"
if OPENLIST_TVOS_LOCK_FILE="$invalid_lock" "$root_dir/scripts/check-lock.sh" >"$temporary_dir/output" 2>&1; then
  printf 'expected lock validation to reject a missing simulator target\n' >&2
  exit 1
fi
grep -q 'unexpected target set' "$temporary_dir/output"

invalid_tags_lock="$temporary_dir/invalid-tags-lock.json"
jq '.build.go_tags = ["mobile", "netgo"]' "$root_dir/sources.lock.json" > "$invalid_tags_lock"
if OPENLIST_TVOS_LOCK_FILE="$invalid_tags_lock" "$root_dir/scripts/check-lock.sh" >"$temporary_dir/output" 2>&1; then
  printf 'expected lock validation to reject the pure-Go DNS resolver tag\n' >&2
  exit 1
fi
grep -q 'unexpected Go build tags' "$temporary_dir/output"

invalid_system_libraries_lock="$temporary_dir/invalid-system-libraries-lock.json"
jq '.build.system_libraries = []' "$root_dir/sources.lock.json" > "$invalid_system_libraries_lock"
if OPENLIST_TVOS_LOCK_FILE="$invalid_system_libraries_lock" "$root_dir/scripts/check-lock.sh" >"$temporary_dir/output" 2>&1; then
  printf 'expected lock validation to reject missing libresolv linkage\n' >&2
  exit 1
fi
grep -q 'unexpected system libraries' "$temporary_dir/output"

invalid_wrapper_lock="$temporary_dir/invalid-wrapper-lock.json"
jq '.mobile_wrapper.files["openlistlib/server.go"] = "0000000000000000000000000000000000000000000000000000000000000000"' "$root_dir/sources.lock.json" > "$invalid_wrapper_lock"
if OPENLIST_TVOS_LOCK_FILE="$invalid_wrapper_lock" "$root_dir/scripts/check-lock.sh" >"$temporary_dir/output" 2>&1; then
  printf 'expected lock validation to reject a wrapper digest mismatch\n' >&2
  exit 1
fi
grep -q 'wrapper digest mismatch' "$temporary_dir/output"

invalid_core_patch_lock="$temporary_dir/invalid-core-patch-lock.json"
jq '.openlist_core.patches[1].sha256 = "0000000000000000000000000000000000000000000000000000000000000000"' "$root_dir/sources.lock.json" > "$invalid_core_patch_lock"
if OPENLIST_TVOS_LOCK_FILE="$invalid_core_patch_lock" "$root_dir/scripts/check-lock.sh" >"$temporary_dir/output" 2>&1; then
  printf 'expected lock validation to reject an OpenList core patch digest mismatch\n' >&2
  exit 1
fi
grep -q 'OpenList core patch digest mismatch' "$temporary_dir/output"

invalid_frontend_sanitization_lock="$temporary_dir/invalid-frontend-sanitization-lock.json"
jq '.frontend.sanitization.script_sha256 = "0000000000000000000000000000000000000000000000000000000000000000"' "$root_dir/sources.lock.json" > "$invalid_frontend_sanitization_lock"
if OPENLIST_TVOS_LOCK_FILE="$invalid_frontend_sanitization_lock" "$root_dir/scripts/check-lock.sh" >"$temporary_dir/output" 2>&1; then
  printf 'expected lock validation to reject a frontend sanitization script digest mismatch\n' >&2
  exit 1
fi
grep -q 'frontend sanitization script digest mismatch' "$temporary_dir/output"

if rg -n 'GetOutboundIP|8\\.8\\.8\\.8|1\\.1\\.1\\.1|dns\\.google|cloudflare-dns' "$root_dir/wrapper/openlistlib" >/dev/null; then
  printf 'wrapper must not contain the legacy outbound-IP fallback\n' >&2
  exit 1
fi

if ! rg -q '^\s*_ "github.com/OpenListTeam/OpenList/v4/drivers"$' "$root_dir/wrapper/openlistlib/server.go"; then
  printf 'wrapper must link the complete OpenList storage-driver registry\n' >&2
  exit 1
fi

if ! rg -q '^\s*_ "github.com/OpenListTeam/OpenList/v4/internal/archive"$' "$root_dir/wrapper/openlistlib/server.go"; then
  printf 'wrapper must link the complete OpenList archive registry\n' >&2
  exit 1
fi

if grep '^+' "$root_dir/patches/openlist-core-suppress-initial-admin-password.patch" | grep -E 'fmt\.Printf\(.*adminPassword|initial password is' >/dev/null; then
  printf 'locked OpenList core patch must suppress initial admin password output\n' >&2
  exit 1
fi

if grep '^+' "$root_dir/patches/openlist-core-remove-app-installation-endpoint.patch" | grep -E '/i/:link_name|func Plist|software-package' >/dev/null; then
  printf 'locked OpenList core patch must not add an app-installation endpoint\n' >&2
  exit 1
fi

printf 'lock, frontend sanitization, driver-registry, archive-registry, and no-fallback contract tests passed\n'
