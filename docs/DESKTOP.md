# MemoSatchel for Mac

**Local alpha for synthetic examples.** The native window uses the Go vault and SQLCipher. The [website](../index.html) is an independent illustration. No online account, cloud vault or external assistant is needed to try the app. The code is available under the [AGPL](../LICENSE).

## Build from source

Use a trusted Apple Silicon Mac and review the checkout. Install Xcode Command Line Tools, Homebrew, Git, Go and Python 3.10+. The initial dependency installation needs the network. The builder uses the cached Go toolchain and modules, generates an icon, compiles both the app and its stdio helper, bundles libraries and licenses, and applies a local ad hoc signature. Choose a new output path. The signature checks local integrity and does not identify a publisher.

```sh
brew install sqlcipher
. scripts/env.sh
go mod download
go mod verify
mkdir -p bin
bash scripts/desktop.sh bin/MemoSatchel.app
codesign --verify --strict --deep bin/MemoSatchel.app
bin/MemoSatchel.app/Contents/MacOS/MemoSatchel --self-test
```

Expect `Desktop self-test passed`. The test has no windows, uses temporary data and does not access Keychain. Run `bash scripts/desktop_test.sh` for a separate build, a move to a path with spaces, signature and library checks and a helper smoke test. Do not bypass Gatekeeper. Only run trusted local builds. For a second Mac use the same architecture and macOS version. Transfer the entire app privately. Never send a vault or credentials with it.

## Remote option

Choose **Use a remote vault** on a second Mac. On the saved vault host, **Connections → Pair device** previews the restricted key entry for manual review. Follow the [device guide](DEVICES.md) first. Practice has no remote access. No remote action runs merely by opening the app.

## First five minutes

1. Double-click **MemoSatchel.app** in Finder and choose **Try practice vault**. Practice creates a temporary encrypted database with a disposable key and no client socket. It starts with a synthetic Inventory decision and a proposal.
2. Choose **Share…** on the decision. Pick **Builder**, write “Transfer stock together” in the empty field, review the exact outgoing text and confirm.
3. Under **Connections**, search as Builder for “transfer”. Verify only the shorter version appears. Searching for “pricing” should find nothing.
4. In **Review inbox**, inspect Planner’s suggestion and approve privately or reject it. Return to **Memories**, edit the original decision, then repeat Builder’s search. The old grant should be gone.
5. Try a new project and private memory. Revoke Builder. Use **End practice** to discard the session. Reopen practice for a fresh sample.

Locking, hiding, minimizing, closing, sleep notifications or five minutes without keyboard, click or scroll input can end practice and discard changes. An abnormal exit may leave encrypted temporary files and disposable credential files. The key is never saved. Do not use confidential material.

## Saved vault on an isolated account

After security review, test on a disposable macOS account. **Create local vault** requires confirmation, creates a new directory at `~/Library/Application Support/MemoSatchel/Vault` and uses the login Keychain. Subsequent launches start locked. An existing directory never triggers replacement. If setup fails partway, preserve the directory and matching Keychain entry for diagnosis. Check free space, path length for the Unix socket, permissions and competing owner sessions. There is no password reset or plaintext fallback.

1. Save a synthetic fact. Lock with Command-L, reopen, quit and restart. Check that no private view or draft appears until unlock. Test minimize, sleep and changing login sessions. Lock explicitly before leaving your desk.
2. Add a read connection for one project. Check **Connections → Setup**. Configure a trusted local MCP client using the displayed executable and three separate arguments. Never copy token file contents. A proposal-only connection submits suggestions for manual review. Use Refresh after a client submits. Desktop grants have no preset expiry. Withdraw individual versions or revoke the connection to stop future retrieval.
3. Test disclosure and withdrawal through the actual client. A recipient may retain earlier results. Software running as the same user can potentially read credentials, interact with the UI or exceed the configured scope. Keep untrusted software out of this account.
4. Quit the window before using the [owner terminal](OWNER.md) for advanced operations. For a [backup and recovery rehearsal](RECOVERY.md), use the bundled `Contents/Helpers/memosatchel` and the saved directory above. Restore into a different private directory. Never overwrite the original. Confirm that restored records are private.
5. Dispose of the test account and its test materials after verification. Deleting the app alone leaves persistent data and its Keychain entry intact.

## Before anyone relies on this

- [ ] Independent reviewer checks the [native owner boundary](adr/0016-native-owner.md), key access, timing of lock, pending drafts, misleading proposal text, client separation, deletion and recovery. Record build revision and findings without payloads.
- [ ] Run Finder and accessibility checks on a clean matching Mac. Check prompts, key persistence and denial, offline startup, restart, recovery, activity, long input and interruption. Test screen sharing, OS text services and desktop privacy settings separately.
- [ ] Check package provenance, licensing, disclosure contact and release identity before any distribution. No publisher-signed or notarized download is offered.
- [ ] Verify each external client before advertising support. Record tested client version and privacy behavior. Keep the [remaining evidence](READINESS.md) separate.

Phase two includes managed hosting, managed infrastructure, extended studies and richer desktop workflows. The current desktop focuses on local handoffs. Batch changes, import and backup stay in the CLI.
