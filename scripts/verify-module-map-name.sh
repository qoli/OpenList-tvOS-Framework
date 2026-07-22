#!/usr/bin/env bash
set -euo pipefail

[[ $# == 1 && -f "$1" ]] || exit 1

LC_ALL=C grep -Eq '^[[:space:]]*(framework[[:space:]]+)?module[[:space:]]+("Openlistlib"|Openlistlib)[[:space:]]*\{[[:space:]]*$' "$1"
