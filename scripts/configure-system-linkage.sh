#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
artifact_dir=${1:-"$root_dir/artifacts/Openlistlib.xcframework"}

linkage_fail() {
  printf 'system linkage configuration failed: %s\n' "$*" >&2
  exit 1
}

[[ -d "$artifact_dir" ]] || linkage_fail "XCFramework is missing: $artifact_dir"

module_maps=()
while IFS= read -r module_map; do
  module_maps+=("$module_map")
done < <(find "$artifact_dir" -path '*/Openlistlib.framework/Modules/module.modulemap' -type f | sort)

[[ ${#module_maps[@]} -eq 2 ]] || linkage_fail "expected exactly two Openlistlib module maps"

for module_map in "${module_maps[@]}"; do
  "$root_dir/scripts/verify-module-map-name.sh" "$module_map" ||
    linkage_fail "module map does not declare the exact Openlistlib module: $module_map"
  if grep -Eq '^[[:space:]]*link[[:space:]]+"' "$module_map"; then
    linkage_fail "generated module map already contains an unexpected link directive: $module_map"
  fi

  temporary_file=$(mktemp "${module_map}.XXXXXX") ||
    linkage_fail "cannot create temporary module map beside $module_map"
  awk '
    /^[[:space:]]*}[[:space:]]*$/ && !inserted {
      print "    link \"resolv\""
      inserted = 1
    }
    { print }
    END {
      if (!inserted) {
        exit 1
      }
    }
  ' "$module_map" > "$temporary_file" || {
    rm -f "$temporary_file"
    linkage_fail "cannot add the resolv linkage contract: $module_map"
  }
  module_map_mode=$(stat -f '%Lp' "$module_map") ||
    linkage_fail "cannot inspect module map permissions: $module_map"
  chmod "$module_map_mode" "$temporary_file"
  mv -f "$temporary_file" "$module_map"
  grep -Eq '^[[:space:]]*link[[:space:]]+"resolv"[[:space:]]*$' "$module_map" ||
    linkage_fail "resolv linkage contract is missing after rewrite: $module_map"
done

printf 'configured Openlistlib system linkage: resolv\n'
