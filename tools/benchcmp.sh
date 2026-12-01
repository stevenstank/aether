#!/bin/sh
# Usage: tools/benchcmp.sh OUT [CPU]
#
# Runs the comparison with gc (BENCHMARKS.md, "Comparison with gc") into
# OUT, which must not exist or be empty. Nothing is deleted: every run gets
# its own OUT. Steps, in order, each into its own subdirectory:
#
#   oracle    gc's outputs at every size against the recorded .gcout files
#   pinned    run time, every workload, pinned to CPU (default 6)
#   unpinned  run time of the concurrency and allocation workloads, with
#             every CPU available, so gc can use its threads
#   memory    peak RSS (pinned) and gc's allocation and collection counts
#   binary    executable sizes
#   compile   compile time by stage, both compilers (pinned)
#
# AETHER_BENCH_STEPS, a space-separated list of steps, runs only those.
# AETHER_BENCH_RUNS (default 15; 11 for compile, 5 for memory) and
# AETHER_BENCH_SEED (default 1) are passed on. The complete output of each
# step is kept in OUT/STEP/log.txt, and OUT/environment.txt describes the
# machine. The script stops at the first failing step and exits with its
# status.
set -u
if [ $# -lt 1 ] || [ $# -gt 2 ]; then
	echo "usage: tools/benchcmp.sh OUT [CPU]" >&2
	exit 2
fi
out=$1 cpu=${2:-6}
if [ -e "$out" ] && [ -n "$(ls -A "$out")" ]; then
	echo "benchcmp: $out exists and is not empty" >&2
	exit 2
fi
mkdir -p "$out" || exit 2
out=$(cd "$out" && pwd) || exit 2
cd "$(dirname "$0")/.." || exit 2
runs=${AETHER_BENCH_RUNS:-15}
export AETHER_BENCH_SEED=${AETHER_BENCH_SEED:-1}

{
	echo "date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
	echo "aether commit: $(git rev-parse HEAD) ($(git status --porcelain | wc -l) paths modified or untracked)"
	echo "pinned CPU: $cpu; runs: $runs; seed: $AETHER_BENCH_SEED; steps: ${AETHER_BENCH_STEPS:-all}"
	echo "kernel: $(uname -srvm)"
	grep -E '^(PRETTY_NAME|VERSION_ID)=' /etc/os-release
	echo "WSL: $(grep -qi microsoft /proc/sys/kernel/osrelease && echo yes || echo no)"
	echo "go: $(go version)"
	go env GOOS GOARCH GOAMD64 GOFLAGS GOGC GOMAXPROCS GODEBUG CGO_ENABLED | paste -sd' ' -
	echo "as: $(as --version | head -n 1)"
	echo "ld: $(ld --version | head -n 1)"
	echo "frequency scaling: $(cat /sys/devices/system/cpu/cpu0/cpufreq/scaling_governor 2>/dev/null || echo 'not exposed')"
	echo "load average: $(cat /proc/loadavg)"
	echo "--- lscpu"
	lscpu
	echo "--- free -m"
	free -m
	echo "--- busiest processes"
	ps -eo pcpu,pmem,comm --sort=-pcpu | head -n 8
} >"$out/environment.txt" 2>&1

steps=${AETHER_BENCH_STEPS:-oracle pinned unpinned memory binary compile}
step() {
	name=$1
	shift
	case " $steps " in *" $name "*) ;; *) return ;; esac
	mkdir -p "$out/$name" || exit 2
	echo "benchcmp: $name"
	env AETHER_BENCH_OUT="$out/$name" "$@" >"$out/$name/log.txt" 2>&1
	status=$?
	tail -n 3 "$out/$name/log.txt"
	if [ $status -ne 0 ]; then
		echo "benchcmp: $name failed with status $status; see $out/$name/log.txt" >&2
		exit $status
	fi
}

t='go test -count=1 -timeout 300m ./cmd/aether -v -run'
step oracle $t '^TestBenchCmpGcout$'
step pinned env AETHER_BENCH_RUNS="$runs" taskset -c "$cpu" $t '^TestBenchCmpRuntime$'
step unpinned env AETHER_BENCH_RUNS="$runs" AETHER_BENCH_FILTER=concurrency,alloc $t '^TestBenchCmpRuntime$'
step memory env AETHER_BENCH_RUNS=5 taskset -c "$cpu" $t '^TestBenchCmpMemory$'
step binary $t '^TestBenchCmpBinary$'
step compile env AETHER_BENCH_RUNS=11 taskset -c "$cpu" $t '^TestBenchCmpCompile$'
echo "load average after: $(cat /proc/loadavg)" >>"$out/environment.txt"
echo "benchcmp: done; results in $out"
