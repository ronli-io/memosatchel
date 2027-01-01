"""Synthetic budget and comparison checks. No runner logs or vault data needed."""
import subprocess
import sys
import unittest
from contextlib import redirect_stderr, redirect_stdout
from io import StringIO
from pathlib import Path

from compare_bench import assess, compare


def fixture():
    lines = []
    for build in ("baseline", "candidate", "candidate", "baseline"):
        lines.append(f"trial={build}")
        lines.append("seed=20261231 os=linux arch=amd64 cpus=4 go=go1.26.12")
        for workers in (1, 8):
            lines.append(f"concurrency={workers} setup=1.25s")
            lines.extend(f"cold_{client}=5ms" for client in "ABCDE")
            for phase, size in (("warmup", 500), ("measured", 10000)):
                for op, tenths in (("recall", 9), ("propose", 1), ("hybrid", 1),
                                   ("common", 3), ("unique", 2), ("miss", 3)):
                    median = "800µs" if build == "candidate" else "1ms"
                    if op == "miss":
                        median = "950ns"
                    lines.append(f"{phase} {op} calls={size * tenths // 10} errors=0 "
                                 f"p50={median} p95=2.5ms p99=3ms")
    return "\n".join(lines) + "\n"


def single_trial():
    return fixture().split("trial=candidate\n", 1)[0].removeprefix("trial=baseline\n")


class TestAssessBench(unittest.TestCase):
    met = "recall_p50=met recall_p95=met recall_p99=met propose_p95=met"

    def test_recorded_mac_trial(self):
        reports = Path(__file__).resolve().parents[1] / "docs" / "benchmarks"
        raw = (reports / "macos-single-9b212ed.txt").read_text(encoding="utf-8")
        self.assertEqual(assess(raw), f"workers=1 {self.met}\nworkers=8 {self.met}")

    def test_single_cli(self):
        command = [sys.executable, str(Path(__file__).with_name("compare_bench.py")), "--single"]
        data = single_trial().replace("5ms\n", "5000µs\n", 1).encode("utf-8")
        result = subprocess.run(command, input=data.rstrip(b"\n"), capture_output=True, check=True)
        self.assertEqual(result.stdout, data + assess(data.decode("utf-8")).encode("ascii") + b"\n")
        self.assertEqual(result.stderr, b"")
        cases = {
            "oversized": data + b"x" * 65537,
            "invalid utf8": data + b"synthetic-private-marker\xff",
            "carriage return": data.replace(b"\n", b"\r\n", 1),
            "vertical tab": data.replace(b"\n", b"\v", 1),
            "escape": data + b"\x1b[2J",
        }
        for name, invalid in cases.items():
            with self.subTest(case=name):
                result = subprocess.run(command, input=invalid, capture_output=True)
                self.assertNotEqual(result.returncode, 0)
                self.assertEqual(result.stdout, b"")
                self.assertEqual(result.stderr, b"Invalid or incomplete benchmark. Discard this run.\n")

    def test_inclusive_limits_and_hosts(self):
        data = single_trial().replace("recall calls=9000 errors=0 p50=1ms p95=2.5ms p99=3ms",
                                      "recall calls=9000 errors=0 p50=10ms p95=30ms p99=80ms")
        data = data.replace("propose calls=1000 errors=0 p50=1ms p95=2.5ms p99=3ms",
                            "propose calls=1000 errors=0 p50=1ms p95=50ms p99=100ms")
        for system in ("linux", "darwin"):
            for arch in ("amd64", "arm64"):
                with self.subTest(system=system, arch=arch):
                    raw = data.replace("linux", system).replace("amd64", arch)
                    self.assertEqual(assess(raw), f"workers=1 {self.met}\nworkers=8 {self.met}")

    def test_independent_measured_budgets(self):
        first, second = single_trial().split("concurrency=8")
        timings = "p50=1ms p95=2.5ms p99=3ms"
        cases = (
            ("recall_p50", "measured recall calls=9000", "p50=10.000001ms p95=20ms p99=30ms"),
            ("recall_p95", "measured recall calls=9000", "p50=1ms p95=30.000001ms p99=40ms"),
            ("recall_p99", "measured recall calls=9000", "p50=1ms p95=2ms p99=80.000001ms"),
            ("propose_p95", "measured propose calls=1000", "p50=1ms p95=50.000001ms p99=60ms"),
        )
        for metric, row, slow in cases:
            with self.subTest(metric=metric):
                prefix = row + " errors=0 "
                changed = second.replace(prefix + timings, prefix + slow)
                over = self.met.replace(metric + "=met", metric + "=over")
                self.assertEqual(assess(first + "concurrency=8" + changed),
                                 f"workers=1 {self.met}\nworkers=8 {over}")
        # Neither warmups nor individual query classes set the aggregate budget.
        slow = "p50=100ms p95=150ms p99=200ms"
        data = single_trial().replace(timings, slow, 1).replace(
            "measured common calls=3000 errors=0 " + timings,
            "measured common calls=3000 errors=0 " + slow)
        self.assertEqual(assess(data), f"workers=1 {self.met}\nworkers=8 {self.met}")

    def test_reject_invalid_evidence_without_echo(self):
        data = single_trial()
        canary = "synthetic-private-marker"
        cases = (
            "", fixture(), data + data, data + canary, data.replace("linux", canary),
            data.split("concurrency=8")[0], data.replace("cold_E=5ms\n", "", 1),
            data.replace("errors=0", "errors=1", 1),
            data.replace("calls=3000 errors=0", "calls=3000 errors=1"),
            data.replace("calls=9000", "calls=8999"), data.replace("p99=3ms", "p99=2ms"),
            data.replace("cpus=4", "cpus=0"), data.replace("amd64", "unknown"),
        )
        for index, invalid in enumerate(cases):
            with self.subTest(case=index):
                output = StringIO()
                with redirect_stdout(output), redirect_stderr(output):
                    with self.assertRaises(ValueError) as failure:
                        assess(invalid)
                self.assertNotIn(canary, str(failure.exception))
                self.assertEqual(output.getvalue(), "")


class TestCompareBench(unittest.TestCase):
    def test_complete(self):
        summary = compare(fixture())
        self.assertIn("recall", summary)
        self.assertIn("common", summary)
        self.assertIn("workers=8 common baseline_ms=1.000000 candidate_ms=0.800000 change_pct=-20.00", summary)
        self.assertIn("workers=1 miss baseline_ms=0.000950 candidate_ms=0.000950 change_pct=+0.00", summary)

    def test_both_trials_contribute(self):
        prefix = "measured recall calls=9000 errors=0 p50="
        data = fixture().replace(prefix + "1ms", prefix + "2ms", 1)
        data = data.replace(prefix + "800µs", prefix + "1.6ms", 1)
        self.assertIn("workers=1 recall baseline_ms=1.500000 candidate_ms=1.200000 change_pct=-20.00",
                      compare(data))

    def test_recorded_linux_trials(self):
        reports = Path(__file__).resolve().parents[1] / "docs" / "benchmarks"
        for job, change in (("push", "-19.41"), ("pr", "-21.65")):
            with self.subTest(job=job):
                raw = (reports / f"linux-paired-{job}.txt").read_text(encoding="utf-8")
                rows = compare(raw).splitlines()
                recall = next(row for row in rows if row.startswith("workers=8 recall "))
                self.assertTrue(recall.endswith("change_pct=" + change))

    def test_reject_invalid_trials(self):
        data = fixture()
        cases = (
            ("order", "trial=candidate", "trial=baseline"),
            ("seed", "seed=20261231", "seed=20261230"),
            ("cpu", "cpus=4", "cpus=8"),
            ("architecture", "arch=amd64", "arch=arm64"),
            ("toolchain", "go1.26.12", "go1.26.11"),
            ("workers", "concurrency=8", "concurrency=1"),
            ("cold start", "cold_E=5ms\n", ""),
            ("duplicate", "cold_A=5ms", "cold_A=5ms\ncold_A=5ms"),
            ("warmup count", "calls=450", "calls=449"),
            ("measured count", "calls=3000", "calls=2999"),
            ("warmup failure", "errors=0", "errors=1"),
            ("measured failure", "calls=2000 errors=0", "calls=2000 errors=1"),
            ("wrong class", "measured miss", "measured common"),
            ("invalid unit", "p50=800µs", "p50=800hours"),
            ("negative", "p95=2.5ms", "p95=-2.5ms"),
            ("nonfinite", "setup=1.25s", "setup=NaNs"),
            ("percentile order", "p99=3ms", "p99=2ms"),
        )
        for name, before, after in cases:
            with self.subTest(case=name):
                self.assertIn(before, data)
                with self.assertRaises(ValueError):
                    compare(data.replace(before, after, 1))

    def test_incomplete_or_unexpected_input(self):
        data = fixture()
        canary = "synthetic-private-marker"
        for invalid in ("", data.rsplit("\n", 2)[0], data + data,
                        data + canary + "\n", data.replace("5ms", canary, 1)):
            output = StringIO()
            with redirect_stdout(output), redirect_stderr(output):
                with self.assertRaises(ValueError) as failure:
                    compare(invalid)
            self.assertNotIn(canary, str(failure.exception))
            self.assertNotIn(canary, output.getvalue())


if __name__ == "__main__":
    unittest.main()
