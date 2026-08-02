# OpenList tvOS Framework Contract

## Product boundary

This repository builds an embedded OpenList framework for Syncnext on tvOS. It
must not expose, preview, generate, launch, or advertise any application
installation mechanism.

The prohibited surface includes all of the following:

- IPA, TIPA, and plist installer previews in the embedded frontend.
- The `itms-services` URL scheme and `download-manifest` action.
- TrollStore installation UI, labels, or URL schemes, including
  `apple-magnifier`.
- The OpenList `GET /i/:link_name` installation-manifest endpoint and its plist
  generator.

Do not replace these features with hidden fallbacks, alternate schemes, renamed
routes, inert UI, or runtime-only blocking. Remove them from materialized source
before Go embedding and compilation.

## Locked transformation contract

- Every upstream core patch and frontend transformation must be replayable,
  SHA-256 locked in `sources.lock.json`, and fail closed on any upstream drift.
- Installer preview chunks must be absent after frontend sanitization. A no-op
  replacement module is not sufficient.
- Core materialization must remove both the `/i/:link_name` route registration
  and its manifest handler.
- Frontend and materialized core compliance checks are mandatory before binding.

## Qualification and release gates

- `scripts/run-qualification.sh` must build exactly the tvOS device arm64 and
  tvOS Simulator arm64 slices.
- Qualification must directly scan the binary in each produced framework slice
  for every prohibited installation marker. Scanning source or only one slice
  is insufficient.
- Syncnext owns the final distribution boundary. Its Fastlane release flow must
  scan the newly exported final IPA after `build_app` and before any upload.
- A missing artifact, unavailable scanner, extraction failure, scan error, or
  prohibited marker is a terminal failure. Do not warn and continue.

## Change and validation discipline

When any OpenList core or frontend pin changes, re-audit the complete installer
surface, update exact file and patch digests, run full framework qualification,
synchronize the exact framework pin into Syncnext, build the final Syncnext IPA,
and run its release gate. A green framework build alone is not release proof.

Do not push framework commits, publish artifacts, update Syncnext, upload to
TestFlight/App Store, or install on an Apple TV unless the user explicitly
authorizes that separate action.
