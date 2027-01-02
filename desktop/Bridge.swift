import Foundation

// Field names follow the Go owner DTOs. No command interpreter or external IPC.
struct Memory: Decodable {
    let ID, Space, Kind, Body: String
    let Rev: Int
    let Recipients: [String]
    let Unsupported: Bool
}

struct Connection: Decodable {
    let ID, Space, Scope: String
}

struct Pending: Decodable {
    let ID, Space, Text, Sender, Kind, Target, Previous: String
}

struct Page: Decodable {
    let Records: [Memory]
    let Spaces: [String]
    let Connections: [Connection]
    let More: Bool
}

struct RemoteItem: Decodable {
    let id, text: String
    let revision: Int
}

struct RemotePage: Decodable {
    let Items: [RemoteItem]?
    let Truncated: Bool
}

struct Response: Decodable {
    var Results: RemotePage?
    var Page: Page?
    var Text: String?
    var Error: String?
    var Inbox: [Pending]?
}

func call(_ op: String, _ values: [String: Any] = [:]) -> Response {
    var request = values
    request["Op"] = op
    let failure = Response(Error: "Vault response unavailable.")
    guard let data = try? JSONSerialization.data(withJSONObject: request) else { return failure }
    var bytes = Array(data) + [0]
    return bytes.withUnsafeMutableBytes { buffer in
        guard let ptr = VaultAction(buffer.baseAddress?.assumingMemoryBound(to: CChar.self)) else { return failure }
        defer { free(ptr) }
        let payload = Data(bytes: ptr, count: strlen(ptr))
        return (try? JSONDecoder().decode(Response.self, from: payload)) ?? failure
    }
}

func selfTest() -> Bool {
    guard call("list").Error != nil,
          call("remote", ["Device": ["Action": "config", "Host": "vault.example", "User": "fixture",
                                      "Key": "/example/key", "Hosts": "/example/hosts"]]).Text?.contains("memosatchel-v1") == true
    else { return false }
    let workspace = Workspace(checkSaved: false)
    let generation = workspace.remoteGeneration
    workspace.remote = true
    workspace.lock()
    guard !workspace.remote, workspace.remoteGeneration != generation else { return false }
    workspace.open("demo")
    defer { _ = call("lock") }
    workspace.query = String(repeating: "x", count: 2001)
    workspace.refresh()
    guard !workspace.error.isEmpty, workspace.page != nil else { return false }
    workspace.navigate(.inbox)
    guard workspace.inbox.count == 1 else { return false }
    guard let page = call("list").Page, let first = page.Records.first,
          page.Connections.count == 2, first.Recipients.isEmpty,
          let proposal = call("inbox").Inbox?.first,
          call("approve", ["ID": proposal.ID]).Error == nil else { return false }
    let grant: [String: Any] = ["ID": first.ID, "Rev": first.Rev, "To": "Builder", "Text": "atomic transfer"]
    let view = ["To": "Builder", "Text": "atomic"]
    guard call("share", grant).Error == nil, let text = call("view", view).Text,
          text.contains("atomic transfer"), !text.contains("pricing"),
          call("withdraw", grant).Error == nil, call("view", view).Text == nil else { return false }
    workspace.draft = Draft(op: "edit", memory: first)
    workspace.lock()
    return call("list").Error != nil && workspace.page == nil && workspace.inbox.isEmpty && workspace.draft == nil
}
