# Runtime optimization A1: goroutine stacks released when idle (2026-12-01)

A1 (D-062) stops releasing a goroutine's 64 MiB stack slot with `madvise` at
every goroutine exit; each collection instead releases only the free slots
that no goroutine took during the whole cycle. This report measures A1
against both references. The original baseline (`../2026-12-01-gc`) is not
modified; everything here was measured again in one session.

## Trees and method

| Tree | What | Directory in `data/` |
|---|---|---|
| t0 | `4ef67d0`, the original reference, with the harness of `2a79c9e` added (as the baseline was run) | `t0-*` |
| t1 | `2a79c9e`, the committed baseline with the harness | `t1-*` |
| A1 | `2a79c9e` plus this change (runtime, tests, docs) | `ta-*` |

t0 and t1 have identical `internal/` trees, so t1/t0 shows only the
session's noise. Each tree was a local clone in a scratch directory, run by
`tools/benchcmp.sh` unchanged (CPU 6, seed 1, 15 rounds, 5 memory runs),
interleaved by step: pinned t1, A1, t0; memory t1, A1, t0; unpinned t1, A1,
t0 (`data/tools/run.sh`). Every executable reproduced gc's output on every
run. Ratios are of medians with 95% bootstrap intervals (2,000 resamples,
seed 1), with the same verdict rule as the baseline (`data/tools/analyze.py`;
its output is `data/*_analysis.txt`). gc's medians, measured in every
session, stayed within 1–2% (columns `gc ms` of the analyses).
Environment: as in the baseline (WSL2, Ryzen 7 7435HS, go1.26.1, GNU as/ld
2.42); `data/*/environment.txt`.

## Results

**c01_spawn (goroutine creation), pinned:**

| Size | t0 ms | t1 ms | A1 ms | A1/t1 (95%) | Aether system ms t1 → A1 | A1/gc (95%) |
|---|---|---|---|---|---|---|
| 10,000 | 16.2 | 16.5 | 7.1 | 0.43 (0.34–0.45) | 16 → 3 | 1.17 (1.08–1.23), slower |
| 100,000 | 124.4 | 124.5 | 33.9 | 0.27 (0.26–0.28) | 96 → 11 | 0.97 (0.93–0.98), inconclusive |
| 1,000,000 | 1209.2 | 1199.8 | 285.5 | 0.24 (0.23–0.24) | 910 → 60 | **0.89 (0.87–0.91), faster** |

Before A1, Aether/gc was 3.75 at 1,000,000. Unpinned (gc with 16 threads),
A1/gc is 1.00, 0.78, and **0.71** at the three sizes (before: 2.27, 2.82,
2.90; `data/c01_vs_gc.txt`). `madvise` calls in one run of c01 at its
default size (`strace -c`, untimed): 100,012 before, 12 after
(`data/madvise_counts.txt`). The 60 ms of system time left at 1,000,000 is
heap page release and refaults (40,116 minor faults, unchanged): optimization
B1's target.

**Everything else:** every other workload and size, pinned and unpinned, is
inconclusive against t1 and t0 (interval within the 0.98–1.02 rule, or
straddling it). The largest unpinned deviation, c05_sieve at 3,000 (A1/t1
1.10, interval 1.02–1.16), is noise: t1/t0, the same code, is 0.93 there;
pinned the same workload gives 0.96 (0.89–1.01); and c05's goroutines never
end, so A1 changes no system call of it (95 `madvise` calls in both).

**Memory:** peak RSS and minor faults are identical, or within a few KiB and
counts, for every workload in all three trees (`data/memory_analysis.txt`):
A1 keeps no extra memory on these workloads, whose goroutines stay in their
slot's top page.

## What this does not establish

- Workloads whose goroutines use deep stacks and are then reused shallowly
  every cycle keep those pages (D-062 Consequences); none of the 27 does. The
  bound is tested by `TestGoroutineStackRelease` (peak 98 MiB with the
  release, 194 MiB without, for 96 goroutines of 1 MiB each followed by
  96 MiB of heap), not benchmarked.
- One machine, under WSL2, where a system call costs more than on bare
  metal (0.89 µs measured for c01's `madvise`); the size of the gain
  elsewhere is not measured.
