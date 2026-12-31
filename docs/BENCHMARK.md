# Local benchmark • 2026-12-31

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
