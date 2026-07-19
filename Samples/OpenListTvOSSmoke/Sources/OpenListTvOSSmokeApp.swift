import SwiftUI

@main
struct OpenListTvOSSmokeApp: App {
    @StateObject private var coordinator = OpenListCoordinator()

    var body: some Scene {
        WindowGroup {
            ContentView()
                .environmentObject(coordinator)
        }
    }
}
