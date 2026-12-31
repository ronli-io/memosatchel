# MemoSatchel

**Switch assistants. Keep your context.** A local memory vault from RonLi.

When a planning assistant settles a stock transfer rule, the coding assistant needs the rule. Pasting the whole conversation might also reveal private pricing. MemoSatchel lets you approve exactly what the next assistant can search through the Model Context Protocol (MCP).

**Pre-alpha · M1 demonstration · macOS · synthetic data only.** Tested with local SDK processes. No vendor client is certified. Recovery, deletion and export are still missing. Losing a Keychain item loses access.

## Run a handoff

Use an Apple Silicon Mac with Xcode Command Line Tools, Homebrew, Git, Python 3.10+ and Go with toolchain downloads enabled. Tested with Go 1.26.12 and SQLCipher 4.22.0. Start at the root of a checkout containing M1. Initial installation downloads public dependencies.

```sh
brew install sqlcipher
. scripts/env.sh
go mod download
go mod verify
go build -o bin/memosatchel ./cmd/memosatchel
go test -count=1 -v -run '^TestDemo$' ./cmd/memosatchel
```

Expect `Inventory handoff, correction, lock and revocation verified` and `PASS`. Two client processes launch separate stdio servers against a temporary SQLCipher vault. The test removes the vault on exit and uses an ephemeral key. No assistant account or Keychain prompt is needed.

## Host your own local vault

Run once with a **new**, short directory path outside the checkout. The macOS login Keychain must be available. Keep the same binary for subsequent sessions.

```sh
bin/memosatchel init "$HOME/.ms-demo"
bin/memosatchel owner "$HOME/.ms-demo"
```

At the locked owner prompt type `unlock`. Leave this terminal open. Every restart requires an explicit unlock. Only the foreground terminal has owner commands. No TCP listener, vendor account, inference service or application telemetry is required.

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

A can only propose. B can only recall. Both belong to Inventory. A third read-only fixture C belongs to Other. These are fixed demo scopes. The bridge reads a local bearer file and discovers its tools from the vault. Never put token values into prompts or configuration.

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
  K[macOS Keychain] -->|explicit unlock| V
  V --> D[(SQLCipher + scoped FTS5)]
```

The [domain](internal/domain) defines access and bounds. The [application](internal/app) serializes transactions, binds credentials to spaces and rechecks candidate grants. Each reader searches a separate index of approved wording. Queries use literal keyword conjunctions. Resume prioritizes pinned matches. Results include up to five whole items within 3 KiB of serialized result JSON. MCP also carries a text representation and envelope. Model calls are capped at 600 per connection per minute, with 2,048 pending proposals per sender. Grant expiry is exercised via the application API. Targeted edits are denied for proposal-only A.

**Trust the local account.** A same-user program with filesystem or terminal access can bypass client separation. Isolate untrusted agents at the OS level. Use only trusted local clients for this demo. The vault directory is owner-only and contains plaintext bearer files. Keep it out of sync, backups and logs. The terminal displays proposals and brief previews. Cloud clients may retain every result. Revocation affects future calls only. See the [threat model](docs/THREAT_MODEL.md) and [design decision](docs/adr/0002-runtime.md).

### Troubleshooting and reset

- Source `scripts/env.sh` in each build shell. It selects CGO, the libsqlite3 driver tag, SQLCipher headers and link order. Duplicate library warnings occurred on macOS. Run `go test -count=1 ./internal/storage` to verify encryption and FTS. An unkeyed build fails closed.
- For startup failures, check Keychain access, paths, folder permissions (0700) and that the owner is unlocked. Reconnect after unlocking. Use a shorter path for Unix socket errors. After a crash, confirm the owner process is gone before removing only its stale `vault.sock`.
- For a fresh demo choose a new directory. To discard a synthetic vault, quit first. Match its `vault.id` to the account under `com.memosatchel.vault.v1` in Keychain Access. Delete only that demo item and its directory. This is irreversible. Remove generated files under `bin/` when finished.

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
bin/memosatchel history > bin/history.html
bin/memosatchel bench
```

The opt-in test creates and removes temporary Keychain items. The [offline history](docs/TRANSPARENCY.md) shows synthetic attempts and evaluates freshness when generated. The [benchmark](docs/BENCHMARK.md) reports five SDK sessions against 10,000 records. Eight-worker median recall exceeded the target on the measured host.

M2 focuses on recovery, deletion, portable data and retrieval quality. Self-hosted HTTPS, sync and managed hosting are later [milestones](docs/PLAN.md). See [requirements](docs/PRD.md), [verification status](docs/STATUS.md) and [changelog](CHANGELOG.md).

Start with [contributing](CONTRIBUTING.md), [conduct](CODE_OF_CONDUCT.md), [governance](GOVERNANCE.md) and [agent guidance](AGENTS.md). Use synthetic examples and report vulnerabilities [privately](SECURITY.md).

[AGPL-3.0-only](LICENSE) · [Dependency notices](THIRD_PARTY.md)
