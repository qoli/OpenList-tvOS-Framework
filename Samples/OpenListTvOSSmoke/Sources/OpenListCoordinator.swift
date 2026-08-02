import Foundation
import Openlistlib

@MainActor
final class OpenListCoordinator: ObservableObject {
    enum Phase: String {
        case idle = "Idle"
        case starting = "Starting"
        case running = "Running"
        case stopping = "Stopping"
        case stopped = "Stopped"
        case failed = "Failed"
    }

    @Published private(set) var phase: Phase = .idle
    @Published private(set) var status = "Framework loaded. Configure and start OpenList."
    @Published private(set) var logLines: [String] = []

    let httpPort = 5244
    let testAdminUsername = "admin"
    let testAdminPassword = "admin"

    private let eventSink = EventSink()
    private let logSink = LogSink()
    private var shutdownTargets = Set<String>()
    private var startFailure: String?
    private var dataDirectory: URL?
    private var isInitialized = false

    init() {
        eventSink.processExitHandler = { [weak self] code in
            Task { @MainActor [weak self] in
                self?.fail("unexpected OpenList process-exit callback: \(code)")
            }
        }
        eventSink.shutdownHandler = { [weak self] target in
            Task { @MainActor [weak self] in
                let name = target ?? "<nil>"
                self?.shutdownTargets.insert(name)
                self?.appendLog("shutdown callback: \(name)")
            }
        }
        eventSink.startErrorHandler = { [weak self] target, error in
            Task { @MainActor [weak self] in
                let message = "endpoint \(target ?? "<nil>") failed: \(error ?? "<nil>")"
                self?.startFailure = message
                self?.fail(message)
            }
        }
        logSink.logHandler = { [weak self] level, timestamp, message in
            Task { @MainActor [weak self] in
                self?.appendLog("[\(level)] \(timestamp): \(message ?? "<nil>")")
            }
        }
    }

    func start() {
        guard phase != .starting && phase != .running && phase != .stopping else {
            fail("invalid lifecycle transition: start while \(phase.rawValue)")
            return
        }

        do {
            var hostnameResolutionError: NSError?
            guard OpenlistlibVerifyHostnameResolution("pan.baidu.com", &hostnameResolutionError) else {
                fail("system resolver failed for pan.baidu.com: \(hostnameResolutionError?.localizedDescription ?? "no NSError returned")")
                return
            }
            appendLog("system resolver passed for pan.baidu.com")

            let directory = try openListDataDirectory()
            dataDirectory = directory
            shutdownTargets.removeAll()
            startFailure = nil

            if !isInitialized {
                OpenlistlibSetConfigData(directory.path)
                OpenlistlibSetConfigDebug(true)
                OpenlistlibSetConfigLogStd(false)
                OpenlistlibSetConfigNoPrefix(false)

                var initialPasswordError: NSError?
                guard OpenlistlibSetConfigInitialAdminPassword(testAdminPassword, &initialPasswordError) else {
                    fail("OpenlistlibSetConfigInitialAdminPassword failed: \(initialPasswordError?.localizedDescription ?? "no NSError returned")")
                    return
                }
                var initializationError: NSError?
                guard OpenlistlibInit(eventSink, logSink, &initializationError) else {
                    fail("OpenlistlibInit failed: \(initializationError?.localizedDescription ?? "no NSError returned")")
                    return
                }
                var listenerError: NSError?
                guard OpenlistlibConfigureHTTPListener(&listenerError) else {
                    fail("OpenlistlibConfigureHTTPListener failed: \(listenerError?.localizedDescription ?? "no NSError returned")")
                    return
                }
                isInitialized = true
            }

            var passwordError: NSError?
            guard OpenlistlibResetAdminCredentials(testAdminUsername, testAdminPassword, &passwordError) else {
                fail("OpenlistlibResetAdminCredentials failed: \(passwordError?.localizedDescription ?? "no NSError returned")")
                return
            }

            phase = .starting
            status = "Init succeeded. Test account admin / admin is configured; waiting for port \(httpPort)."
            appendLog("configured data directory: \(directory.path)")
            OpenlistlibStart()
            Task { [weak self] in
                await self?.awaitHTTPStart()
            }
        } catch {
            fail("cannot create smoke-app data directory: \(error.localizedDescription)")
        }
    }

    func probePublicSettings() {
        guard phase == .running else {
            fail("cannot probe public settings while \(phase.rawValue)")
            return
        }
        Task { [weak self] in
            await self?.probePublicSettingsEndpoint()
        }
    }

    func probeAdminLogin() {
        guard phase == .running else {
            fail("cannot probe admin login while \(phase.rawValue)")
            return
        }
        Task { [weak self] in
            await self?.probeAdminLoginEndpoint()
        }
    }

    func shutdown() {
        guard phase == .running else {
            fail("invalid lifecycle transition: shutdown while \(phase.rawValue)")
            return
        }
        phase = .stopping
        status = "Shutdown requested; waiting for http shutdown callback."
        OpenlistlibShutdown(5_000)
        var syncError: NSError?
        guard OpenlistlibForceDBSync(&syncError) else {
            fail("OpenlistlibForceDBSync failed: \(syncError?.localizedDescription ?? "no NSError returned")")
            return
        }
        Task { [weak self] in
            await self?.awaitHTTPShutdown()
        }
    }

    private func awaitHTTPStart() async {
        for _ in 0..<40 {
            if startFailure != nil || phase == .failed {
                return
            }
            if OpenlistlibIsRunning("http") {
                phase = .running
                status = "HTTP endpoint on port \(httpPort) is running. Probing /api/public/settings."
                await probePublicSettingsEndpoint()
                return
            }
            do {
                try await Task.sleep(nanoseconds: 250_000_000)
            } catch {
                return
            }
        }
        fail("HTTP endpoint did not become running within 10 seconds")
    }

    private func probePublicSettingsEndpoint() async {
        guard let url = URL(string: "http://127.0.0.1:\(httpPort)/api/public/settings") else {
            fail("invalid canonical public-settings URL")
            return
        }

        do {
            let (data, response) = try await URLSession.shared.data(from: url)
            guard let http = response as? HTTPURLResponse else {
                fail("public-settings probe returned a non-HTTP response")
                return
            }
            guard http.statusCode == 200 else {
                fail("public-settings probe returned HTTP \(http.statusCode)")
                return
            }
            guard try JSONSerialization.jsonObject(with: data) is [String: Any] else {
                fail("public-settings probe returned non-object JSON")
                return
            }
            status = "PASS: HTTP port \(httpPort) and /api/public/settings are available."
            appendLog("public-settings probe on port \(httpPort) returned HTTP 200")
            await probeAdminLoginEndpoint()
        } catch {
            fail("public-settings probe failed: \(error.localizedDescription)")
        }
    }

    private func probeAdminLoginEndpoint() async {
        guard let url = URL(string: "http://127.0.0.1:\(httpPort)/api/auth/login") else {
            fail("invalid canonical admin-login URL")
            return
        }

        do {
            var request = URLRequest(url: url)
            request.httpMethod = "POST"
            request.setValue("application/json", forHTTPHeaderField: "Content-Type")
            request.httpBody = try JSONSerialization.data(withJSONObject: [
                "username": testAdminUsername,
                "password": testAdminPassword
            ])

            let (data, response) = try await URLSession.shared.data(for: request)
            guard let http = response as? HTTPURLResponse else {
                fail("admin-login probe returned a non-HTTP response")
                return
            }
            guard http.statusCode == 200 else {
                fail("admin-login probe returned HTTP \(http.statusCode)")
                return
            }
            guard let object = try JSONSerialization.jsonObject(with: data) as? [String: Any] else {
                fail("admin-login probe returned non-object JSON")
                return
            }
            guard let code = object["code"] as? Int, code == 200 else {
                fail("admin-login probe returned OpenList code \(String(describing: object["code"]))")
                return
            }
            guard let loginData = object["data"] as? [String: Any],
                  let token = loginData["token"] as? String,
                  !token.isEmpty else {
                fail("admin-login probe returned no token")
                return
            }

            status = "PASS: admin / admin login returned a token on port \(httpPort)."
            appendLog("admin-login probe returned a non-empty token")
        } catch {
            fail("admin-login probe failed: \(error.localizedDescription)")
        }
    }

    private func awaitHTTPShutdown() async {
        for _ in 0..<20 {
            if !OpenlistlibIsRunning("http") && shutdownTargets.contains("http") {
                phase = .stopped
                status = "PASS: HTTP endpoint stopped and callback was received."
                return
            }
            do {
                try await Task.sleep(nanoseconds: 250_000_000)
            } catch {
                return
            }
        }
        fail("HTTP endpoint did not stop with an http shutdown callback within 5 seconds")
    }

    private func openListDataDirectory() throws -> URL {
        let applicationSupport = try FileManager.default.url(
            for: .applicationSupportDirectory,
            in: .userDomainMask,
            appropriateFor: nil,
            create: true
        )
        let directory = applicationSupport.appendingPathComponent("OpenListTvOSSmoke", isDirectory: true)
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
        return directory
    }

    private func appendLog(_ line: String) {
        logLines.append(line)
        print("[OpenListTvOSSmoke] \(line)")
    }

    private func fail(_ message: String) {
        phase = .failed
        status = "FAIL: \(message)"
        appendLog(status)
    }
}

private final class EventSink: NSObject, OpenlistlibEventProtocol {
    var processExitHandler: ((Int) -> Void)?
    var shutdownHandler: ((String?) -> Void)?
    var startErrorHandler: ((String?, String?) -> Void)?

    func onProcessExit(_ code: Int) {
        processExitHandler?(code)
    }

    func onShutdown(_ target: String?) {
        shutdownHandler?(target)
    }

    func onStartError(_ target: String?, err: String?) {
        startErrorHandler?(target, err)
    }

    func onPersistenceChanged(_ revision: Int64) {}
}

private final class LogSink: NSObject, OpenlistlibLogCallbackProtocol {
    var logHandler: ((Int16, Int64, String?) -> Void)?

    func onLog(_ level: Int16, timestamp: Int64, message: String?) {
        logHandler?(level, timestamp, message)
    }
}
