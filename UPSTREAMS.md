# Upstream provenance

This repository does not vendor OpenList core or frontend source code and does
not publish a binary. The following are the locked inputs for local build
qualification; see `sources.lock.json` for canonical URLs and digests.

| Role | Source | Initial pin |
| --- | --- | --- |
| OpenList core | `OpenListTeam/OpenList` | `v4.2.3` / `a92d59d35c6c24930fba95a24e10d949480efe67` |
| Mobile wrapper reference | `OpenListTeam/OpenList-Mobile` | `04f7dbbcd03dbf440750c9a7cb83c12b26a338f2` |
| tvOS gomobile binder | `netbirdio/gomobile-tvos-fork` | `a56582c0e7c97feda06c4f8a74995129e6b3f89a` |

The tracked `wrapper/openlistlib` directory is a deliberately reduced,
AGPL-licensed derivative of the OpenList-Mobile wrapper. It preserves only
configuration, lifecycle and log/event interfaces needed to bind OpenList. It
also explicitly links OpenList's complete storage-driver registry because the
mobile wrapper invokes `bootstrap` directly instead of the normal `cmd`
entrypoint. It does not preserve the legacy outbound-IP helper or its
`localhost` fallback.

The locked core patches remove the upstream bootstrap statement that prints the
generated or configured initial administrator password to stdout, and remove
the `GET /i/:link_name` application-installation manifest route together with
its software-package plist generator. Their paths, purposes and SHA-256 values
are part of the source lock and generated provenance. Materialization fails if
either patch does not apply exactly to the pinned core commit.

The complete locked frontend release archive is verified before extraction.
Materialization then deletes the four SHA-256-pinned IPA/TIPA and plist
installer preview chunks and removes TrollStore installation labels from six
SHA-256-pinned locale chunks before OpenList embeds the frontend. The sanitizer
identity is part of the source lock. Both produced framework binary slices are
independently scanned for all prohibited installation schemes, labels, route
and manifest markers. This tvOS-specific transformation does not modify
unrelated OpenList frontend behavior.

Every produced XCFramework records these pins plus Go, Xcode and SDK versions.
A failed or unverified dependency qualification fails the build; no substitute
core, proxy source or reduced dependency graph may be published.
