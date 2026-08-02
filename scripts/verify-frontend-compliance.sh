#!/usr/bin/env bash
set -euo pipefail

target=${1:-}

compliance_fail() {
  printf 'frontend compliance verification failed: %s\n' "$*" >&2
  exit 1
}

[[ -n $target ]] || compliance_fail "usage: $0 <file-or-directory>"
[[ -e $target ]] || compliance_fail "target is missing: $target"
command -v rg >/dev/null 2>&1 || compliance_fail "required command is unavailable: rg"

for forbidden_literal in \
  'itms-services' \
  'apple-magnifier' \
  'download-manifest' \
  'TrollStore' \
  '/i/:link_name' \
  'software-package' \
  'org.oplist.'
do
  set +e
  LC_ALL=C rg --text --ignore-case --fixed-strings --quiet -- "$forbidden_literal" "$target"
  scan_status=$?
  set -e
  case $scan_status in
    0)
      compliance_fail "forbidden app-installation literal remains: $forbidden_literal"
      ;;
    1)
      ;;
    *)
      compliance_fail "could not scan target for: $forbidden_literal"
      ;;
  esac
done

printf 'frontend compliance verification passed: %s\n' "$target"
