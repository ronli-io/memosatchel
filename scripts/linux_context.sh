#!/bin/sh
# Report only fixed CPU labels and numeric counters. Never dump raw host files.
set -eu
proc=${1:-/proc}
cg=${2:-/sys/fs/cgroup}
set -- /dev/null
for file in "$proc/cpuinfo" "$proc/meminfo" "$cg/cpu.max" "$cg/cpu.stat"; do
  if [ -f "$file" ] && [ -r "$file" ]; then set -- "$@" "$file"; fi
done
LC_ALL=C awk '
function decimal(n) { return n ~ /^[0-9]+$/ && length(n) <= 20 }
BEGIN { cpu = mem = quota = period = count = delay = "unknown" }
FILENAME ~ /\/cpuinfo$/ && /^model name[[:space:]]*:/ {
  if (/AMD EPYC 7763 /) cpu = "amd-epyc-7763"
  else if (/AMD EPYC 9V74 /) cpu = "amd-epyc-9v74"
  else if (/AMD EPYC /) cpu = "amd-epyc"
  else if (/Xeon.* 8370C /) cpu = "intel-xeon-8370c"
  else if (/Xeon/) cpu = "intel-xeon"
}
FILENAME ~ /\/meminfo$/ && $1 == "MemTotal:" && NF == 3 && decimal($2) && $3 == "kB" {
  mem = sprintf("%.0f", int($2 / 1024))
}
FILENAME ~ /\/cpu[.]max$/ && NF == 2 && ($1 == "max" || decimal($1)) && decimal($2) && $2 > 0 {
  quota = $1
  period = $2
}
FILENAME ~ /\/cpu[.]stat$/ && NF == 2 && decimal($2) {
  if ($1 == "nr_throttled") count = $2
  if ($1 == "throttled_usec") delay = $2
}
END {
  printf "linux_context cpu_family=%s memory_mib=%s cpu_quota_us=%s cpu_period_us=%s nr_throttled=%s throttled_usec=%s\n", cpu, mem, quota, period, count, delay
}' "$@"
