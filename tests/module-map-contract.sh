#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
temporary_dir=$(mktemp -d "${TMPDIR:-/tmp}/openlist-module-map-test.XXXXXX")
trap 'rm -rf "$temporary_dir"' EXIT

valid_module_map="$temporary_dir/valid.modulemap"
evil_module_map="$temporary_dir/evil.modulemap"
printf 'framework module "Openlistlib" {\n    link "resolv"\n}\n' > "$valid_module_map"
printf 'framework module "OpenlistlibEvil" {\n}\n' > "$evil_module_map"

"$root_dir/scripts/verify-module-map-name.sh" "$valid_module_map" || {
  printf 'exact Openlistlib module name was rejected\n' >&2
  exit 1
}

if "$root_dir/scripts/verify-module-map-name.sh" "$evil_module_map"; then
  printf 'OpenlistlibEvil must not satisfy the exact module-name contract\n' >&2
  exit 1
fi

grep -Eq '^[[:space:]]*link[[:space:]]+"resolv"[[:space:]]*$' "$valid_module_map" || {
  printf 'libresolv module-map linkage was rejected\n' >&2
  exit 1
}

printf 'exact module-map name and libresolv linkage contract tests passed\n'
