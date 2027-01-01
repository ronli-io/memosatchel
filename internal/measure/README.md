# Local MCP benchmark (M1-07)

Build the application with the SQLCipher flags in the [project README](../../README.md), then run `bin/memosatchel bench` from the repository root. Use the normal build for timings. Save stdout alongside the commit, OS version, CPU model, RAM, storage type, SQLCipher version and any differences from the four-core, 8 GB SSD reference in [PRD §7](../../docs/PRD.md). The harness reports Go version, architecture and logical CPU count. Close unrelated workloads and record power settings if comparing runs.

Each concurrency level starts with its own temporary encrypted fixture of 10,000 synthetic records. A proposes decisions. B through E each read one partition. Five local SDK clients launch separate stdio adapter processes. Setup time includes seeding. Each cold time spans process startup through MCP connection establishment. These are process starts on a running host with potentially warm OS caches.

Each trial uses 500 warmup calls and 10,000 measured calls, first with one worker, then with eight sharing five sessions. The workload shuffles each group of ten calls with Go PCG seeded by 20261231 and the phase size.

| Calls per ten | Operation | Response checked |
| --- | --- | --- |
| 3 | Common keyword | Five distinct authorized records with truncation |
| 2 | Unique item keyword directed to its reader | Exact expected wording, one item, untruncated |
| 1 | Related-word question using depot for warehouse plus a unique item keyword | Exact expected wording, one item, untruncated |
| 1 each | Absent, expired, revoked keywords | Zero items, untruncated |
| 1 | Durable proposal with a unique key | Pending status and a 26-character proposal ID from the pinned Go base32 alphabet A–Z and 2–7 |

Workers dispatch again after the previous call completes. Latency runs from SDK tool dispatch to the decoded response, including stdio, authorization, database work, audit and serialization. Workload generation, queue wait, result checks, fixture setup and startup are outside this timer. No model, remote transport or human approval participates.

The common, unique, hybrid and miss lines partition the aggregate recall line. Miss combines absent, expired and revoked queries. Add only recall and propose to count total requests or errors.

The benchmark validates the fixture contract after timing. IDs must be canonical decimal numbers from 8 through 9999 in the expected reader partition. Each item must have its exact approved wording, revision 1, owner source and an RFC 3339 timestamp. Single-item requests also require the requested ID. The single text block must reproduce the closed response struct byte for byte. Only the SDK’s expected local server name and version may appear in response metadata. Extra metadata fails the check. This is specific to MemoSatchel’s own adapter and synthetic seed. The common query checks visibility and count. Separate ranking tests cover order. The original M2 workload used three literal item calls without a hybrid question.

Each line reports attempted calls, errors and nearest-rank p50/p95/p99 over successful samples for that phase and operation. A transport or tool error or unexpected response shape counts as a failure. Discard incomplete runs and treat any nonzero error count as a failed benchmark. A trial has a ten-minute timeout after setup. The harness stops clients and removes its temporary directory on normal return.

Use [single-run validation](../../docs/BENCHMARK.md#single-run-validation) to check a complete raw report and evaluate the measured aggregate latencies. The parser does not verify the reported hardware or independently establish durability.

For a vault-only breakdown, run `go test -run "^$" -bench "^BenchmarkVaultRecall$" -benchtime=200x -count=2 -benchmem ./internal/app` after loading the build environment. This rotates four readers through the same seeded dataset, with live SQLCipher authorization and audit writes. Common, unique and absent lookups run separately without stdio or concurrent requests. Use the packaged workload for end-to-end percentiles.

## Mixed vault profile

After loading the build environment, use a temporary output directory outside the checkout. Run against synthetic fixtures only.

```sh
d=$(mktemp -d)
go test -o "$d/app.test" -run '^$' -bench '^BenchmarkMixedVaultRecall$' -benchtime=1800x -count=2 -cpuprofile "$d/cpu" -mutexprofile "$d/mutex" ./internal/app
go tool pprof -top "$d/app.test" "$d/cpu"
go tool pprof -top "$d/app.test" "$d/mutex"
```

One and eight workers cycle through the nine recall operations of the ten-call workload. Use a multiple of 36 for equal reader and query coverage. Each trial uses a fresh encrypted fixture. Setup and shutdown are excluded from benchmark timing, although profiles can sample setup. This measures elapsed time per completed operation across workers, including result checks. It omits stdio and proposals. Mutex delay can accumulate across waiting goroutines. Use the CLI for individual response latency.

## Stale posting cost

Run `go test -run '^$' -bench '^BenchmarkStaleCommonRecall$' -benchtime=200x -count=2 ./internal/app` from the repository root with the normal encrypted build environment. The fixture changes one grant label per reader without updating its search row. That row wins exact-label priority on every common query but must be rejected before the response. This deliberately exercises a strict retry on every call. Compare with BenchmarkVaultRecall on healthy data. Never modify an owner vault to reproduce this case.
