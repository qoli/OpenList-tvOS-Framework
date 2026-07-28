import SwiftUI

@main
struct OpenListTvOSSmokeApp: App {
    @StateObject private var coordinator = OpenListCoordinator()

    var body: some Scene {
        WindowGroup {
            ContentView()
                .environmentObject(coordinator)
                .task {
                    if ProcessInfo.processInfo.environment["OPENLIST_TVOS_AUTOSTART_SMOKE"] == "1" {
                        coordinator.start()
                    }
                }
        }
    }
}
