#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
"$root_dir/tests/lock-contract.sh"
"$root_dir/tests/frontend-compliance-contract.sh"
"$root_dir/tests/artifact-digest-contract.sh"
"$root_dir/tests/module-map-contract.sh"
"$root_dir/scripts/build-xcframework.sh"
"$root_dir/scripts/verify-xcframework.sh"
"$root_dir/scripts/verify-swift-smoke-link.sh"
