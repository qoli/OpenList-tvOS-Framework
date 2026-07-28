#!/usr/bin/env bash
set -euo pipefail

root_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
lock_file="$root_dir/sources.lock.json"
source_dir="$root_dir/.build/work/openlist"
artifact_dir="$root_dir/artifacts/Openlistlib.xcframework"
staging_dir="$root_dir/artifacts/.staging"
temporary_artifact="$staging_dir/Openlistlib.xcframework"
build_log="$root_dir/artifacts/build.log"
workspace_file="$root_dir/.toolchain/go.work"

build_fail() {
  printf 'XCFramework build failed: %s\n' "$*" >&2
  exit 1
}

"$root_dir/scripts/materialize-source.sh"
source "$root_dir/scripts/ensure-toolchain.sh"

[[ -d "$source_dir" ]] || build_fail "materialized source is missing"
[[ -d "$gomobile_source" ]] || build_fail "locked gomobile source is missing"
rm -f "$workspace_file"
pushd "$root_dir/.toolchain" >/dev/null
go work init "$source_dir" "$gomobile_source"
popd >/dev/null
[[ -f "$workspace_file" ]] || build_fail "failed to create the pinned gomobile workspace"
export GOWORK="$workspace_file"
mkdir -p "$root_dir/artifacts"
rm -rf "$staging_dir" "$artifact_dir"
mkdir -p "$staging_dir"
rm -f "$build_log"

core_tag=$(jq -er '.openlist_core.tag' "$lock_file")
core_commit=$(jq -er '.openlist_core.commit' "$lock_file")
frontend_tag=$(jq -er '.frontend.release_tag' "$lock_file")
minimum_tvos=$(jq -er '.build.minimum_tvos' "$lock_file")
go_tags=$(jq -er '.build.go_tags | join(",")' "$lock_file")
built_at=$(date -u '+%Y-%m-%dT%H:%M:%SZ')
ldflags="-s -w -X github.com/OpenListTeam/OpenList/v4/internal/conf.BuiltAt=$built_at -X github.com/OpenListTeam/OpenList/v4/internal/conf.GitAuthor=OpenList-tvOS-Framework -X github.com/OpenListTeam/OpenList/v4/internal/conf.GitCommit=$core_commit -X github.com/OpenListTeam/OpenList/v4/internal/conf.Version=$core_tag -X github.com/OpenListTeam/OpenList/v4/internal/conf.WebVersion=$frontend_tag"

pushd "$source_dir" >/dev/null
go test -tags="$go_tags" ./openlistlib 2>&1 | tee "$build_log"
if [[ ${OPENLIST_TVOS_GOMOBILE_XTRACE:-0} == "1" ]]; then
  printf 'gomobile-netbird bind -x -target=tvos/arm64,tvossimulator/arm64 -tvosversion=%s -tags=%s -o %s ./openlistlib\n' "$minimum_tvos" "$go_tags" "$temporary_artifact" | tee -a "$build_log"
  gomobile-netbird bind -x -target=tvos/arm64,tvossimulator/arm64 -tvosversion="$minimum_tvos" -tags="$go_tags" -ldflags="$ldflags" -o "$temporary_artifact" ./openlistlib 2>&1 | tee -a "$build_log"
else
  printf 'gomobile-netbird bind -target=tvos/arm64,tvossimulator/arm64 -tvosversion=%s -tags=%s -o %s ./openlistlib\n' "$minimum_tvos" "$go_tags" "$temporary_artifact" | tee -a "$build_log"
  gomobile-netbird bind -target=tvos/arm64,tvossimulator/arm64 -tvosversion="$minimum_tvos" -tags="$go_tags" -ldflags="$ldflags" -o "$temporary_artifact" ./openlistlib 2>&1 | tee -a "$build_log"
fi
popd >/dev/null

[[ -d "$temporary_artifact" ]] || build_fail "gomobile reported success without producing an XCFramework"
"$root_dir/scripts/configure-system-linkage.sh" "$temporary_artifact"
mv "$temporary_artifact" "$artifact_dir"
rm -rf "$staging_dir"
printf 'built XCFramework: %s\n' "$artifact_dir"
