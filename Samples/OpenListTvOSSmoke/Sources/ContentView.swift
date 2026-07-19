import SwiftUI

struct ContentView: View {
    @EnvironmentObject private var coordinator: OpenListCoordinator

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            Text("OpenList tvOS Smoke")
                .font(.largeTitle)
            Text("Phase: \(coordinator.phase.rawValue)")
                .font(.title3)
            Text("HTTP endpoint: 127.0.0.1:\(coordinator.httpPort)")
                .font(.title3)
            Text("Test admin: \(coordinator.testAdminUsername) / \(coordinator.testAdminPassword)")
                .font(.title3)
            Text(coordinator.status)
                .foregroundStyle(coordinator.phase == .failed ? .red : .primary)

            HStack(spacing: 16) {
                Button("Prepare + Start") {
                    coordinator.start()
                }
                .disabled(coordinator.phase == .starting || coordinator.phase == .running || coordinator.phase == .stopping)

                Button("Probe public settings") {
                    coordinator.probePublicSettings()
                }
                .disabled(coordinator.phase != .running)

                Button("Probe admin login") {
                    coordinator.probeAdminLogin()
                }
                .disabled(coordinator.phase != .running)

                Button("Shutdown") {
                    coordinator.shutdown()
                }
                .disabled(coordinator.phase != .running)
            }

            Text("Callback and framework logs")
                .font(.headline)
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 8) {
                    ForEach(Array(coordinator.logLines.enumerated()), id: \.offset) { _, line in
                        Text(line)
                            .font(.caption.monospaced())
                    }
                }
            }
        }
        .padding(48)
    }
}
