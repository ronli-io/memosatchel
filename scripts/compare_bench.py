"""Check four complete synthetic bench runs before reporting paired timings."""
import re
import sys

MIX = {"recall": 9, "propose": 1, "hybrid": 1, "common": 3, "unique": 2, "miss": 3}
SCALE = {"ns": 1e-6, "µs": 1e-3, "ms": 1, "s": 1000}


def milliseconds(raw):
    match = re.fullmatch(r"([0-9]{1,10}(?:[.][0-9]{1,9})?)(ns|µs|ms|s)", raw)
    if not match or float(match[1]) <= 0:
        raise ValueError("invalid duration")
    return float(match[1]) * SCALE[match[2]]


def compare(text):
    lines = iter(text.splitlines())

    def row(pattern):
        match = re.fullmatch(pattern, next(lines, ""))
        if not match:
            raise ValueError("missing or invalid benchmark row")
        return match

    header = None
    timings = {}
    for build in ("baseline", "candidate", "candidate", "baseline"):
        row("trial=" + build)
        current = row(r"seed=20261231 os=linux arch=(amd64|arm64) cpus=[1-9][0-9]{0,4} go=go1[.][0-9]{1,3}[.][0-9]{1,3}")[0]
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
                        timings.setdefault((workers, op), []).append(times[0])
    if next(lines, None) is not None:
        raise ValueError("unexpected extra output")

    report = []
    for (workers, op), (a, b, c, d) in timings.items():
        before, after = (a + d) / 2, (b + c) / 2
        report.append(f"workers={workers} {op} baseline_ms={before:.6f} "
                      f"candidate_ms={after:.6f} change_pct={100 * (after / before - 1):+.2f}")
    return "\n".join(report)


if __name__ == "__main__":
    raw = sys.stdin.read(65537)
    try:
        if len(raw) > 65536:
            raise ValueError
        summary = compare(raw)
    except ValueError:
        sys.exit("Invalid or incomplete paired benchmark. Discard this run.")
    print(raw, end="")
    print(summary)
