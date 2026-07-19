#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
lock_file="$root_dir/sources.lock.json"
toolchain_root="$root_dir/.toolchain"
gomobile_source="$toolchain_root/src/gomobile-tvos-fork"

toolchain_fail() {
  printf 'toolchain setup failed: %s\n' "$*" >&2
  return 1
}

command -v git >/dev/null 2>&1 || toolchain_fail "git is unavailable"
command -v go >/dev/null 2>&1 || toolchain_fail "go is unavailable"
command -v jq >/dev/null 2>&1 || toolchain_fail "jq is unavailable"
"$root_dir/scripts/check-lock.sh"

export GOTOOLCHAIN
GOTOOLCHAIN=$(jq -er '.build.go_toolchain' "$lock_file")
export GOPATH="$toolchain_root/gopath"
export GOBIN="$toolchain_root/bin"
export PATH="$GOBIN:$PATH"

go_version=$(go version) || toolchain_fail "cannot execute requested Go toolchain: $GOTOOLCHAIN"
[[ $go_version == *"go1.26.4"* ]] || toolchain_fail "expected Go 1.26.4, got: $go_version"

gomobile_repository=$(jq -er '.gomobile_tvos.repository' "$lock_file")
gomobile_commit=$(jq -er '.gomobile_tvos.commit' "$lock_file")
gomobile_patch=$(jq -er '.gomobile_tvos.patch' "$lock_file")

mkdir -p "$GOPATH/pkg/gomobile" "$GOBIN" "$toolchain_root/src"
rm -rf "$gomobile_source"
git clone --quiet "$gomobile_repository" "$gomobile_source"
git -C "$gomobile_source" checkout --quiet --detach "$gomobile_commit"
[[ $(git -C "$gomobile_source" rev-parse HEAD) == "$gomobile_commit" ]] || toolchain_fail "gomobile checkout does not match locked commit"
git -C "$gomobile_source" apply --check "$root_dir/$gomobile_patch"
git -C "$gomobile_source" apply "$root_dir/$gomobile_patch"

pushd "$gomobile_source" >/dev/null
go install ./cmd/gomobile-netbird
go install ./cmd/gobind-netbird
popd >/dev/null

[[ -x "$GOBIN/gomobile-netbird" ]] || toolchain_fail "gomobile-netbird binary was not produced"
[[ -x "$GOBIN/gobind-netbird" ]] || toolchain_fail "gobind-netbird binary was not produced"

printf 'toolchain ready: %s; GOPATH=%s\n' "$go_version" "$GOPATH"
