#!/bin/sh
# Use only synthetic procfs and cgroup v2 files.
set -eu
d=$(mktemp -d)
trap 'rm -f "$d/cpuinfo" "$d/meminfo" "$d/cpu.max" "$d/cpu.stat"; rmdir "$d"' EXIT
check() {
  got=$(sh scripts/linux_context.sh "$d" "$d" 2>&1)
  expected="linux_context cpu_family=$1 memory_mib=$2 cpu_quota_us=$3 cpu_period_us=$4 nr_throttled=$5 throttled_usec=$6"
  if [ "$got" != "$expected" ]; then
    echo 'Unexpected Linux benchmark context' >&2
    exit 1
  fi
}

check unknown unknown unknown unknown unknown unknown
echo 'model name : AMD EPYC 7763 64-Core Processor' > "$d/cpuinfo"
echo 'MemTotal: 8388608 kB' > "$d/meminfo"
echo 'max 100000' > "$d/cpu.max"
printf 'usage_usec 42\nthrottled_usec 123456789012\nnr_throttled 0\nother private-canary\n' > "$d/cpu.stat"
check amd-epyc-7763 8192 max 100000 0 123456789012

echo 'model name : Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz' > "$d/cpuinfo"
echo '200000 100000' > "$d/cpu.max"
check intel-xeon-8370c 8192 200000 100000 0 123456789012

echo 'model name : private-canary' > "$d/cpuinfo"
echo 'MemTotal: 12private-canary kB' > "$d/meminfo"
echo 'max 100000 private-canary' > "$d/cpu.max"
printf 'nr_throttled -2\nthrottled_usec 1e7\n' > "$d/cpu.stat"
check unknown unknown unknown unknown unknown unknown
