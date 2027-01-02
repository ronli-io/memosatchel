import SwiftUI

struct Editor: View {
    @ObservedObject var model: Workspace
    let page: Page
    let draft: Draft
    @Local private var text = ""
    @Local private var space = ""
    @Local private var recipient = ""
    @Local private var scope = "read"
    @Local private var preview = ""
    @Local private var confirming = false

    var readers: [Connection] {
        page.Connections.filter { $0.Space == draft.memory?.Space && $0.Scope != "propose" }
    }

    var title: String {
        switch draft.op {
        case "add": return "New private memory"
        case "edit": return "Save new version"
        case "delete": return "Delete all versions"
        case "share": return "Share approved wording"
        case "withdraw": return "Withdraw from " + recipient
        case "revoke": return "Revoke " + recipient
        case "space": return "Create project"
        case "connect": return "Create connection"
        case "view": return "Search as " + recipient
        case "pair": return "Pair a device with " + recipient
        case "setup": return "Connect " + recipient
        case "approve": return "Approve privately"
        default: return "Reject proposal"
        }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            HStack {
                Text(title).font(.largeTitle.bold())
                Spacer()
                Button("Cancel") { model.draft = nil; model.error = "" }.keyboardShortcut(.cancelAction)
            }
            if let record = draft.memory {
                Text("Private  ·  \(record.Space)  ·  Version \(record.Rev)").foregroundStyle(rust).bold()
                Text(verbatim: record.Body).card()
                if record.Unsupported { Text("Supporting evidence unavailable. Review before sharing.").foregroundStyle(rust) }
            }
            if let proposal = draft.proposal {
                Text("Untrusted suggestion from \(proposal.Sender) in \(proposal.Space)").bold()
                if !proposal.Target.isEmpty {
                    Text("Currently saved")
                    Text(verbatim: proposal.Previous).card()
                    if draft.op == "approve" { Text("Approval replaces this version and removes existing grants.").foregroundStyle(rust) }
                }
                Text("Proposed wording")
                Text(verbatim: proposal.Text).card()
            }
            if draft.op == "add" || draft.op == "connect" {
                Picker("Project", selection: $space) {
                    ForEach(page.Spaces, id: \.self) { Text($0) }
                }
            }
            fields
            if !model.error.isEmpty { Text(model.error).foregroundStyle(rust) }
            if !["setup", "view", "pair"].contains(draft.op) {
                Button(draft.op == "share" && !confirming ? "Review outgoing text" : title) {
                    if draft.op == "share" && !confirming {
                        confirming = true
                    } else {
                        model.perform(draft.op, ["Text": text, "Space": space, "To": recipient, "Scope": scope,
                            "ID": draft.memory?.ID ?? draft.proposal?.ID ?? "", "Rev": draft.memory?.Rev ?? 0])
                    }
                }.buttonStyle(.borderedProminent)
                 .disabled((draft.op == "share" && (recipient.isEmpty || text.isEmpty)) ||
                           (draft.op == "connect" && recipient.isEmpty) ||
                           (draft.op == "space" && space.isEmpty) ||
                           (["edit","add"].contains(draft.op) && text.isEmpty))
            }
        }.controlSize(.large).onAppear {
            space = draft.space.isEmpty && draft.op != "space" ? page.Spaces.first ?? "" : draft.space
            recipient = draft.recipient
            if draft.op == "edit" { text = draft.memory?.Body ?? "" }
        }
    }

    @ViewBuilder var fields: some View {
        switch draft.op {
        case "space", "connect":
            Text("Start with a capital letter. Use up to 32 English letters, digits or underscores.")
            if draft.op == "connect" {
                TextField("Connection name", text: $recipient)
                Picker("Access", selection: $scope) {
                    Text("Read approved wording only").tag("read")
                    Text("Propose for manual review only").tag("propose")
                    Text("Read approved wording and propose edits").tag("both")
                }
                Text("Access continues until revoked. This creates a local credential readable by software with your account’s permissions.").foregroundStyle(rust)
            } else { TextField("Project name", text: $space) }
        case "share":
            if confirming {
                Text("Exact outgoing text for \(recipient)").bold()
                Text(verbatim: text).card()
                Text("This replaces any previous wording for this recipient. Access lasts until withdrawn, corrected or revoked. Recipients can keep earlier results.").foregroundStyle(rust)
                Button("Change wording") { confirming = false }
            } else if readers.isEmpty {
                Text("First create a read connection in this project under Connections.")
            } else {
                Picker("Recipient", selection: $recipient) {
                    Text("Choose a reader").tag("")
                    ForEach(readers, id: \.ID) { Text($0.ID).tag($0.ID) }
                }
                TextField("Write only the words you want to share", text: $text, axis: .vertical)
                Text("Use one line of visible text. Private text is never filled in automatically.")
            }
        case "view":
            TextField("Search approved wording", text: $text).onChange(of: text) { _, _ in preview = "" }
            Button("Search") {
                let response = call("view", ["To": recipient, "Text": text])
                model.error = response.Error ?? ""
                preview = response.Error == nil ? response.Text ?? "No visible matches" : ""
            }.disabled(text.isEmpty)
            if !preview.isEmpty { Text(verbatim: preview).card() }
        case "pair":
            Text("Experimental · Use a dedicated connection and an isolated account with existing SSH access. Verify the other device’s public key independently. Never enter a private key.")
            TextField("ssh-ed25519 public key", text: $text).onChange(of: text) { _, _ in preview = "" }
            Button("Preview restricted key entry") {
                let helper = Bundle.main.bundleURL.appendingPathComponent("Contents/Helpers/memosatchel").path
                let response = call("pair", ["To": recipient, "Text": text, "Helper": helper])
                model.error = response.Error ?? ""
                preview = response.Text ?? ""
            }.disabled(text.isEmpty)
            if !preview.isEmpty {
                Text("Review the full line with the host administrator before installing it. No SSH settings have changed. Anyone holding the matching key can use this connection until revoked.").foregroundStyle(rust)
                Text(verbatim: preview).font(.system(.callout, design: .monospaced)).textSelection(.enabled).card()
            }
        case "setup":
            Text("For a trusted local MCP client, use this executable and three separate arguments. Keep MemoSatchel open and unlocked. Never paste token files into the client.")
            Text(verbatim: Bundle.main.bundleURL.appendingPathComponent("Contents/Helpers/memosatchel").path).textSelection(.enabled).card()
            Text(verbatim: "stdio\n" + model.vaultPath + "\n" + recipient).textSelection(.enabled).card()
            Text("A remote model provider may receive and retain results. No external assistant is certified.").foregroundStyle(rust)
        case "add", "edit":
            TextField("Enter a synthetic fact", text: $text, axis: .vertical).lineLimit(3...12)
            Text(draft.op == "edit" ? "A correction removes all current sharing permissions." : "Saved privately until you choose a recipient and write a separate version.")
        case "delete":
            Text("This permanently removes the memory, its history and grants from this vault. Backups and recipients may still have copies.").foregroundStyle(rust)
        case "withdraw", "revoke":
            Text(draft.op == "revoke" ? "Permanently disable this connection for all clients. Earlier results may remain with them." : "Stop future access to this memory. Earlier results may still be saved.").foregroundStyle(rust)
        default: EmptyView()
        }
    }
}
