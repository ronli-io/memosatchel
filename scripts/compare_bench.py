"""Validate a synthetic benchmark against local targets or compare paired runs."""
from decimal import Decimal
import re
import sys

MIX = {"recall": 9, "propose": 1, "hybrid": 1, "common": 3, "unique": 2, "miss": 3}
SCALE = {"ns": Decimal("0.000001"), "µs": Decimal("0.001"), "ms": 1, "s": 1000}


def milliseconds(raw):
    match = re.fullmatch(r"([0-9]{1,10}(?:[.][0-9]{1,9})?)(ns|µs|ms|s)", raw)
    if not match or Decimal(match[1]) <= 0:
        raise ValueError("invalid duration")
    return Decimal(match[1]) * SCALE[match[2]]


def parse(text, builds):
    # Restrict echoed output to the CLI's own line format.
    lines = iter(text.removesuffix("\n").split("\n"))

    def row(pattern):
        match = re.fullmatch(pattern, next(lines, ""))
        if not match:
            raise ValueError("missing or invalid benchmark row")
        return match

    header = None
    timings = {}
    for build in builds:
        if build:
            row("trial=" + build)
        platform = "linux" if build else "(linux|darwin)"
        current = row(r"seed=20261231 os=" + platform +
                      r" arch=(amd64|arm64) cpus=[1-9][0-9]{0,4} go=go1[.][0-9]{1,3}[.][0-9]{1,3}")[0]
        if header and current != header:
            raise ValueError("inconsistent benchmark environment")
        header = current
        for workers in (1, 8):
            milliseconds(row(f"concurrency={workers} setup=(.+)")[1])
            for client in "ABCDE":
                milliseconds(row(f"cold_{client}=(.+)")[1])
            for phase, size in (("warmup", 500), ("measured", 10000)):
                for op, tenths in MIX.items():
                    expected = f"{phase} {op} calls={size * tenths // 10} errors=0 "
                    values = row(expected + r"p50=([^ ]+) p95=([^ ]+) p99=([^ ]+)")
                    times = [milliseconds(v) for v in values.groups()]
                    if times != sorted(times):
                        raise ValueError("unordered percentiles")
                    if phase == "measured":
                        timings.setdefault((workers, op), []).append(dict(zip((50, 95, 99), times)))
    if next(lines, None) is not None:
        raise ValueError("unexpected extra output")

    return timings


def assess(text):
    timings = parse(text, (None,))
    # PRD section 7 applies to aggregate measured recall and durable proposals.
    limits = (("recall", 50, 10), ("recall", 95, 30), ("recall", 99, 80), ("propose", 95, 50))
    report = []
    for workers in (1, 8):
        fields = [f"workers={workers}"]
        for op, percentile, limit in limits:
            actual = timings[workers, op][0][percentile]
            status = "met" if actual <= limit else "over"
            fields.append(f"{op}_p{percentile}={status}")
        report.append(" ".join(fields))
    return "\n".join(report)


def compare(text):
    timings = parse(text, ("baseline", "candidate", "candidate", "baseline"))
    report = []
    for (workers, op), trials in timings.items():
        a, b, c, d = (times[50] for times in trials)
        before, after = (a + d) / 2, (b + c) / 2
        report.append(f"workers={workers} {op} baseline_ms={before:.6f} "
                      f"candidate_ms={after:.6f} change_pct={100 * (after / before - 1):+.2f}")
    return "\n".join(report)


if __name__ == "__main__":
    if sys.argv[1:] not in ([], ["--single"]):
        sys.exit("Usage: compare_bench.py [--single]")
    try:
        raw = sys.stdin.buffer.read(65537)
        if len(raw) > 65536:
            raise ValueError
        text = raw.decode("utf-8")
        summary = assess(text) if sys.argv[1:] else compare(text)
    except ValueError:
        sys.exit("Invalid or incomplete benchmark. Discard this run.")
    print(text, end="" if text.endswith("\n") else "\n")
    print(summary)
