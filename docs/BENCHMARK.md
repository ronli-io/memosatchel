# Local benchmark • 2026-12-31

## Single-run validation

From the repository root after building, run the commands together so a failed CLI or cleanup stops the check.

```sh
report=$(mktemp) &&
  bin/memosatchel bench > "$report" &&
  python3 scripts/compare_bench.py --single < "$report"
```

Keep raw stdout in the file. The Python 3.10+ checker accepts one UTF-8 report up to 64 KiB with LF line endings from macOS or Linux on arm64 or amd64. It checks the seed, header, setup, five cold starts per trial, worker order, exact warmup and measured counts by operation, zero errors and ordered positive percentiles. Malformed input exits unsuccessfully without echoing the report. On success it prints the report and one summary per worker count. Use the original file for replay.

The [PRD §7](PRD.md) targets apply to measured aggregate recall and proposal calls. Equality counts as `met`. An `over` result identifies a target miss while keeping valid measurements available for comparison. Report validation alone cannot certify the host, provenance, power state or storage medium. Record commit, OS, CPU, RAM, disk, library versions and deviations separately.

### Local sample on 2027-01-02

[Raw report](benchmarks/macos-single-9b212ed.txt) at 9b212ed on macOS 27.3 arm64, Apple M3 Pro, 12 logical CPUs, 18 GiB RAM, internal SSD, Go 1.26.12, SQLCipher 4.22.0 and MCP Go SDK 1.9.1. The normal build ran the [mixed workload](../internal/measure/README.md) with all 20,000 measured calls and 1,000 warmups successful. OS caches and power state were uncontrolled. This host exceeds the reference specification.

| Workers | Recall p50 (ms) | Recall p95 (ms) | Recall p99 (ms) | Proposal p95 (ms) |
| --- | ---: | ---: | ---: | ---: |
| Target | ≤ 10 | ≤ 30 | ≤ 80 | ≤ 50 |
| 1 | 0.596417 | 2.339708 | 2.511542 | 0.847750 |
| 8 | 7.533792 | 10.045750 | 11.590291 | 9.787750 |

Replay with `python3 scripts/compare_bench.py --single < docs/benchmarks/macos-single-9b212ed.txt`. All eight comparisons met their targets on this run. The [reference host check](READINESS.md) remains open.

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

## M4-06 • Local question expansion • 2027-01-01

For 4cfb452 run `go test -count=1 -v -run 'TestRetrieval100|TestHybrid' ./internal/app` with the project environment loaded. On the original 100 synthetic questions the baseline at 486600e was 93 top-five hits. The paired evaluation now sends the same normalized terms as keywords and as questions through the authorized vault. It scored **93 literal and 95 hybrid hits with zero forbidden results**. Nonempty literal lists kept their ordering and truncation. The vocabulary was informed by this fixture. Five misses remain and these scores do not measure general language understanding.

Use the packaged command above three times. The [workload](../internal/measure/README.md) replaces one of three unique keyword lookups per ten calls with a question using depot for warehouse. Hybrid lines are subsets of recall. Each trial uses fresh 10,000-record encrypted fixtures, five sessions, 500 warmups and 10,000 timed requests per concurrency level. Same M3 Pro, 18 GiB, internal SSD, macOS 27.3 arm64, Go 1.26.12 and SQLCipher 4.22.0. Cache and power state were uncontrolled. This exceeds the reference hardware.

All 60,000 measured calls passed response checks, including 6,000 fallback lookups. The eight-worker recall medians were 10.059417, 9.845667 and 9.9985 ms. **One of three missed the 10 ms target.** Recall p95 and p99 and proposal p95 met their budgets throughout. Profile common-term ranking and contention on reference hardware before claiming consistent compliance. These are local trials only.

Raw output follows in execution order.

```text
seed=20261231 os=darwin arch=arm64 cpus=12 go=go1.26.12
concurrency=1 setup=237.208708ms
cold_A=10.871791ms
cold_B=9.271ms
cold_C=8.983ms
cold_D=8.842625ms
cold_E=9.215167ms
warmup recall calls=450 errors=0 p50=608µs p95=3.94925ms p99=4.51075ms
warmup propose calls=50 errors=0 p50=627.917µs p95=778.75µs p99=1.133041ms
warmup hybrid calls=50 errors=0 p50=629.125µs p95=842.875µs p99=978.667µs
measured recall calls=9000 errors=0 p50=569.708µs p95=3.806541ms p99=4.013208ms
measured propose calls=1000 errors=0 p50=656.792µs p95=815.833µs p99=971.667µs
measured hybrid calls=1000 errors=0 p50=603.083µs p95=734.667µs p99=849.209µs
concurrency=8 setup=228.976167ms
cold_A=10.4305ms
cold_B=9.927458ms
cold_C=9.498334ms
cold_D=8.679875ms
cold_E=9.013959ms
warmup recall calls=450 errors=0 p50=9.807ms p95=15.619334ms p99=16.084792ms
warmup propose calls=50 errors=0 p50=9.793416ms p95=15.573625ms p99=19.033125ms
warmup hybrid calls=50 errors=0 p50=9.642ms p95=16.020417ms p99=18.621458ms
measured recall calls=9000 errors=0 p50=10.059417ms p95=15.547667ms p99=17.759292ms
measured propose calls=1000 errors=0 p50=9.702125ms p95=14.0675ms p99=15.858709ms
measured hybrid calls=1000 errors=0 p50=9.706667ms p95=15.348791ms p99=15.9465ms
seed=20261231 os=darwin arch=arm64 cpus=12 go=go1.26.12
concurrency=1 setup=234.628166ms
cold_A=10.502958ms
cold_B=9.464166ms
cold_C=8.721208ms
cold_D=8.432459ms
cold_E=8.252916ms
warmup recall calls=450 errors=0 p50=565.375µs p95=3.772042ms p99=3.942333ms
warmup propose calls=50 errors=0 p50=589.958µs p95=646.292µs p99=1.004667ms
warmup hybrid calls=50 errors=0 p50=595.708µs p95=672.708µs p99=801.25µs
measured recall calls=9000 errors=0 p50=577.917µs p95=3.913ms p99=4.207583ms
measured propose calls=1000 errors=0 p50=653.666µs p95=861.25µs p99=1.025792ms
measured hybrid calls=1000 errors=0 p50=597.459µs p95=783.833µs p99=874.417µs
concurrency=8 setup=225.194792ms
cold_A=10.938625ms
cold_B=9.489084ms
cold_C=9.344666ms
cold_D=9.000792ms
cold_E=8.401834ms
warmup recall calls=450 errors=0 p50=10.212958ms p95=15.549292ms p99=15.969875ms
warmup propose calls=50 errors=0 p50=9.912709ms p95=15.627542ms p99=18.502042ms
warmup hybrid calls=50 errors=0 p50=9.833167ms p95=15.633916ms p99=18.874958ms
measured recall calls=9000 errors=0 p50=9.845667ms p95=15.570083ms p99=16.7355ms
measured propose calls=1000 errors=0 p50=9.57975ms p95=13.39425ms p99=15.903625ms
measured hybrid calls=1000 errors=0 p50=9.58675ms p95=15.391416ms p99=15.917208ms
seed=20261231 os=darwin arch=arm64 cpus=12 go=go1.26.12
concurrency=1 setup=224.458208ms
cold_A=10.41875ms
cold_B=8.967792ms
cold_C=9.135958ms
cold_D=8.710625ms
cold_E=8.705792ms
warmup recall calls=450 errors=0 p50=561.125µs p95=3.755875ms p99=3.901417ms
warmup propose calls=50 errors=0 p50=586µs p95=791.292µs p99=815µs
warmup hybrid calls=50 errors=0 p50=599.333µs p95=699.291µs p99=776.875µs
measured recall calls=9000 errors=0 p50=538.959µs p95=3.715083ms p99=3.863083ms
measured propose calls=1000 errors=0 p50=638.917µs p95=810.541µs p99=949.125µs
measured hybrid calls=1000 errors=0 p50=577µs p95=723.667µs p99=856.167µs
concurrency=8 setup=223.510166ms
cold_A=10.509583ms
cold_B=9.439875ms
cold_C=9.289292ms
cold_D=9.423375ms
cold_E=8.939917ms
warmup recall calls=450 errors=0 p50=9.67425ms p95=15.590083ms p99=16.078834ms
warmup propose calls=50 errors=0 p50=9.661ms p95=15.591917ms p99=18.480042ms
warmup hybrid calls=50 errors=0 p50=9.493667ms p95=15.590083ms p99=19.186667ms
measured recall calls=9000 errors=0 p50=9.9985ms p95=15.498542ms p99=18.309791ms
measured propose calls=1000 errors=0 p50=9.537292ms p95=14.475792ms p99=16.46125ms
measured hybrid calls=1000 errors=0 p50=9.512875ms p95=15.334792ms p99=16.392834ms
```

## M4-06 follow-up • Grant lookup • 2027-01-01

The packaged baseline at 30c3ab6 reproduced the eight-worker median miss. Three trials with the schema 8 lookup in 5b9e499 met the local recall and proposal targets. All 80,000 measured calls across baseline and new trials passed response checks. The original 100-question fixture still returned 93 literal and 95 hybrid top-five hits with zero forbidden results.

| Eight workers | Recall p50 ms | p95 ms | p99 ms | Proposal p95 ms |
| --- | ---: | ---: | ---: | ---: |
| Baseline | 10.781 | 16.153 | 19.398 | 15.759 |
| Schema 8 trial 1 | 9.182 | 13.769 | 15.896 | 12.771 |
| Schema 8 trial 2 | 8.899 | 13.660 | 15.881 | 12.104 |
| Schema 8 trial 3 | 9.442 | 14.252 | 15.988 | 13.321 |

The middle of the three new recall medians was 14.8% lower than the single baseline. Single-worker medians varied from 0.553 to 0.621 ms versus 0.562 ms before. These results support a local improvement under contention. The host exceeds the reference specification and the trials do not establish a universal speedup.

Use the packaged build and isolated invocation above with the [M4 workload](../internal/measure/README.md). Apple M3 Pro, 12 logical CPUs, 18 GiB RAM, internal SSD, macOS 27.3 arm64, Go 1.26.12, SQLCipher 4.22.0. Uncontrolled power and cache state. Five sessions, 10,000 encrypted synthetic records, 500 warmups and 10,000 measured calls per concurrency level. Hybrid calls are included in recall. No provider, remote transport or human approvals. Setup uses new fixtures and excludes older vault migration time.

For diagnosis, the [vault-only benchmark](../internal/app/recall_bench_test.go) used two 200-call runs per query type. Baseline measurements used the same benchmark and extracted fixture helper before changing grant storage. Times in milliseconds per call include audit writes.

| Query | Baseline runs | Schema 8 runs |
| --- | --- | --- |
| Common | 3.695, 3.957 | 3.029, 3.043 |
| Unique | 0.473, 0.463 | 0.426, 0.426 |
| Absent | 0.419, 0.414 | 0.408, 0.409 |

Raw packaged output in order, starting with the baseline.

```text
seed=20261231 os=darwin arch=arm64 cpus=12 go=go1.26.12
concurrency=1 setup=235.43075ms
cold_A=10.978916ms
cold_B=9.848333ms
cold_C=8.814541ms
cold_D=9.104208ms
cold_E=8.812334ms
warmup recall calls=450 errors=0 p50=575.333µs p95=3.887583ms p99=5.019917ms
warmup propose calls=50 errors=0 p50=595.334µs p95=875.5µs p99=1.304125ms
warmup hybrid calls=50 errors=0 p50=605.5µs p95=879.709µs p99=1.066459ms
measured recall calls=9000 errors=0 p50=562.041µs p95=3.816375ms p99=4.02175ms
measured propose calls=1000 errors=0 p50=674.875µs p95=849.208µs p99=1.074625ms
measured hybrid calls=1000 errors=0 p50=596.959µs p95=731.042µs p99=932.041µs
concurrency=8 setup=224.906542ms
cold_A=10.950667ms
cold_B=9.752208ms
cold_C=10.1425ms
cold_D=9.969167ms
cold_E=9.858417ms
warmup recall calls=450 errors=0 p50=10.955917ms p95=16.086ms p99=19.782792ms
warmup propose calls=50 errors=0 p50=9.974542ms p95=16.705875ms p99=23.881833ms
warmup hybrid calls=50 errors=0 p50=10.246375ms p95=16.216625ms p99=20.207375ms
measured recall calls=9000 errors=0 p50=10.780875ms p95=16.152834ms p99=19.398416ms
measured propose calls=1000 errors=0 p50=10.0485ms p95=15.759166ms p99=17.979042ms
measured hybrid calls=1000 errors=0 p50=10.022958ms p95=15.689667ms p99=17.073458ms
seed=20261231 os=darwin arch=arm64 cpus=12 go=go1.26.12
concurrency=1 setup=259.1555ms
cold_A=10.948584ms
cold_B=9.923667ms
cold_C=9.79625ms
cold_D=9.522667ms
cold_E=9.260584ms
warmup recall calls=450 errors=0 p50=608.625µs p95=3.321833ms p99=3.442792ms
warmup propose calls=50 errors=0 p50=583.333µs p95=679.208µs p99=796.25µs
warmup hybrid calls=50 errors=0 p50=685.084µs p95=807.709µs p99=891.625µs
measured recall calls=9000 errors=0 p50=603.792µs p95=3.3335ms p99=3.48175ms
measured propose calls=1000 errors=0 p50=673.875µs p95=815.416µs p99=930.041µs
measured hybrid calls=1000 errors=0 p50=674.75µs p95=801.292µs p99=913.041µs
concurrency=8 setup=244.1335ms
cold_A=10.043708ms
cold_B=9.649917ms
cold_C=10.064292ms
cold_D=9.995125ms
cold_E=10.456292ms
warmup recall calls=450 errors=0 p50=9.288375ms p95=13.578542ms p99=14.268917ms
warmup propose calls=50 errors=0 p50=8.903541ms p95=13.841291ms p99=15.888083ms
warmup hybrid calls=50 errors=0 p50=8.7065ms p95=13.350667ms p99=16.453708ms
measured recall calls=9000 errors=0 p50=9.18175ms p95=13.769375ms p99=15.895625ms
measured propose calls=1000 errors=0 p50=8.884917ms p95=12.770875ms p99=14.425375ms
measured hybrid calls=1000 errors=0 p50=8.902625ms p95=13.531292ms p99=14.37675ms
seed=20261231 os=darwin arch=arm64 cpus=12 go=go1.26.12
concurrency=1 setup=245.694542ms
cold_A=11.1015ms
cold_B=9.974417ms
cold_C=9.649208ms
cold_D=8.957708ms
cold_E=9.787791ms
warmup recall calls=450 errors=0 p50=582.209µs p95=3.257ms p99=3.365208ms
warmup propose calls=50 errors=0 p50=596.459µs p95=657.667µs p99=754.791µs
warmup hybrid calls=50 errors=0 p50=662.708µs p95=765.417µs p99=770.334µs
measured recall calls=9000 errors=0 p50=621.333µs p95=3.387834ms p99=3.641958ms
measured propose calls=1000 errors=0 p50=660.875µs p95=908.792µs p99=1.27675ms
measured hybrid calls=1000 errors=0 p50=657.542µs p95=889.083µs p99=1.116083ms
concurrency=8 setup=245.516708ms
cold_A=10.991625ms
cold_B=9.849792ms
cold_C=9.707209ms
cold_D=9.224625ms
cold_E=8.666958ms
warmup recall calls=450 errors=0 p50=9.065083ms p95=13.862167ms p99=14.2675ms
warmup propose calls=50 errors=0 p50=8.903959ms p95=14.23975ms p99=16.750958ms
warmup hybrid calls=50 errors=0 p50=8.894084ms p95=14.104583ms p99=16.676542ms
measured recall calls=9000 errors=0 p50=8.899084ms p95=13.660459ms p99=15.881083ms
measured propose calls=1000 errors=0 p50=8.723791ms p95=12.104292ms p99=14.086958ms
measured hybrid calls=1000 errors=0 p50=8.709584ms p95=13.538875ms p99=14.073625ms
seed=20261231 os=darwin arch=arm64 cpus=12 go=go1.26.12
concurrency=1 setup=247.587625ms
cold_A=10.334292ms
cold_B=9.387584ms
cold_C=8.892708ms
cold_D=9.156166ms
cold_E=9.572333ms
warmup recall calls=450 errors=0 p50=540.625µs p95=3.196708ms p99=3.317125ms
warmup propose calls=50 errors=0 p50=561.875µs p95=663.292µs p99=751.75µs
warmup hybrid calls=50 errors=0 p50=635.875µs p95=706.75µs p99=839.916µs
measured recall calls=9000 errors=0 p50=552.666µs p95=3.269875ms p99=3.363833ms
measured propose calls=1000 errors=0 p50=656.958µs p95=785.75µs p99=878.334µs
measured hybrid calls=1000 errors=0 p50=651.5µs p95=740.625µs p99=843.667µs
concurrency=8 setup=246.42ms
cold_A=10.938084ms
cold_B=9.556709ms
cold_C=9.600833ms
cold_D=9.438375ms
cold_E=9.453625ms
warmup recall calls=450 errors=0 p50=9.238917ms p95=14.079667ms p99=14.610709ms
warmup propose calls=50 errors=0 p50=9.204708ms p95=14.311459ms p99=16.736333ms
warmup hybrid calls=50 errors=0 p50=8.997417ms p95=14.192708ms p99=16.128958ms
measured recall calls=9000 errors=0 p50=9.441708ms p95=14.251791ms p99=15.988458ms
measured propose calls=1000 errors=0 p50=9.155125ms p95=13.320667ms p99=14.684542ms
measured hybrid calls=1000 errors=0 p50=9.162958ms p95=13.948292ms p99=14.622375ms
```

## Schema 8 upgrade rehearsal

2027-01-01 • Test code eb183b1 on Apple M3 Pro, 12 logical CPUs, 18 GiB RAM, internal SSD, macOS 27.3 arm64, Go 1.26.12 and SQLCipher 4.22.0. These are local synthetic measurements. Power state and OS caches were uncontrolled.

| Records and grant wording | Median first unlock | Before MiB | After MiB | Journal peak MiB | Combined peak MiB | Extra MiB |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 10,000 short | 30.63 ms | 3.74 | 4.41 | 1.55 | 5.96 | 2.22 |
| 100,000 short | 336.02 ms | 37.28 | 44.50 | 15.17 | 59.67 | 22.39 |
| 10,000 longer | 354.93 ms | 42.77 | 56.02 | 28.08 | 84.10 | 41.33 |

**Plan for wording size as well as record count.** Adding 1,008 bytes per grant to the smaller fixture produced the largest measured increase. The rollback journal disappeared after commit, but the upgraded database remained larger. The sampled peaks exclude the [protected rollback copy](RECOVERY.md). They cannot establish a safe free-space minimum.

### Reproduce

Run from the repository root. Each invocation creates private temporary directories with fresh random keys. No existing vault path or Keychain account is accepted.

```sh
. scripts/env.sh
go test -count=1 -run 'TestSchemaUpgradeRehearsal|TestUpgradePreflight|Test.*UpgradeDisk|TestPostingUpgrade' ./internal/app
go test -count=3 -run "^$" -bench "^BenchmarkSchemaUpgrade$" -benchtime=1x ./internal/app
```

The [fixture](../internal/app/upgrade_bench_test.go) reconstructs the schema 7 grant layout and version in an empty encrypted test vault. It approximates a clean earlier database. Historical page layout, fragmentation, multiple revisions and accumulated archives can differ. Each item has one private revision, one grant, one share history entry and one search entry. Four readers in the same space receive equal disjoint partitions. The longer case appends 112 repetitions of a nine-byte word with its leading space. Preflight checks the starting schema and all four reader index counts.

Each trial times the first application unlock with the key already in memory, including database open, migration, index rebuild, pruning and commit. It excludes key retrieval, fixture creation, subsequent checks and restart. The [sampler](../internal/app/upgrade_disk_test.go) reads the logical lengths of the database and rollback journal before, during and after unlock, aiming for 1 ms intervals. Peak is the largest paired sum. Extra is that peak minus the starting size. Journal peak is reported independently. Sequential file stats can miss brief spikes and sampling adds overhead. These figures exclude filesystem allocation effects, snapshots, credentials and unrelated files.

After unlock and again after reopening the vault, the [verifier](../internal/app/upgrade_verify_test.go) checks schema 8, row counts and every posting against its expected reader, grant and revision. It exercises live recall at both ends of each reader partition and checks private and other-reader misses. A smaller 128-record run exercises the same path in ordinary tests. All nine measured trials passed. Use one iteration per trial to keep the time and disk fields paired.

### Recorded trials

```text
BenchmarkSchemaUpgrade/10000-12 1 31559041 ns/op 4628480 after-B 3923968 before-B 2327088 extra-B 1622576 journal-B 6251056 peak-B 33.00 samples
BenchmarkSchemaUpgrade/10000-12 1 30579875 ns/op 4628480 after-B 3923968 before-B 2327088 extra-B 1622576 journal-B 6251056 peak-B 32.00 samples
BenchmarkSchemaUpgrade/10000-12 1 30628375 ns/op 4628480 after-B 3923968 before-B 2327088 extra-B 1622576 journal-B 6251056 peak-B 32.00 samples
BenchmarkSchemaUpgrade/100000-12 1 335390792 ns/op 46657536 after-B 39092224 before-B 23475560 extra-B 15910248 journal-B 62567784 peak-B 337.0 samples
BenchmarkSchemaUpgrade/100000-12 1 337732083 ns/op 46657536 after-B 39092224 before-B 23475560 extra-B 15910248 journal-B 62567784 peak-B 339.0 samples
BenchmarkSchemaUpgrade/100000-12 1 336016416 ns/op 46657536 after-B 39092224 before-B 23475560 extra-B 15910248 journal-B 62567784 peak-B 337.0 samples
BenchmarkSchemaUpgrade/10000-long-12 1 354928542 ns/op 58736640 after-B 44843008 before-B 43340544 extra-B 29446912 journal-B 88183552 peak-B 356.0 samples
BenchmarkSchemaUpgrade/10000-long-12 1 365059458 ns/op 58736640 after-B 44843008 before-B 43340544 extra-B 29446912 journal-B 88183552 peak-B 366.0 samples
BenchmarkSchemaUpgrade/10000-long-12 1 354135667 ns/op 58736640 after-B 44843008 before-B 43340544 extra-B 29446912 journal-B 88183552 peak-B 355.0 samples
```

## Capacity failure and retry

2027-01-01 • Functional test on macOS 27.3 arm64, Go 1.26.12 and SQLCipher 4.22.0. Reproduce using the [schema upgrade fixture](#schema-8-upgrade-rehearsal) in a temporary directory.

```sh
. scripts/env.sh
go test -count=3 -race -run 'TestUpgradeDiskFull|TestPostingUpgrade|TestDiskFullNoRetry|TestCommandFailure|TestIsFull' ./internal/app ./internal/mcp ./internal/owner ./internal/storage
```

[The application test](../internal/app/upgrade_full_test.go) starts with 4,096 synthetic records in a reconstructed schema 7 vault. It opens the encrypted database and sets SQLite’s connection-local page limit to the current page count or eight pages above it. It then runs the same locked transaction used after opening a keyed database during unlock. Both limits produced SQLITE_FULL in each of three race-enabled runs. No system quota, volume or existing vault was changed.

The test requires a closed handle and denied recall. Before a normal unlock can rebuild indexes, the [rollback checks](../internal/app/upgrade_rollback_verify_test.go) reopen the file with SQLCipher, check integrity and foreign keys, verify the old schema, and match records, revisions, shares and grants through all four original search indexes. A normal unlock on a new connection removes the test limit. Both the retry and the next restart must pass the schema 8 checks. The MCP test uses a fake backend to check error redaction and single dispatch.

This is a database page-growth limit. It does not simulate a physical volume running out of space, a failed journal write, abrupt process termination or power loss. No timing target applies to the injected failure.

## Interrupted upgrade

On macOS 27.3 arm64 (Apple M3 Pro), Go 1.26.12 and SQLCipher 4.22.0, run from the repository root with local sockets available.

```sh
. scripts/env.sh
go test -race -count=3 -run 'Test(MigrationInterruption|InterruptedArtifacts|SocketRestart|SingleOwner|OwnerCrashRestart)$' ./internal/app ./cmd/memosatchel
go test -count=3 -run '^$' -bench '^BenchmarkInterruptedUpgrade$' -benchtime=1x ./internal/app
```

A subprocess migrates 4,096 synthetic schema 7 records with a 16-page test cache and spill enabled. It exits without cleanup immediately before or after commit. Before recovery the uncommitted case requires database growth and a populated rollback journal. The marker scan covers selected synthetic strings only. The correctness test inspects the recovered schema directly before two application unlocks to expose rollback errors.

The benchmark skips that inspection and times the first application unlock, including any rollback and retry. Setup, process exit and subsequent reader checks are outside timing.

| Exit point | Three unlock samples in ms |
| --- | --- |
| Before commit | 15.054, 14.272, 14.359 |
| After commit | 0.414, 0.386, 0.407 |

These are local observations with potentially warm filesystem caches. They do not establish latency targets, physical disk exhaustion behavior, mid-write recovery or power-loss durability.

## Linux with external routes disabled

[Hosted run 53135613292](https://github.com/ronli-io/memosatchel/actions/runs/53135613292/job/164541644559) at 7dcf8dc on 2027-01-01. Reproduce with [the isolated harness](OFFLINE.md#isolated-linux-checks). Ubuntu 24.04 hosted runner, Debian trixie container, Linux amd64, four logical CPUs, Go 1.26.12, OpenSSL 3.5.10 and SQLCipher 4.22.0. CPU model and host RAM were unrecorded. The temporary vault was on tmpfs. This measures synthetic tool operation without external routes. It cannot validate durable SSD performance or the reference host.

Seed 20261231, 10,000 records, five connections, 500 warmups then 10,000 measured calls per worker setting. Hybrid calls are a subset of recall. All times in milliseconds. Zero errors including warmups.

| Workers | Setup | Cold A | Cold B | Cold C | Cold D | Cold E |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | 479.396872 | 6.794559 | 5.933949 | 5.402911 | 5.328894 | 5.317447 |
| 8 | 479.066326 | 6.789005 | 6.019879 | 6.093239 | 5.977414 | 6.081185 |

| Workers | Operation | Calls | p50 | p95 | p99 |
| --- | --- | --- | --- | --- | --- |
| 1 | Recall | 9,000 | 0.951301 | 4.723710 | 5.050130 |
| 1 | Hybrid | 1,000 | 1.123225 | 1.284046 | 1.479029 |
| 1 | Propose | 1,000 | 1.014631 | 1.191752 | 1.385735 |
| 8 | Recall | 9,000 | 12.221627 | 18.471478 | 19.900154 |
| 8 | Hybrid | 1,000 | 11.944220 | 18.251870 | 19.252089 |
| 8 | Propose | 1,000 | 11.838429 | 16.368855 | 19.221993 |

Eight-worker recall missed the 10 ms median target. Recall p95 and p99 and proposal p95 were within the numerical budgets. Repeat on the specified SSD host before drawing release conclusions. No CI timing threshold is enforced.

## Recall by query class

2027-01-01 • CLI at 36956f6. Apple M3 Pro, 12 logical CPUs, 18 GiB RAM, internal SSD, macOS 27.3 arm64, Go 1.26.12, SQLCipher 4.22.0, Go MCP SDK 1.9.1. Direct local build with `. scripts/env.sh`, `go build -o bin/memosatchel ./cmd/memosatchel` and `bin/memosatchel bench`. Uncontrolled cache and power state. This exceeds the reference hardware.

[Workload and checks](../internal/measure/README.md) use 10,000 encrypted synthetic records, five client sessions and 500 warmups per concurrency level. Only recall and propose contribute to the total of 10,000 measured calls per level. Common, unique, hybrid and miss partition recall. Miss combines absent, expired and revoked. The verifier checks decoded structured items and matching text after timing. Validation overhead may affect worker pacing. Earlier trials used weaker checks.

```text
seed=20261231 os=darwin arch=arm64 cpus=12 go=go1.26.12
concurrency=1 setup=254.41625ms
cold_A=9.945334ms
cold_B=8.227375ms
cold_C=8.5645ms
cold_D=8.188041ms
cold_E=8.098417ms
warmup recall calls=450 errors=0 p50=598.916µs p95=3.26875ms p99=3.414083ms
warmup propose calls=50 errors=0 p50=579.333µs p95=672.042µs p99=808.166µs
warmup hybrid calls=50 errors=0 p50=673.125µs p95=802µs p99=872.333µs
warmup common calls=150 errors=0 p50=3.129916ms p95=3.336917ms p99=3.446834ms
warmup unique calls=100 errors=0 p50=548.459µs p95=655.667µs p99=871.875µs
warmup miss calls=150 errors=0 p50=514.208µs p95=596.5µs p99=702.833µs
measured recall calls=9000 errors=0 p50=603.042µs p95=3.313875ms p99=3.5615ms
measured propose calls=1000 errors=0 p50=654.5µs p95=827.583µs p99=1.006917ms
measured hybrid calls=1000 errors=0 p50=665.875µs p95=790.834µs p99=941.792µs
measured common calls=3000 errors=0 p50=3.119459ms p95=3.483458ms p99=3.82575ms
measured unique calls=2000 errors=0 p50=532µs p95=671.708µs p99=813.084µs
measured miss calls=3000 errors=0 p50=501µs p95=631.375µs p99=757.291µs
concurrency=8 setup=242.566167ms
cold_A=9.338ms
cold_B=8.252542ms
cold_C=7.866208ms
cold_D=8.14825ms
cold_E=7.655833ms
warmup recall calls=450 errors=0 p50=10.095625ms p95=13.970208ms p99=28.932333ms
warmup propose calls=50 errors=0 p50=9.1775ms p95=13.855792ms p99=32.916ms
warmup hybrid calls=50 errors=0 p50=8.589417ms p95=14.215291ms p99=32.922667ms
warmup common calls=150 errors=0 p50=10.999041ms p95=14.632875ms p99=23.589541ms
warmup unique calls=100 errors=0 p50=8.594875ms p95=13.66525ms p99=32.812875ms
warmup miss calls=150 errors=0 p50=8.618959ms p95=13.393375ms p99=28.860542ms
measured recall calls=9000 errors=0 p50=8.847875ms p95=13.605417ms p99=14.748541ms
measured propose calls=1000 errors=0 p50=8.631458ms p95=12.068959ms p99=13.784833ms
measured hybrid calls=1000 errors=0 p50=8.670917ms p95=13.440333ms p99=13.923417ms
measured common calls=3000 errors=0 p50=10.958583ms p95=13.839ms p99=16.211708ms
measured unique calls=2000 errors=0 p50=8.590625ms p95=12.941541ms p99=13.978334ms
measured miss calls=3000 errors=0 p50=8.587209ms p95=13.26675ms p99=13.864667ms
```

All 20,000 measured calls and 1,000 warmups passed. Aggregate eight-worker recall p50 was 8.848 ms. Common queries took 3.119 ms at one worker versus 0.532 ms for unique terms. With eight workers even misses reached 8.587 ms at the median. A larger page cache in a temporary benchmark overlay gave no consistent benefit in the common-term microbenchmark. The application cache setting is unchanged.

The [mixed vault profile](../internal/measure/README.md#mixed-vault-profile) at 8a64eda used 1,800 calls per trial twice per worker count with CPU and mutex profiling enabled. Elapsed time per completed operation was 1.237 and 1.253 ms with one worker, 1.229 and 1.248 ms with eight. The mutex profile attributed 31.05 seconds of cumulative waiting to the lock released in Vault.Recall across the profile. This is summed goroutine delay, not wall time. CPU samples were dominated by runtime and native call boundaries. They do not isolate a particular SQL operation.

The shared lock protects authorization, expiry, audit and revocation ordering. These results support reducing work in the serialized path. They do not justify loosening those checks or claiming a production speedup. Reference-host measurements remain open.

## Ranked posting checks

2027-01-01 • Compare 8faf2d5 with the query in 3b81f23 on Apple M3 Pro, 12 logical CPUs, 18 GiB RAM, internal SSD, macOS 27.3 arm64, Go 1.26.12 and SQLCipher 4.22.0. See [ADR 0014](adr/0014-ranked-posting-checks.md). Each build used the same encrypted toolchain and [strict SDK workload](../internal/measure/README.md). Run `. scripts/env.sh` and `go build -o bin/memosatchel ./cmd/memosatchel` on each revision, then run the two binaries with `bench` in baseline, revised, revised, baseline order.

Each trial used 10,000 synthetic records and five client sessions with 500 warmups and 10,000 measured calls per worker setting. All 80,000 measured calls and 4,000 warmups passed. Eight-worker common-query p50 fell about 25% comparing the mean of the two run medians. Aggregate recall p50 fell about 19%. Power state, background workload and caches were uncontrolled. This is a local comparison on hardware above the reference specification.

| Run | One-worker common p50 (ms) | Eight-worker common p50 (ms) | Eight-worker recall p50 (ms) | Eight-worker recall p95 (ms) |
| --- | --- | --- | --- | --- |
| Baseline 1 | 3.090 | 10.918 | 9.018 | 13.549 |
| Revised 1 | 2.214 | 8.184 | 7.487 | 9.989 |
| Revised 2 | 2.191 | 8.170 | 7.040 | 9.975 |
| Baseline 2 | 3.111 | 10.960 | 8.946 | 13.599 |

### Vault-only cost per operation

Run `go test -run '^$' -bench '^Benchmark(VaultRecall|StaleCommonRecall)$' -benchtime=200x -count=2 ./internal/app` on each version. Copy only the updated recall_bench_test.go into a disposable baseline checkout to reproduce the added [stale fixture](../internal/measure/README.md#stale-posting-cost). The stale test deliberately forces the retry on every call. Both versions must exclude the invalid posting. It measures the cost of the retry scenario, not how often stale postings occur.

| Query | Baseline ms/op | Revised ms/op |
| --- | --- | --- |
| Common | 3.197, 3.115 | 2.070, 2.117 |
| Unique | 0.406, 0.400 | 0.384, 0.391 |
| Absent | 0.387, 0.388 | 0.380, 0.379 |
| Stale common winner | 2.920, 2.909 | 4.579, 4.601 |

<details>
<summary>Raw SDK timings in execution order</summary>

```text
seed=20261231 os=darwin arch=arm64 cpus=12 go=go1.26.12
concurrency=1 setup=254.20425ms
cold_A=9.296209ms
cold_B=8.222333ms
cold_C=8.226291ms
cold_D=7.615583ms
cold_E=7.876125ms
warmup recall calls=450 errors=0 p50=587.833µs p95=3.2465ms p99=3.632ms
warmup propose calls=50 errors=0 p50=569.625µs p95=719.125µs p99=735.167µs
warmup hybrid calls=50 errors=0 p50=667.625µs p95=825.917µs p99=876.5µs
warmup common calls=150 errors=0 p50=3.119208ms p95=3.438667ms p99=4.088791ms
warmup unique calls=100 errors=0 p50=534.625µs p95=660.542µs p99=753.166µs
warmup miss calls=150 errors=0 p50=498.583µs p95=591.75µs p99=685.209µs
measured recall calls=9000 errors=0 p50=581.833µs p95=3.243667ms p99=3.460958ms
measured propose calls=1000 errors=0 p50=644.709µs p95=795.916µs p99=906.666µs
measured hybrid calls=1000 errors=0 p50=643.542µs p95=786.583µs p99=938.875µs
measured common calls=3000 errors=0 p50=3.090458ms p95=3.396875ms p99=3.674083ms
measured unique calls=2000 errors=0 p50=512.166µs p95=676.917µs p99=815.333µs
measured miss calls=3000 errors=0 p50=480.292µs p95=617.25µs p99=776.25µs
concurrency=8 setup=246.560375ms
cold_A=9.775875ms
cold_B=8.451333ms
cold_C=7.840959ms
cold_D=7.982584ms
cold_E=7.645333ms
warmup recall calls=450 errors=0 p50=9.100583ms p95=13.558875ms p99=14.434042ms
warmup propose calls=50 errors=0 p50=8.973333ms p95=13.856416ms p99=15.956584ms
warmup hybrid calls=50 errors=0 p50=8.7785ms p95=13.473042ms p99=16.310167ms
warmup common calls=150 errors=0 p50=10.952625ms p95=13.929792ms p99=15.966416ms
warmup unique calls=100 errors=0 p50=8.674833ms p95=11.792041ms p99=13.924125ms
warmup miss calls=150 errors=0 p50=8.667416ms p95=11.320333ms p99=14.151917ms
measured recall calls=9000 errors=0 p50=9.018416ms p95=13.549375ms p99=15.8715ms
measured propose calls=1000 errors=0 p50=8.681708ms p95=13.14375ms p99=14.267416ms
measured hybrid calls=1000 errors=0 p50=8.747291ms p95=13.432333ms p99=14.441417ms
measured common calls=3000 errors=0 p50=10.917958ms p95=13.831208ms p99=16.236292ms
measured unique calls=2000 errors=0 p50=8.638458ms p95=13.22475ms p99=13.980875ms
measured miss calls=3000 errors=0 p50=8.638708ms p95=13.267625ms p99=14.130334ms
seed=20261231 os=darwin arch=arm64 cpus=12 go=go1.26.12
concurrency=1 setup=253.007666ms
cold_A=9.108292ms
cold_B=8.066125ms
cold_C=7.975458ms
cold_D=7.80275ms
cold_E=7.735709ms
warmup recall calls=450 errors=0 p50=581.958µs p95=2.326125ms p99=2.522042ms
warmup propose calls=50 errors=0 p50=568.417µs p95=727.166µs p99=804.625µs
warmup hybrid calls=50 errors=0 p50=661.125µs p95=785.291µs p99=948.791µs
warmup common calls=150 errors=0 p50=2.198042ms p95=2.431917ms p99=2.665458ms
warmup unique calls=100 errors=0 p50=532.125µs p95=613.708µs p99=773.459µs
warmup miss calls=150 errors=0 p50=497.584µs p95=619.291µs p99=837.709µs
measured recall calls=9000 errors=0 p50=574.583µs p95=2.330917ms p99=2.461708ms
measured propose calls=1000 errors=0 p50=648.291µs p95=811.708µs p99=1.070625ms
measured hybrid calls=1000 errors=0 p50=646.459µs p95=750µs p99=903.542µs
measured common calls=3000 errors=0 p50=2.214291ms p95=2.414084ms p99=2.599ms
measured unique calls=2000 errors=0 p50=517.958µs p95=642.75µs p99=771.458µs
measured miss calls=3000 errors=0 p50=485.958µs p95=590.208µs p99=733.25µs
concurrency=8 setup=242.748584ms
cold_A=9.6515ms
cold_B=7.98975ms
cold_C=7.986333ms
cold_D=7.599166ms
cold_E=7.5375ms
warmup recall calls=450 errors=0 p50=6.864917ms p95=9.863333ms p99=10.127666ms
warmup propose calls=50 errors=0 p50=6.841416ms p95=9.906291ms p99=11.270542ms
warmup hybrid calls=50 errors=0 p50=6.706667ms p95=9.886583ms p99=11.481375ms
warmup common calls=150 errors=0 p50=8.111542ms p95=9.931ms p99=11.26275ms
warmup unique calls=100 errors=0 p50=6.667833ms p95=8.389625ms p99=9.951959ms
warmup miss calls=150 errors=0 p50=6.547208ms p95=8.314291ms p99=9.96975ms
measured recall calls=9000 errors=0 p50=7.487167ms p95=9.988584ms p99=11.615125ms
measured propose calls=1000 errors=0 p50=6.887625ms p95=9.680875ms p99=10.748042ms
measured hybrid calls=1000 errors=0 p50=6.850416ms p95=9.838583ms p99=11.107042ms
measured common calls=3000 errors=0 p50=8.184417ms p95=10.488542ms p99=11.863958ms
measured unique calls=2000 errors=0 p50=6.846667ms p95=9.655667ms p99=10.895375ms
measured miss calls=3000 errors=0 p50=6.831042ms p95=9.7255ms p99=11.082458ms
seed=20261231 os=darwin arch=arm64 cpus=12 go=go1.26.12
concurrency=1 setup=246.833875ms
cold_A=9.272209ms
cold_B=8.483209ms
cold_C=7.914ms
cold_D=8.160417ms
cold_E=7.794125ms
warmup recall calls=450 errors=0 p50=573.333µs p95=2.336083ms p99=2.489167ms
warmup propose calls=50 errors=0 p50=582.166µs p95=640µs p99=811.792µs
warmup hybrid calls=50 errors=0 p50=655.75µs p95=728.917µs p99=787.833µs
warmup common calls=150 errors=0 p50=2.211458ms p95=2.477417ms p99=2.741125ms
warmup unique calls=100 errors=0 p50=524.75µs p95=601.75µs p99=699.125µs
warmup miss calls=150 errors=0 p50=482.042µs p95=589.125µs p99=711µs
measured recall calls=9000 errors=0 p50=541.083µs p95=2.290875ms p99=2.387917ms
measured propose calls=1000 errors=0 p50=628.167µs p95=774.709µs p99=852.792µs
measured hybrid calls=1000 errors=0 p50=632.125µs p95=725.375µs p99=848.041µs
measured common calls=3000 errors=0 p50=2.190959ms p95=2.354334ms p99=2.492458ms
measured unique calls=2000 errors=0 p50=499.958µs p95=591.458µs p99=672µs
measured miss calls=3000 errors=0 p50=467.417µs p95=557.958µs p99=636.042µs
concurrency=8 setup=245.295667ms
cold_A=9.913958ms
cold_B=8.409125ms
cold_C=7.903708ms
cold_D=8.243833ms
cold_E=7.836417ms
warmup recall calls=450 errors=0 p50=7.015167ms p95=9.911833ms p99=10.750667ms
warmup propose calls=50 errors=0 p50=6.91975ms p95=10.079042ms p99=12.278084ms
warmup hybrid calls=50 errors=0 p50=6.841792ms p95=10.173916ms p99=11.777208ms
warmup common calls=150 errors=0 p50=8.213833ms p95=10.171458ms p99=11.722375ms
warmup unique calls=100 errors=0 p50=6.872458ms p95=8.741166ms p99=9.999708ms
warmup miss calls=150 errors=0 p50=6.728542ms p95=8.599875ms p99=10.0045ms
measured recall calls=9000 errors=0 p50=7.040042ms p95=9.974834ms p99=11.582333ms
measured propose calls=1000 errors=0 p50=6.77125ms p95=9.649542ms p99=10.873833ms
measured hybrid calls=1000 errors=0 p50=6.770125ms p95=9.874041ms p99=10.365625ms
measured common calls=3000 errors=0 p50=8.170416ms p95=10.226792ms p99=11.969292ms
measured unique calls=2000 errors=0 p50=6.710916ms p95=9.718459ms p99=10.901042ms
measured miss calls=3000 errors=0 p50=6.723875ms p95=9.676ms p99=10.642625ms
seed=20261231 os=darwin arch=arm64 cpus=12 go=go1.26.12
concurrency=1 setup=244.840333ms
cold_A=11.472375ms
cold_B=10.265584ms
cold_C=9.647625ms
cold_D=8.924333ms
cold_E=8.585333ms
warmup recall calls=450 errors=0 p50=568.375µs p95=3.230458ms p99=3.4255ms
warmup propose calls=50 errors=0 p50=580µs p95=835.084µs p99=874.917µs
warmup hybrid calls=50 errors=0 p50=648.583µs p95=750.958µs p99=802.708µs
warmup common calls=150 errors=0 p50=3.103375ms p95=3.349083ms p99=3.594292ms
warmup unique calls=100 errors=0 p50=526.459µs p95=618.875µs p99=650.083µs
warmup miss calls=150 errors=0 p50=491.625µs p95=622.041µs p99=744.875µs
measured recall calls=9000 errors=0 p50=563.667µs p95=3.247666ms p99=3.407167ms
measured propose calls=1000 errors=0 p50=643.958µs p95=781.125µs p99=864.458µs
measured hybrid calls=1000 errors=0 p50=647µs p95=753.917µs p99=824.667µs
measured common calls=3000 errors=0 p50=3.110875ms p95=3.348333ms p99=3.549291ms
measured unique calls=2000 errors=0 p50=516.125µs p95=624.042µs p99=733.041µs
measured miss calls=3000 errors=0 p50=483.5µs p95=582.291µs p99=667.666µs
concurrency=8 setup=244.39325ms
cold_A=9.434542ms
cold_B=8.37625ms
cold_C=8.3585ms
cold_D=7.948ms
cold_E=8.432833ms
warmup recall calls=450 errors=0 p50=8.824542ms p95=13.527625ms p99=13.951167ms
warmup propose calls=50 errors=0 p50=8.704458ms p95=13.783083ms p99=15.901583ms
warmup hybrid calls=50 errors=0 p50=8.647917ms p95=13.431667ms p99=16.233333ms
warmup common calls=150 errors=0 p50=10.9655ms p95=13.674083ms p99=15.927292ms
warmup unique calls=100 errors=0 p50=8.653083ms p95=11.537875ms p99=13.539625ms
warmup miss calls=150 errors=0 p50=8.571875ms p95=11.352125ms p99=13.666833ms
measured recall calls=9000 errors=0 p50=8.945917ms p95=13.599291ms p99=15.035792ms
measured propose calls=1000 errors=0 p50=8.668875ms p95=12.433625ms p99=13.931042ms
measured hybrid calls=1000 errors=0 p50=8.686708ms p95=13.434584ms p99=14.018333ms
measured common calls=3000 errors=0 p50=10.959875ms p95=13.860041ms p99=16.244ms
measured unique calls=2000 errors=0 p50=8.60025ms p95=13.149458ms p99=14.003625ms
measured miss calls=3000 errors=0 p50=8.612541ms p95=13.237542ms p99=13.898667ms
```

</details>

## Paired Linux recall

2027-01-01 UTC • [Push job](https://github.com/ronli-io/memosatchel/actions/runs/53150460167/job/164588247335) and [PR job](https://github.com/ronli-io/memosatchel/actions/runs/53150491290/job/164588342110) at 66dc385. Each job used the search implementation from 8faf2d5 for the baseline and the ranked posting checks from PR #13 for the candidate. All other production sources were identical. The [reproduction procedure](OFFLINE.md#compare-two-search-implementations) keeps compiler, SDK, engine, benchmark harness and container fixed within each comparison.

Both Ubuntu 24.04 jobs used Linux amd64 Debian trixie containers with four logical CPUs, 15,983 MiB visible memory, Go 1.26.12, SQLCipher 4.22.0, OpenSSL 3.5.10, Go MCP SDK 1.9.1 and tmpfs. The first reported AMD EPYC with no more specific matched label, the second AMD EPYC 9V74. Both reported unlimited local cgroup CPU quota, a 100,000 µs period and zero throttled periods and microseconds at all five snapshots. These counters do not exclude hypervisor scheduling delays or competing workloads.

Each job ran baseline, candidate, candidate, baseline. Each trial used seed 20261231, 10,000 encrypted synthetic records, five sessions, 500 warmups and 10,000 measured calls at each concurrency. No errors across 160,000 measured calls and 8,000 warmups. Raw [push](benchmarks/linux-paired-push.txt) and [PR](benchmarks/linux-paired-pr.txt) samples include setup, cold starts, counts and p50/p95/p99. Common queries are included in recall.

| Job | Workers | Query | Baseline ms | Candidate ms | Change |
| --- | ---: | --- | ---: | ---: | ---: |
| Push | 1 | Common | 3.483 | 2.569 | −26.22% |
| Push | 8 | Common | 11.348 | 8.755 | −22.85% |
| Push | 8 | All recall | 9.555 | 7.701 | −19.41% |
| PR | 1 | Common | 4.183 | 3.164 | −24.35% |
| PR | 8 | Common | 14.431 | 10.718 | −25.73% |
| PR | 8 | All recall | 11.798 | 9.243 | −21.65% |

Times are arithmetic means of two run medians per implementation. Percent changes use unrounded means. The two jobs show a similar relative gain despite different baseline speeds. All four candidate eight-worker aggregate medians fell below 10 ms. Earlier unpaired runs of the same query in PR #13 reached 12.76 and 13.01 ms. These observations do not identify a single cause for variability or establish the four-core, 8 GB SSD target. Keep the [stale retry cost](#vault-only-cost-per-operation) separate.

## Desktop owner search

Run `go test ./internal/app -run '^$' -bench '^BenchmarkDesktop$' -benchtime=1s -benchmem` after loading scripts/env.sh. On 2027-01-02 the Apple M3 Pro, macOS 27.3 arm64, Go 1.26.12 and SQLCipher 4.22.0 ran a warm single-owner search on 10,000 encrypted synthetic memories. The first page averaged 7.506 ms over 157 iterations and an absent substring averaged 3.218 ms over 372 iterations. These measurements include live metadata and pruning. They exclude bridge serialization and rendering. This is a private substring scan, independent of the recipient search benchmark and the reference machine gate.
