# Local MCP benchmark (M1-07)

Build the application with the SQLCipher flags in the [project README](../../README.md), then run `bin/memosatchel bench` from the repository root. Use the normal build for timings. Save stdout alongside the commit, OS version, CPU model, RAM, storage type, SQLCipher version and any differences from the four-core, 8 GB SSD reference in [PRD §7](../../docs/PRD.md). The harness reports Go version, architecture and logical CPU count. Close unrelated workloads and record power settings if comparing runs.

Each concurrency level starts with its own temporary encrypted fixture of 10,000 synthetic records. A proposes decisions. B through E each read one partition. Five local SDK clients launch separate stdio adapter processes. Setup time includes seeding. Each cold time spans process startup through MCP connection establishment. These are process starts on a running host with potentially warm OS caches.

Each trial uses 500 warmup calls and 10,000 measured calls, first with one worker, then with eight sharing five sessions. The workload shuffles each group of ten calls with Go PCG seeded by 20261231 and the phase size.

| Calls per ten | Operation | Response checked |
| --- | --- | --- |
| 3 | Common keyword | One to five items |
| 2 | Unique item keyword directed to its reader | Exact expected wording, one item, untruncated |
| 1 | Related-word question using depot for warehouse plus a unique item keyword | Exact expected wording, one item, untruncated |
| 1 each | Absent, expired, revoked keywords | Zero items, untruncated |
| 1 | Durable proposal with a unique key | Pending status and a proposal ID |

Workers dispatch again after the previous call completes. Latency runs from SDK tool dispatch to the decoded response, including stdio, authorization, database work, audit and serialization. Workload generation, queue wait, result checks, fixture setup and startup are outside this timer. No model, remote transport or human approval participates.

The hybrid line reports a subset of recall. Do not add those counts to total calls or errors. The original M2 workload used three literal item calls without a hybrid question.

Each line reports attempted calls, errors and nearest-rank p50/p95/p99 over successful samples for that phase and operation. A transport or tool error or unexpected response shape counts as a failure. Discard incomplete runs and treat any nonzero error count as a failed benchmark. A trial has a ten-minute timeout after setup. The harness stops clients and removes its temporary directory on normal return.

For a vault-only breakdown, run `go test -run "^$" -bench "^BenchmarkVaultRecall$" -benchtime=200x -count=2 -benchmem ./internal/app` after loading the build environment. This rotates four readers through the same seeded dataset, with live SQLCipher authorization and audit writes. Common, unique and absent lookups run separately without stdio or concurrent requests. Use the packaged workload for end-to-end percentiles.
