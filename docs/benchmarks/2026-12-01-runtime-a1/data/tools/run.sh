#!/bin/sh
# Runs the comparison steps for the three trees, interleaved by step.
B=$(dirname "$0")
OUT=$B/out
mkdir -p $OUT
for step in pinned memory unpinned; do
	for t in t1 ta t0; do
		echo "$(date -u +%H:%M:%S) $step $t"
		(cd $B/$t && AETHER_BENCH_STEPS=$step tools/benchcmp.sh $OUT/$t-$step 6) || echo "FAILED $step $t (status $?)"
	done
done
echo "$(date -u +%H:%M:%S) done"
