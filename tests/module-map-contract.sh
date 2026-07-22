#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
temporary_dir=$(mktemp -d "${TMPDIR:-/tmp}/openlist-module-map-test.XXXXXX")
trap 'rm -rf "$temporary_dir"' EXIT

valid_module_map="$temporary_dir/valid.modulemap"
evil_module_map="$temporary_dir/evil.modulemap"
printf 'framework module "Openlistlib" {\n}\n' > "$valid_module_map"
printf 'framework module "OpenlistlibEvil" {\n}\n' > "$evil_module_map"

"$root_dir/scripts/verify-module-map-name.sh" "$valid_module_map" || {
  printf 'exact Openlistlib module name was rejected\n' >&2
  exit 1
}

if "$root_dir/scripts/verify-module-map-name.sh" "$evil_module_map"; then
  printf 'OpenlistlibEvil must not satisfy the exact module-name contract\n' >&2
  exit 1
fi

printf 'exact module-map name contract tests passed\n'
