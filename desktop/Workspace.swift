import SwiftUI

enum Tab: String, CaseIterable {
    case memories = "Memories", inbox = "Review inbox", connections = "Connections", projects = "Projects", activity = "Activity"
    var icon: String {
        switch self {
        case .memories: return "square.stack"
        case .inbox: return "tray"
        case .connections: return "link"
        case .projects: return "folder"
        case .activity: return "clock"
        }
    }
}

final class Workspace: ObservableObject {
    private(set) var remoteGeneration = UUID()
    @Published var remote = false
    @Published var page: Page?
    @Published var tab: Tab = .memories
    @Published var inbox: [Pending] = []
    @Published var query = ""
    @Published var offset = 0
    @Published var vaultPath = ""
    @Published var activity = ""
    @Published var error = ""
    @Published var draft: Draft?
    @Published var practice = false
    @Published var fresh = false

    init(checkSaved: Bool = true) {
        if checkSaved { fresh = call("status").Text == "new" }
    }

    func open(_ operation: String) {
        let response = call(operation)
        if operation != "demo" { fresh = call("status").Text == "new" }
        if let message = response.Error { error = message; return }
        practice = operation == "demo"
        refresh()
    }

    func lock(_ message: String = "") {
        if remote {
            remoteGeneration = UUID()
            remote = false
            return
        }
        let result = call("lock")
        page = nil
        draft = nil
        inbox = []
        query = ""
        offset = 0
        tab = .memories
        activity = ""
        vaultPath = ""
        practice = false
        error = result.Error ?? message
    }

    func refresh() {
        guard query.unicodeScalars.count <= 2000, !query.utf8.contains(0) else {
            error = "Use a shorter search without null characters (2,000 characters maximum)."
            return
        }
        let result = call("list", ["Text": query, "Offset": offset])
        guard let value = result.Page else { lock(result.Error ?? "Vault unavailable."); return }
        page = value
        vaultPath = result.Text ?? ""
        error = ""
        if tab == .inbox {
            let result = call("inbox")
            inbox = result.Inbox ?? []
            error = result.Error ?? ""
        }
        if tab == .activity {
            let result = call("activity")
            activity = result.Text ?? ""
            error = result.Error ?? ""
        }
    }

    func navigate(_ item: Tab) {
        query = ""
        offset = 0
        tab = item
        inbox = []
        activity = ""
        refresh()
    }

    func perform(_ operation: String, _ values: [String: Any]) {
        let response = call(operation, values)
        if let message = response.Error { error = message; return }
        draft = nil
        navigate(tab)
    }
}

struct Draft {
    let op: String
    var memory: Memory?
    var recipient = ""
    var proposal: Pending?
    var space = ""
}

// Select the property wrapper also supported by Command Line Tools without SwiftUI macros.
typealias Local<Value> = SwiftUI.State<Value>
