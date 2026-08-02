#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
lock_file=${OPENLIST_TVOS_LOCK_FILE:-"$root_dir/sources.lock.json"}
dist_dir=${1:-}

sanitize_fail() {
  printf 'frontend sanitization failed: %s\n' "$*" >&2
  exit 1
}

[[ -n $dist_dir ]] || sanitize_fail "usage: $0 <frontend-dist-directory>"
[[ -d $dist_dir ]] || sanitize_fail "frontend dist directory is missing: $dist_dir"
command -v jq >/dev/null 2>&1 || sanitize_fail "required command is unavailable: jq"
command -v shasum >/dev/null 2>&1 || sanitize_fail "required command is unavailable: shasum"

file_count=$(jq -er '.frontend.sanitization.files | length' "$lock_file") ||
  sanitize_fail "frontend sanitization file lock is unavailable"
[[ $file_count == "4" ]] || sanitize_fail "expected exactly four locked installer modules"

while IFS=$'\t' read -r relative_path expected_sha replacement; do
  [[ -n $relative_path && -n $expected_sha && -n $replacement ]] ||
    sanitize_fail "incomplete frontend sanitization file lock"
  target_file="$dist_dir/$relative_path"
  [[ -f $target_file ]] || sanitize_fail "locked installer module is missing: $relative_path"
  actual_sha=$(shasum -a 256 "$target_file" | awk '{print $1}')
  [[ $actual_sha == "$expected_sha" ]] ||
    sanitize_fail "installer module digest mismatch: $relative_path"

  case $replacement in
    disabled-es-module)
      printf '%s\n' 'const e=()=>null;export{e as default};' > "$target_file"
      ;;
    disabled-system-module)
      printf '%s\n' 'System.register([],function(e){return{setters:[],execute:function(){e("default",()=>null)}}});' > "$target_file"
      ;;
    *)
      sanitize_fail "unsupported replacement contract for $relative_path: $replacement"
      ;;
  esac
done < <(
  jq -r '.frontend.sanitization.files | to_entries[] | "\(.key)\t\(.value.sha256)\t\(.value.replacement)"' "$lock_file"
)

"$root_dir/scripts/verify-frontend-compliance.sh" "$dist_dir"
printf 'sanitized locked frontend installer modules: %s\n' "$dist_dir"
