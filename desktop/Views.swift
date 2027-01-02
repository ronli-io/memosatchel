import SwiftUI

let rust = Color(red: 0.74, green: 0.26, blue: 0.07)
let paper = Color(red: 1, green: 0.98, blue: 0.94)
let ink = Color(red: 0.15, green: 0.13, blue: 0.11)

extension View {
    func card() -> some View {
        self.frame(maxWidth: .infinity, alignment: .leading).padding(20)
            .background(.white, in: RoundedRectangle(cornerRadius: 16))
            .overlay(RoundedRectangle(cornerRadius: 16).stroke(.black.opacity(0.09)))
    }
}

struct Root: View {
    @ObservedObject var model: Workspace
    var body: some View {
        Group {
            if let page = model.page {
                HStack(spacing: 0) {
                    sidebar
                    Divider()
                    ScrollView {
                        VStack(alignment: .leading, spacing: 16) {
                            if let draft = model.draft {
                                Editor(model: model, page: page, draft: draft)
                            } else {
                                HStack {
                                    Text(model.tab.rawValue).font(.largeTitle.bold())
                                    Spacer()
                                    Button("Refresh", systemImage: "arrow.clockwise") { model.refresh() }
                                }
                                if !model.error.isEmpty { Text(model.error).foregroundStyle(rust) }
                                contents(page)
                            }
                        }.padding(30)
                    }.id(model.draft?.op ?? model.tab.rawValue)
                }
            } else if model.remote { RemoteView(model: model).id(model.remoteGeneration) } else { Welcome(model: model) }
        }
        .frame(minWidth: 860, maxWidth: .infinity, minHeight: 610, maxHeight: .infinity)
        .foregroundStyle(ink).background(paper).tint(rust).preferredColorScheme(.light)
        .autocorrectionDisabled()
    }

    var sidebar: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack {
                Image(nsImage: NSApp.applicationIconImage).resizable().frame(width: 38, height: 38)
                Text("MemoSatchel").font(.title3.bold())
            }.padding(.bottom, 32)
            ForEach(Tab.allCases, id: \.self) { item in
                Button { model.navigate(item) } label: {
                    Label(item.rawValue, systemImage: item.icon)
                        .frame(maxWidth: .infinity, alignment: .leading).padding(11)
                        .background(model.tab == item ? rust.opacity(0.12) : .clear, in: RoundedRectangle(cornerRadius: 9))
                }.buttonStyle(.plain).disabled(model.draft != nil)
            }
            Spacer()
            Text(model.practice ? "Practice vault" : "On this Mac").font(.headline)
            Text(model.practice ? "Locking ends this sample and discards all changes." : "Local alpha · Sample data only")
                .font(.callout).foregroundStyle(.secondary)
            Text("Locks after 5 minutes idle.").font(.caption)
            Button(model.practice ? "End practice" : "Lock vault", systemImage: "lock") {
                NSApp.sendAction(#selector(Delegate.lock), to: NSApp.delegate, from: nil)
            }.controlSize(.large)
        }.padding(22).frame(width: 228).background(.white.opacity(0.62))
    }

    @ViewBuilder func contents(_ page: Page) -> some View {
        switch model.tab {
        case .memories:
            HStack {
                TextField("Search private text", text: $model.query)
                    .onSubmit { model.offset = 0; model.refresh() }
                Button("Search") { model.offset = 0; model.refresh() }
                Button("New memory", systemImage: "plus") { model.draft = Draft(op: "add") }.buttonStyle(.borderedProminent)
            }.controlSize(.large)
            if model.practice {
                Text("Try sharing a shorter rule with Builder. Open Connections to search as Builder and check what stayed private.").foregroundStyle(rust)
            }
            if page.Records.isEmpty { Text("No memories here. Clear your search or add a private memory.").card() }
            ForEach(page.Records, id: \.ID) { record in
                VStack(alignment: .leading, spacing: 14) {
                    Text("\(record.Space)  /  \(record.Kind)  ·  Version \(record.Rev)").font(.subheadline.bold()).foregroundStyle(rust)
                    Text(verbatim: record.Body).font(.title3).fixedSize(horizontal: false, vertical: true)
                    if record.Unsupported { Text("Supporting evidence unavailable. Review before sharing.").foregroundStyle(rust) }
                    if record.Recipients.isEmpty { Label("Private", systemImage: "lock").foregroundStyle(.secondary) }
                    ForEach(record.Recipients, id: \.self) { name in
                        HStack {
                            Text("Shared version for \(name)")
                            Button("Withdraw") { model.draft = Draft(op: "withdraw", memory: record, recipient: name) }
                        }
                    }
                    Divider()
                    HStack {
                        Button("Share…") { model.draft = Draft(op: "share", memory: record) }
                        Button("Edit") { model.draft = Draft(op: "edit", memory: record) }
                        Spacer()
                        Button("Delete…") { model.draft = Draft(op: "delete", memory: record) }
                    }
                }.card()
            }
            HStack {
                Button("Previous") { model.offset -= 20; model.refresh() }.disabled(model.offset == 0)
                Button("Next") { model.offset += 20; model.refresh() }.disabled(!page.More)
            }
        case .projects:
            Button("New project", systemImage: "plus") { model.draft = Draft(op: "space") }.buttonStyle(.borderedProminent)
            ForEach(page.Spaces, id: \.self) { name in
                HStack {
                    Label(name, systemImage: "folder").font(.headline)
                    Spacer()
                    Button("New memory") { model.draft = Draft(op: "add", space: name) }
                    Button("Add connection") { model.draft = Draft(op: "connect", space: name) }
                }.card()
            }
        case .connections:
            Text("Only approved wording is searchable. A client running under your macOS account may have broader access. Use trusted clients only.")
            Button("New connection", systemImage: "plus") { model.draft = Draft(op: "connect") }.buttonStyle(.borderedProminent)
            ForEach(page.Connections, id: \.ID) { item in
                VStack(alignment: .leading, spacing: 12) {
                    Text("\(item.ID)  ·  \(item.Space)").font(.headline)
                    Text("Permission · \(item.Scope)")
                    HStack {
                        if item.Scope != "propose" {
                            Button("Search as \(item.ID)") { model.draft = Draft(op: "view", recipient: item.ID) }
                        }
                        if !model.practice {
                            Button("Local setup") { model.draft = Draft(op: "setup", recipient: item.ID) }
                            Button("Pair device") { model.draft = Draft(op: "pair", recipient: item.ID) }
                        }
                        Button("Revoke…") { model.draft = Draft(op: "revoke", recipient: item.ID) }
                    }
                }.card()
            }
        case .inbox:
            Text("Pending suggestions from clients are untrusted. Review up to 20 at a time. Approving saves a private version.")
            if model.inbox.isEmpty && model.error.isEmpty { Text("Your inbox is empty.").card() }
            ForEach(model.inbox, id: \.ID) { item in
                VStack(alignment: .leading, spacing: 12) {
                    Text("\(item.Sender) in \(item.Space)  ·  \(item.Kind)").font(.headline)
                    if !item.Target.isEmpty { Text("Current wording").bold(); Text(verbatim: item.Previous) }
                    Text("Proposed wording").bold()
                    Text(verbatim: item.Text)
                    HStack {
                        Button("Review…") { model.draft = Draft(op: "approve", proposal: item) }
                        Button("Reject…") { model.draft = Draft(op: "reject", proposal: item) }
                    }
                }.card()
            }
        case .activity:
            Text("Latest 30 events · Unix time, connection, operation, result and version references")
            Text(verbatim: model.activity.isEmpty ? "No recent events." : model.activity)
                .font(.system(.callout, design: .monospaced)).card()
        }
    }
}

struct Welcome: View {
    @ObservedObject var model: Workspace
    @Local private var confirming = false
    var body: some View {
        VStack(spacing: 14) {
            Spacer()
            Label("MemoSatchel", systemImage: "lock.fill").font(.headline)
            Text(confirming ? "Create a vault on this Mac?" : "Your private memory vault.")
                .font(.system(size: 42, weight: .semibold, design: .serif))
            if confirming {
                Text("This creates an encrypted vault in Application Support and stores its key in your login Keychain. Only continue on an isolated test account.").frame(maxWidth: 490)
                HStack {
                    Button("Cancel") { confirming = false }
                    Button("Create and unlock") { confirming = false; model.open("create") }.buttonStyle(.borderedProminent)
                }
            } else {
                Text("Local alpha  ·  Use synthetic data only").foregroundStyle(rust)
                HStack(spacing: 12) {
                    Button("Try practice vault") { model.open("demo") }.buttonStyle(.borderedProminent)
                    Button(model.fresh ? "Create local vault…" : "Unlock with Keychain") {
                        if model.fresh { confirming = true } else { model.open("unlock") }
                    }
                }
                Text("Practice uses an encrypted temporary vault. No account or Keychain needed.").foregroundStyle(.secondary)
                Button("Use a remote vault", systemImage: "network") { model.error = ""; model.remote = true }.buttonStyle(.link)
            }
            if !model.error.isEmpty { Text(model.error).foregroundStyle(rust) }
            if let url = Bundle.main.url(forResource: "hero", withExtension: "webp"), let image = NSImage(contentsOf: url) {
                Image(nsImage: image).resizable().scaledToFit().mask(LinearGradient(colors: [.clear,.black,.black,.black,.black,.black], startPoint: .top, endPoint: .bottom))
            } else { Spacer() }
        }.controlSize(.large).multilineTextAlignment(.center).padding(.top, 28)
    }
}
