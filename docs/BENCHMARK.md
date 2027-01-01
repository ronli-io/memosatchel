# Local benchmark • 2026-12-31

## M2 packaged macOS build

Application sources in 5047e72, measured before formatting. Apple M3 Pro with 12 logical CPUs, 18 GiB RAM and an internal SSD, macOS 27.3 arm64, Go 1.26.12, SQLCipher 4.22.0 and MCP Go SDK 1.9.1. This machine exceeds the four-core 8 GB reference. Power and cache state were uncontrolled.

The [seeded workload](../internal/measure/README.md) uses 10,000 records per trial, five stdio adapter processes, 500 warmups and 10,000 measured calls per concurrency level. Each run checks successful responses and excludes startup from warm timings. The app disables its per-minute rate limit only for this synthetic benchmark. The benchmark includes concurrent writes, misses, expired grants and a stale index entry with no live grant.

From a built checkout on macOS, reproduce the isolated run with

```sh
root=$(mktemp -d)
bash scripts/offline.sh "$root/bundle"
mkdir "$root/home"
(cd "$root" && env -i HOME="$root/home" PATH=/usr/bin:/bin "$root/bundle/memosatchel" bench)
```

```text
seed=20261231 os=darwin arch=arm64 cpus=12 go=go1.26.12
concurrency=1 setup=232.675375ms
cold_A=10.588875ms
cold_B=9.527667ms
cold_C=9.154416ms
cold_D=8.819625ms
cold_E=9.09625ms
warmup recall calls=450 errors=0 p50=549.75µs p95=3.728875ms p99=3.854291ms
warmup propose calls=50 errors=0 p50=588.958µs p95=690.584µs p99=928.417µs
measured recall calls=9000 errors=0 p50=528.958µs p95=3.921917ms p99=4.779375ms
measured propose calls=1000 errors=0 p50=645µs p95=927.292µs p99=1.872458ms
concurrency=8 setup=222.964084ms
cold_A=10.347959ms
cold_B=9.256083ms
cold_C=8.750709ms
cold_D=8.734208ms
cold_E=8.973208ms
warmup recall calls=450 errors=0 p50=10.251375ms p95=15.687208ms p99=19.555958ms
warmup propose calls=50 errors=0 p50=9.510833ms p95=16.116292ms p99=20.623375ms
measured recall calls=9000 errors=0 p50=9.771583ms p95=15.412625ms p99=17.257333ms
measured propose calls=1000 errors=0 p50=9.46825ms p95=14.138375ms p99=15.692792ms
```

All measured calls and warmups passed response checks. On this run recall p50/p95/p99 and durable proposal p95 met the local targets. Earlier eight-worker recall medians were 11.390 ms with a full revision join and 10.101 ms with a projected timestamp. The final version also uses an index covering space, record ID, current revision and expiry. The 9.772 ms median is close to the 10 ms target. These are individual trials, without a confidence interval or remote latency inference.

### Retrieval quality

```sh
. scripts/env.sh
go test -count=1 -v -run '^TestRetrieval100$' ./internal/app
```

The expected item was in the top five for **93 of 100** questions. Zero forbidden items appeared. The [fixture](../internal/app/eval_test.go) contains 25 Inventory topics, four English questions per topic, six distractors, expired grants and records in a second project. It includes paraphrases that literal keyword search misses. It is synthetic and has no external model or held-out user data.

## M1 historical baseline

Application tree at 9abf311. Apple M3 Pro, 12 logical CPUs, 18 GiB RAM, internal SSD, macOS 27.3 arm64, Apple clang 21.0.0, Go 1.26.12, SQLCipher 4.22.0, OpenSSL 4.1.1, MCP Go SDK 1.9.1. Larger than the four-core 8 GB reference. Power and OS caches uncontrolled.

Build as in the [README](../README.md), then run `bin/memosatchel bench`. See the [seeded workload and timing method](../internal/measure/README.md). Each trial uses a new database. The benchmark disables the per-minute call limit for its synthetic fixture only. Expired grants and deliberately orphaned index entries model forbidden hits. The eight-worker test mixes writes and reads against a serialized vault. The setup and five session starts are outside warm latency. No human approval, model or network time is included.

```text
seed=20261231 os=darwin arch=arm64 cpus=12 go=go1.26.12
concurrency=1 setup=113.933125ms
cold_A=8.909542ms
cold_B=7.587084ms
cold_C=8.009542ms
cold_D=7.409709ms
cold_E=7.759416ms
warmup recall calls=450 errors=0 p50=475.833µs p95=4.30875ms p99=4.566209ms
warmup propose calls=50 errors=0 p50=530.542µs p95=600.333µs p99=853.875µs
measured recall calls=9000 errors=0 p50=492.75µs p95=4.395375ms p99=4.823ms
measured propose calls=1000 errors=0 p50=605.083µs p95=830.167µs p99=977.917µs
concurrency=8 setup=93.078542ms
cold_A=8.871209ms
cold_B=8.213334ms
cold_C=8.1485ms
cold_D=7.981125ms
cold_E=7.642875ms
warmup recall calls=450 errors=0 p50=10.534792ms p95=17.502833ms p99=17.961ms
warmup propose calls=50 errors=0 p50=10.560292ms p95=17.748416ms p99=21.14075ms
measured recall calls=9000 errors=0 p50=10.935833ms p95=17.77725ms p99=21.012791ms
measured propose calls=1000 errors=0 p50=10.523458ms p95=17.437667ms p99=20.11725ms
```

All 20,000 measured calls and 1,000 warmups passed response checks. Eight-worker recall p50 exceeded 10 ms by 0.936 ms. Both recall p95 and p99 and durable proposal p95 met their local targets on this host. Profile common-term ranking and queue time before changing transaction isolation. This measurement says nothing about remote latency or labeled top-five accuracy.

## M3-03 • In-memory TLS • 2026-12-31

On Apple M3 Pro, macOS 27.3 arm64, Go 1.26.12, SDK 1.9.1 and SQLCipher 4.22.0, run the following from the repository root.

```sh
. scripts/env.sh
go test -count=1 -run '^TestOAuthFlow$' -v ./internal/remote
```

One SDK session took 6.851 ms to connect and list tools with synthetic discovery and code exchange. After 20 warmups, 200 serial recalls had zero errors. Nearest-rank p50 was 0.636 ms, p95 0.809 ms and p99 0.865 ms. The fixed fixture contains one record and one approved result for the same query each time. Only keys, identifiers and protocol randomness vary. Each call includes TLS over an in-memory pipe, token verification and an encrypted vault transaction. This small smoke workload excludes DNS, network latency, real consent, provider overhead and concurrent load. Use the separate §7 workload for local alpha performance.

M3-06a rerun on the same configuration and fixture took 7.427 ms for setup. Over 200 measured recalls there were zero errors, with p50 0.630 ms, p95 0.798 ms and p99 0.951 ms. This measures the OAuth recall path only.

M4-01 rerun with the same fixture and configuration measured 6.875 ms setup and 200 successful recalls with p50 0.631 ms, p95 0.813 ms and p99 0.861 ms. This is the active read path. The pause transition is covered separately by functional tests.

## M4-02 • Historical notes • 2026-12-31

On Apple M3 Pro, macOS arm64, Go 1.26.12 and SQLCipher 4.22.0, run from the repository root.

```sh
. scripts/env.sh
go test -run '^$' -bench '^BenchmarkNotes500$' -benchtime=5x -benchmem ./internal/app
```

Five new 500-row batches averaged 26.24 ms per preview plus encrypted commit, 3,804,265 Go bytes and 65,743 Go allocations per batch. Zero errors. Each batch uses a new synthetic source in the same vault, short fixed facts, sequential item IDs and a fixed timestamp. File reads, user interaction, opening the vault and native memory are excluded.

The console uses a rough planning allowance of 0.1 ms per input row rounded up to 10 ms, or zero if there is nothing to import. This estimates 50 ms for the fixture. Longer text, device load, file I/O and database size can change actual time. This is a mean over a small batch exercise, with no percentile or service target implied.

## M4-03 • Manual rescan • 2026-12-31

```sh
. scripts/env.sh
go test -run TestRescan -bench '^Benchmark(Rescan|Notes)500$' -benchtime=5x -benchmem ./internal/app
```

Apple M3 Pro, macOS arm64, Go 1.26.12, SQLCipher 4.22.0. Five 500-item batches per case, zero errors. New items averaged 30.65 ms per batch. Consecutive updates averaged 31.61 ms per batch, 4,828,747 Go bytes and 89,148 Go allocations. The rescan benchmark seeds 500 numbered facts and one reader with no active grants. Each timed iteration generates the next synthetic file in memory, previews, reparses and commits all 500 updates and the checkpoint. The new-item benchmark reuses its input bytes. These are local means. File I/O, user interaction, active grant fan-out and network sync were excluded.

## M4-04 • Encrypted archive cycle • 2027-01-01

```sh
. scripts/env.sh
go test -run '^TestArchive' -bench '^BenchmarkArchiveCycle$' -benchtime=10x -benchmem ./internal/app
go test -count=1 -run '^TestOAuthFlow$' -v ./internal/remote
```

Apple M3 Pro, macOS arm64, Go 1.26.12, SQLCipher 4.22.0. Ten 64 KiB synthetic transcripts averaged 17.79 ms per save, read and remove cycle, including validation and confirmation. Each cycle used 285,332 Go bytes and 433 allocations on average. No linked facts, terminal rendering, user delay or file reads were included. The separate in-memory TLS run had 200 successful recalls, p50 0.636 ms, p95 0.799 ms and p99 0.935 ms.

## M4-05 • 2027-01-01

On the Apple M3 Pro above, Go 1.26.12 and SQLCipher 4.22.0, run `go test -run '^$' -bench '^Benchmark(Rescan|ReviewNotes|Notes)500$' -benchtime=5x -benchmem ./internal/app` with the project environment loaded. For ff45032, five iterations averaged 11.08 ms and 2,250,022 B/op to classify 500 changed same-revision rows and load the first 20 evidence pairs. This excludes file reading, terminal output and applying a decision. Notes500 averaged 30.37 ms and Rescan500 averaged 32.20 ms. These short local runs do not establish tail latency.
