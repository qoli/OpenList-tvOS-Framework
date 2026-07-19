# Upstream provenance

This repository does not yet vendor upstream source code or publish a binary.
The following references are the intended, pinned inputs for the first build
qualification.

| Role | Source | Initial pin |
| --- | --- | --- |
| OpenList core | `OpenListTeam/OpenList` | `v4.2.3` / `a92d59d35c6c24930fba95a24e10d949480efe67` |
| Mobile wrapper reference | `OpenListTeam/OpenList-Mobile` | `04f7dbbcd03dbf440750c9a7cb83c12b26a338f2` |
| tvOS gomobile binder | `netbirdio/gomobile-tvos-fork` | `a56582c0e7c97feda06c4f8a74995129e6b3f89a` |

Every published XCFramework must record these pins plus Go, Xcode and SDK
versions. A failed or unverified dependency qualification must fail the build;
no substitute core or reduced dependency graph may be published.
