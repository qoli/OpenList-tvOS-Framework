#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
"$root_dir/scripts/build-xcframework.sh"
"$root_dir/scripts/verify-xcframework.sh"
