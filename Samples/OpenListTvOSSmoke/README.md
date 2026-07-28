# OpenList tvOS Smoke

This is an independent tvOS SwiftUI smoke app. It links the locally qualified
`../../artifacts/Openlistlib.xcframework`; it does not use Syncnext or provide
legacy `Alistlib` API compatibility.

In Swift, gomobile imports the callback protocols as
`OpenlistlibEventProtocol` and `OpenlistlibLogCallbackProtocol`; the unsuffixed
names are generated bridge classes and must not be used as Swift protocols.

## Run

From the repository root, first create the canonical artifact:

```sh
./scripts/run-qualification.sh
```

Then generate and open the app project:

```sh
xcodegen generate --spec Samples/OpenListTvOSSmoke/project.yml
open Samples/OpenListTvOSSmoke/OpenListTvOSSmoke.xcodeproj
```

Choose an Apple TV simulator or a connected tvOS device, then run the app.

For an automated device launch, set `OPENLIST_TVOS_AUTOSTART_SMOKE=1` in the
process environment. Before initializing OpenList, the sample resolves
`pan.baidu.com` through the framework's default resolver and fails explicitly
if tvOS system DNS is unavailable.

## Test credentials

Before the one permitted `OpenlistlibInit`, the sample configures the initial
administrator password as `admin`. After initialization it explicitly resets
the test administrator username/password to `admin / admin` and verifies a real
`POST /api/auth/login` response returns a non-empty token.

This is test-only behavior, not a production authentication policy. OpenList's
HTTP server can be reachable from the device network; use a simulator or an
isolated test network and never reuse this sample's `admin / admin` account in
a deployed service.

## Acceptance sequence

1. Press **Prepare + Start**. The system resolver probe for `pan.baidu.com`
   must pass, `OpenlistlibInit` must succeed, and the HTTP endpoint must become
   running within 10 seconds.
2. The app automatically probes `http://127.0.0.1:5244/api/public/settings`.
   It requires HTTP 200 and an object JSON response.
3. The app automatically verifies `admin / admin` with
   `POST /api/auth/login`. It requires OpenList code `200` and a non-empty
   token. **Probe admin login** repeats this check on demand.
4. Press **Shutdown**. The app requires both `IsRunning("http") == false` and
   the `onShutdown("http")` callback within 5 seconds.
5. Press **Prepare + Start** again after a successful shutdown to exercise the
   same initialized process and persistent data directory without a second Init.

Any missing artifact, Init error, endpoint-start callback, bad HTTP response,
timeout, or unexpected process-exit callback is displayed as `FAIL`; the app
does not retry with another endpoint, source, or framework.
