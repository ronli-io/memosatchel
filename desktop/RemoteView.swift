import SwiftUI

// Connection inputs, results and drafts live only for this view's lifetime.
// The host remains the sole owner of revisions, grants and approval decisions.
struct RemoteView: View {
    @ObservedObject var model: Workspace
    @Local private var host = ""
    @Local private var user = ""
    @Local private var key = ""
    @Local private var hosts = ""
    @Local private var configured = false
    @Local private var config = ""
    @Local private var query = ""
    @Local private var text = ""
    @Local private var target: RemoteItem?
    @Local private var results: [RemoteItem] = []
    @Local private var status = ""
    @Local private var busy = false
    @Local private var nonce = UUID().uuidString

    var profile: [String: String] {
        ["Host": host, "User": user, "Key": key, "Hosts": hosts]
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                HStack {
                    Label("Remote vault", systemImage: "network").font(.largeTitle.bold())
                    Spacer()
                    Button("Close") {
                        NSApp.sendAction(#selector(Delegate.lock), to: NSApp.delegate, from: nil)
                    }
                }
                if configured {
                    Text("Remote  ·  " + user + "@" + host).font(.headline).foregroundStyle(rust)
                    Text("Each action contacts the host. Results are a snapshot. Search again to check for changes.")
                    HStack {
                        TextField("Search approved wording", text: $query)
                            .onChange(of: query) { _, _ in results = []; status = "" }
                        Button("Search") { send("search") }.disabled(query.isEmpty)
                    }.disabled(target != nil)
                    if busy { ProgressView().controlSize(.small) }
                    if !status.isEmpty { Text(status).foregroundStyle(rust) }
                    ForEach(results.indices, id: \.self) { index in
                        let item = results[index]
                        VStack(alignment: .leading, spacing: 10) {
                            Text("Shared version \(item.revision)").font(.headline)
                            Text(verbatim: item.text)
                            Button("Propose an update") { target = item; text = ""; nonce = UUID().uuidString }.disabled(target != nil || !text.isEmpty)
                        }.card()
                    }
                    VStack(alignment: .leading, spacing: 12) {
                        if let item = target {
                            Text("Update proposal for version \(item.revision)").font(.headline)
                            Text(verbatim: item.text)
                            Text("The owner will review this as a replacement for the private version.").foregroundStyle(rust)
                            Button("Cancel update") { target = nil; text = ""; nonce = UUID().uuidString }
                        } else {
                            Text("Propose a new memory").font(.headline)
                        }
                        TextField("Synthetic facts only", text: $text, axis: .vertical).lineLimit(2...8)
                            .onChange(of: text) { _, _ in nonce = UUID().uuidString }
                        Button("Send for owner review") { send("submit") }
                            .disabled(text.isEmpty).buttonStyle(.borderedProminent)
                    }.card()
                    DisclosureGroup("MCP configuration for a trusted assistant on this device") {
                        Text("This grants the assistant the same access as this device. Pair a separate key for independent access and revocation.")
                        Text(verbatim: config).font(.system(.callout, design: .monospaced)).textSelection(.enabled).card()
                    }
                } else {
                    Text("Experimental  ·  Synthetic data only").foregroundStyle(rust)
                    Text("Use an existing SSH pairing with an owner-controlled Mac. The host must be awake and unlocked. The host owner reviews every change.")
                    VStack(alignment: .leading, spacing: 14) {
                        TextField("Host name or IP address", text: $host)
                        TextField("SSH account on host", text: $user)
                        TextField("Absolute path to dedicated identity file", text: $key)
                        TextField("Absolute path to verified known_hosts file", text: $hosts)
                        Text("Enter file paths only. Never paste private key material. No connection opens until you search or send a proposal.")
                        Button("Use this profile") {
                            let response = call("remote", ["Device": profile.merging(["Action": "config"]) { a, _ in a }])
                            config = response.Text ?? ""
                            configured = !config.isEmpty
                            status = configured ? "" : "Check the host, account and absolute paths."
                        }.buttonStyle(.borderedProminent)
                    }.card()
                    if !status.isEmpty { Text(status).foregroundStyle(rust) }
                }
            }.padding(38).controlSize(.large).disabled(busy)
        }
    }

    func send(_ action: String) {
        guard !busy else { return }
        var values: [String: Any] = profile
        values["Action"] = action
        values["Text"] = action == "search" ? query : text
        if action == "submit" {
            values["ID"] = target?.id ?? ""
            values["Rev"] = target?.revision ?? 0
            values["Nonce"] = nonce
        }
        busy = true
        results = []
        status = ""
        let generation = model.remoteGeneration
        let request = values
        DispatchQueue.global(qos: .userInitiated).async {
            let response = call("remote", ["Device": request])
            DispatchQueue.main.async {
                guard model.remote && model.remoteGeneration == generation else { return }
                busy = false
                if let error = response.Error { status = error; return }
                if action == "search" {
                    results = response.Results?.Items ?? []
                    if results.isEmpty { status = "No approved matches." }
                    if response.Results?.Truncated == true { status = "Results limited. Narrow your search." }
                } else {
                    text = ""
                    target = nil
                    nonce = UUID().uuidString
                    status = "Submitted for private review. The owner must separately share the approved version."
                }
            }
        }
    }
}
