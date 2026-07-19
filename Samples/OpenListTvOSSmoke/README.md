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

## Acceptance sequence

1. Press **Prepare + Start**. `OpenlistlibInit` must succeed and the HTTP
   endpoint must become running within 10 seconds.
2. The app automatically probes `http://127.0.0.1:5244/api/public/settings`.
   It requires HTTP 200 and an object JSON response.
3. Press **Shutdown**. The app requires both `IsRunning("http") == false` and
   the `onShutdown("http")` callback within 5 seconds.
4. Press **Prepare + Start** again after a successful shutdown to exercise the
   same persistent data directory and the wrapper's hook re-registration.

Any missing artifact, Init error, endpoint-start callback, bad HTTP response,
timeout, or unexpected process-exit callback is displayed as `FAIL`; the app
does not retry with another endpoint, source, or framework.
