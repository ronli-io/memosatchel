# MemoSatchel

**Switch assistants. Keep your context.** A local memory vault from RonLi.

When a planning assistant settles a stock transfer rule, the coding assistant needs the rule. Pasting the whole conversation might also reveal private pricing. MemoSatchel lets you approve exactly what the next assistant can search through the Model Context Protocol (MCP).

**Local alpha · macOS · synthetic data only.** Build and test a local handoff with the Go MCP SDK. No external assistant is certified. Read the [owner guide](docs/OWNER.md) for private records, grants and review, [recovery guide](docs/RECOVERY.md) for backup and migration, and [offline installer](docs/OFFLINE.md) for a private relocatable build.

The [Linux verification harness](docs/OFFLINE.md#isolated-linux-checks) runs synthetic MCP, encrypted storage and recovery checks in Docker. Use the optional [same-runner comparison](docs/OFFLINE.md#compare-two-search-implementations) to measure a search change against a trusted earlier revision. An [experimental Linux owner build](docs/LINUX.md) can use an unlocked GNOME login keyring. It requires explicit build tags and independent review. The default Linux build still denies persistent key operations. See [remaining validation](docs/READINESS.md) before wider use.

## Use one vault across devices

[Experimental remote handoff](docs/DEVICES.md) uses an existing trusted SSH host and an encrypted vault. A second Mac or local stdio assistant can search approved text, propose facts and suggest versioned edits. The host owner reviews changes and grants fresh access. The host must be reachable and unlocked. Run the isolated two-client rehearsal before pairing. No managed hosting or live provider certification.

## Try MemoSatchel

**[Try the native Mac app](docs/DESKTOP.md)** for an encrypted practice vault. Build from a trusted checkout, open MemoSatchel.app and select **Try practice vault**. Add and search private facts, review proposals, share separate wording and search as a recipient. Practice resets on lock and requires no Keychain. Saved vault testing requires an isolated account and security review. No publisher-signed download is available.

Open [index.html](index.html) in a browser from this checkout. Select **Try the demo**, share the transfer rule, lock and unlock the simulated vault, then revoke access. The page works offline with the adjacent `web/` directory. It uses fixed examples and has no connection to the owner console.

For a real encrypted test on macOS, complete the setup below through `go mod verify` first. Double-click **Try MemoSatchel.command** in Finder or run `bash "Try MemoSatchel.command"` from the checkout. Look for **Handoff verified**. This runs the automated test below using cached modules.

## Run a handoff

Use an Apple Silicon Mac with Xcode Command Line Tools, Homebrew, Git, Python 3.10+ and Go with toolchain downloads enabled. Tested with Go 1.26.12 and SQLCipher 4.22.0. Start at the root of this checkout. Initial installation downloads public dependencies.

```sh
brew install sqlcipher
. scripts/env.sh
go mod download
go mod verify
go build -o bin/memosatchel ./cmd/memosatchel
go test -count=1 -v -run '^TestDemo$' ./cmd/memosatchel
```

Expect `Inventory handoff, correction, lock and revocation verified` and `PASS`. Two client processes launch separate stdio servers against a temporary SQLCipher vault. The test removes the vault on exit and uses an ephemeral key. No assistant account or Keychain prompt is needed.

## Rehearse the handoff study

[Enrollment is closed](docs/PILOT.md). Try the [synthetic rehearsal](docs/pilot/REHEARSAL.md) with no participant records or assistant accounts. Run `go test -count=1 -v -run '^TestPilotCards$' ./internal/app` after loading the build environment. Both readers must receive exactly three approved facts and lose access after revocation. The test uses an in-memory clipboard.

## Control local capture

At the owner prompt, use `home` to see capture status. For an existing writer A, `pause A` stops new submissions and approval of pending proposals across all its sessions. Recall permissions remain unchanged. Use `resume A` to return to manual review. See [capture controls](docs/OWNER.md#capture-controls).

## Import synthetic notes

Follow the [historical notes walkthrough](docs/NOTES.md) to preview a private `.msnotes` file and confirm new records or consecutive revisions in an existing space. **Updates withdraw prior sharing grants.** The adapter skips duplicates, conflicts, revision gaps, stale rows and deleted source IDs. Check the last committed batch with `sync-status Inventory Notebook`. Rescans are manual. A portable restore loses this duplicate history.

## Keep transcripts separately

Follow the [private archive exercise](docs/ARCHIVES.md) to save a synthetic transcript with a mandatory expiry. Each display needs separate owner confirmation. Archives stay out of MCP search, exports and portable backups. Review linked facts before deleting an archive.

Use [owner conflict review](docs/OWNER.md#review-conflicts-and-undo) to compare targeted proposals, decide conflicting file rows or undo the latest edit. Restoring text creates a new private revision and clears grants.

**Upgrade notice.** The first successful unlock migrates older vaults to schema 8. Rebuilding grant lookups and reader indexes takes additional time and disk space on first unlock. See [measured upgrade sizes](docs/BENCHMARK.md#schema-8-upgrade-rehearsal) for short and longer grants. Upgrading from schema 1 or 2 turns off automatic preference rules. Schema 3 settings are preserved. Review [rollback precautions](docs/RECOVERY.md) first. If unlock reports a storage limit, keep the vault files intact and follow the [recovery steps](docs/RECOVERY.md#storage-full-during-unlock). Use synthetic vaults only.

## Host your own local vault

Run once with a **new**, short directory path outside the checkout. On macOS the login Keychain must be available. For Linux follow the [GNOME prerequisites](docs/LINUX.md#desktop-prerequisites) first. Keep the same binary for subsequent sessions.

```sh
bin/memosatchel init "$HOME/.ms-demo"
bin/memosatchel owner "$HOME/.ms-demo"
```

New vaults have no credentials. In the owner terminal, enter these commands for the walkthrough. Existing M1 vaults migrate on unlock and already have A and B. See [migration notes](docs/RECOVERY.md) before opening one.

```text
unlock
home
connect A Inventory propose 0
connect B Inventory read 0
test B
```

The [encrypted recovery rehearsal](docs/LINUX.md#encrypted-cli-recovery) checks that a restored vault keeps private history and requires new grants even when the owner reuses a reader name. It also verifies [restart with a fresh keyring](docs/LINUX.md#recovery-with-a-fresh-keyring) while both recovery inputs are inaccessible.

The [isolated Linux rehearsal](docs/LINUX.md#owner-and-stdio-rehearsal) exercises this setup with a disposable keyring, an owner terminal and two local SDK clients. It checks that the approved wording survives a restart and that revocation takes effect on the next call.

Leave this terminal open. Every restart requires an explicit unlock. Only the foreground terminal has owner commands. No TCP listener, vendor account, inference service or application telemetry is required.

### Connect two local MCP clients

Configure one stdio server in each trusted client. Replace both absolute paths and use **A** for the planner. For the second client change only the final argument to **B**. Start clients after unlock. Client configuration formats vary.

~~~json
{
  "mcpServers": {
    "memosatchel": {
      "command": "/absolute/path/to/bin/memosatchel",
      "args": ["stdio", "/Users/example/.ms-demo", "A"]
    }
  }
}
~~~

A can only propose. B can only recall. Both belong to Inventory. Use `space` and `connect` to add separate projects and named connections. The optional `both` scope allows edit proposals only for currently granted records. The bridge reads a local bearer file and discovers its tools from the vault. Never put token values into prompts or configuration.

1. Ask A to call `memory_propose` with these arguments. A retry with identical arguments returns the original pending receipt. Changing the payload under the same key conflicts.

~~~json
{"text":"Transfers must be atomic. Pricing stays internal.","kind":"decision","idempotency_key":"inventory-1"}
~~~

2. In the owner terminal type `inbox`. Treat all displayed proposals as untrusted. Substitute the returned proposal ID in `approve PROPOSAL_ID Transfers must be atomic.` The console returns a record ID. Only the wording you type is shared with B. Use `private PROPOSAL_ID` to keep a proposal entirely private.
3. Ask B to call `memory_recall` with the following arguments. It should see only “Transfers must be atomic.” Searching for pricing returns an empty list.

~~~json
{"query":"transfers","limit":2}
~~~

4. Try `preview transfers` to review B's Markdown brief. An explicit `copy` rechecks access and copies the preview through macOS pbcopy. Clipboard history may sync. You control where to paste.
5. Enter `correct RECORD_ID 1 Transfers need confirmation.` The old grant disappears immediately. Use `share RECORD_ID 2 Confirm transfers first.` to authorize revision 2. Stale revision numbers fail.
6. Use `activity` for recent event metadata, `revoke B` to disconnect B permanently, `lock` to close database handles and `quit` to stop. A sleeping or stopped host cannot serve requests.

## How it works

```mermaid
flowchart LR
  A[Planner] -->|stdio| PA[Bridge A]
  B[Coder] -->|stdio| PB[Bridge B]
  PA -->|Unix socket| V[Vault process]
  PB -->|Unix socket| V
  T[Owner terminal] -->|local review| V
  K[OS key store] -->|explicit unlock| V
  V --> D[(SQLCipher + scoped FTS5)]
```

The [domain](internal/domain) defines access and bounds. The [application](internal/app) serializes transactions, binds credentials to spaces and rechecks candidate grants. Each reader searches a separate index of approved wording. Queries match approved wording and labels using a keyword conjunction. Simple English questions may omit function words. If a question has no literal matches, the vault can try [related words](docs/OWNER.md#testing-related-words) locally for up to eight remaining terms. Bare keywords stay literal. Resume returns authorized pins first, even without a keyword match. Results include up to five whole items within 3 KiB of serialized result JSON. MCP also carries a text representation and envelope. Model calls are capped at 600 per connection per minute, with 2,048 pending proposals per sender. Connections, records and grants support expiry. Targeted edits are denied for proposal-only A.

**Trust the local account.** A same-user program with filesystem or terminal access can bypass client separation. Isolate untrusted agents at the OS level. Use only trusted local clients for this demo. The vault directory is owner-only and contains plaintext bearer files. Keep it out of sync, backups and logs. The terminal displays proposals and brief previews. Cloud clients may retain every result. Revocation affects future calls only. See the [threat model](docs/THREAT_MODEL.md) and [alpha design](docs/adr/0003-local-alpha.md).

### Troubleshooting and reset

- If a [backup cannot be finalized](docs/RECOVERY.md#backup-could-not-be-finalized), protect any leftover identity and retry with two new paths. Verify the new pair by restoring it.
- If a backup hits a storage limit, keep previous pairs intact. [Check space and quotas](docs/RECOVERY.md#storage-full-during-backup), then retry with new paths for the archive and recovery identity.

- On macOS source `scripts/env.sh` in each build shell. It selects CGO, the libsqlite3 driver tag, SQLCipher headers and link order. Duplicate library warnings occurred on macOS. Run `go test -count=1 ./internal/storage` to verify encryption and FTS. An unkeyed build fails closed.
- For startup failures, check OS key store access, paths, folder permissions (0700) and that the owner is unlocked. Reconnect after unlocking. Use a shorter path for Unix socket errors. After a crash, follow [restart and upgrade recovery](docs/RECOVERY.md#interrupted-owner-or-upgrade). On macOS and Linux the owner can reclaim its stale 0600 socket after a refused connection. Keep database journals intact and unlock explicitly.
- For a fresh macOS demo choose a new directory. To discard a synthetic vault, quit first. Match its `vault.id` to the account under `com.memosatchel.vault.v1` in Keychain Access. Delete only that demo item and its directory. This is irreversible. Remove generated files under `bin/` when finished.

## Development and evidence

```sh
. scripts/env.sh
python3 scripts/check_repo.py
go mod tidy -diff
gofmt -l cmd internal
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
MEMOSATCHEL_TEST_KEYCHAIN=1 go test -count=1 ./internal/owner
go test -count=1 -v -run TestRetrieval100 ./internal/app
bash scripts/offline_test.sh
bin/memosatchel history > bin/history.html
bin/memosatchel bench
```

To [check a benchmark against the latency targets](docs/BENCHMARK.md#single-run-validation), save the raw CLI output and run `python3 scripts/compare_bench.py --single` with that file on stdin. It checks both worker counts before printing any results.

The opt-in test creates and removes temporary Keychain items. The [offline history](docs/TRANSPARENCY.md) shows synthetic attempts and evaluates freshness when generated. The [benchmark](docs/BENCHMARK.md) reports five SDK sessions against 10,000 records. For common terms, the vault [checks the entire ranked page](docs/adr/0014-ranked-posting-checks.md) and repeats the search with stricter filtering if a posting is stale. The [recall breakdown](docs/BENCHMARK.md#recall-by-query-class) separates common, unique, hybrid and missed queries. A wrong reader, mismatched wording or inconsistent MCP text fails the run. The synthetic retrieval suite placed the expected record in the top five on 95 of 100 questions with local expansion and 93 with keywords alone. Neither run returned forbidden results. This synthetic fixture informed the vocabulary.

## Try the M3 offline exercises

At the unlocked owner prompt, try `remote-preview B read` for an existing reader. The [scope preview](docs/OWNER.md) shows the maximum OAuth permissions and current grant count without opening a listener or authorizing a client. New proposals through the offline OAuth handler always require owner review.

Run these commands after building and sourcing the environment above.

```sh
go test -count=1 -v -run '^TestOAuthFlow$' ./internal/remote
root=$(mktemp -d)
bin/memosatchel rehearse "$root/ledger"
bin/memosatchel verify "$root/ledger"
```

The test uses a synthetic issuer and in-memory TLS to exercise [OAuth and encrypted recall](docs/adr/0004-remote-boundary.md). No remote listener is available. After successful verification, open `$root/ledger/index.html` locally to inspect the [signed rehearsal](docs/LEDGER.md). Its bundled key checks the fixture's internal consistency. No service was deployed.

Owner-hosted beta access remains closed. Sync and managed hosting are later [milestones](docs/PLAN.md). See [requirements](docs/PRD.md), [verification status](docs/STATUS.md) and [changelog](CHANGELOG.md).

Start with [contributing](CONTRIBUTING.md), [conduct](CODE_OF_CONDUCT.md), [governance](GOVERNANCE.md) and [agent guidance](AGENTS.md). Use synthetic examples and report vulnerabilities [privately](SECURITY.md).

[AGPL-3.0-only](LICENSE) · [Dependency notices](THIRD_PARTY.md)
