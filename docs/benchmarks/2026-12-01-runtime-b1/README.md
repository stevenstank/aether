# Runtime optimization B1: free heap pages kept up to the budget (2026-12-01)

B1 (D-063) stops releasing every free heap page at every collection: the
sweep keeps the lowest free pages, up to the new `.Lnextgc`, zeroing in place
those it freed, and releases only the pages beyond. This report measures B1
against the original reference, the benchmark baseline, and A1. The earlier
reports (`../2026-12-01-gc`, `../2026-12-01-runtime-a1`) are not modified;
everything here was measured again in one session.

## Trees and method

| Tree | What | Directory in `data/` |
|---|---|---|
| t0 | `4ef67d0`, the original reference, with the harness of `2a79c9e` added | `t0-*` |
| t1 | `2a79c9e`, the benchmark baseline | `t1-*` |
| A1 | `8acad16` (A1, D-062, committed as `517493a`) | `ta-*` |
| B1 | `8acad16` plus this change (runtime, tests, docs) | `tb-*` |

t0 and t1 have identical `internal/` trees, so t1/t0 shows the session's
noise. The trees were local clones in a scratch directory, run by
`tools/benchcmp.sh` unchanged (CPU 6, seed 1, 15 rounds, 5 memory runs),
interleaved by step: pinned t1, A1, B1, t0; memory; unpinned
(`data/tools/run.sh`, which expects the clones in `../bench`). Every
executable reproduced gc's output on every run. Ratios are of medians with 95%
bootstrap intervals (2,000 resamples, seed 1) and the baseline's verdict rule
(`data/tools/analyze.py`; output in `data/*_analysis.txt`). Environment as in
the baseline (WSL2, Ryzen 7 7435HS, go1.26.1, GNU as/ld 2.42);
`data/*/environment.txt`.

**Noise.** The pinned step was disturbed while t1 and A1 ran: t1/t0, the same
code, reaches 1.2–1.6 on several rows (g07, g11, c05, m03, g09), and gc's own
medians moved with it (g11_pointers/300000: 237, 381, 365, 248 ms in t0, t1,
A1, B1). So the pinned B1/A1 and B1/t1 ratios overstate some gains; B1/t0
(pinned) and the unpinned step, where t1/t0 stays within 0.98–1.04, are the
comparisons to trust, as are each tree's Aether/gc ratio, measured
interleaved within its own run, and the memory step, which is deterministic.

## Results

**Page faults and kernel time** (memory step, medians of 5; system ms from
the pinned step):

| Workload/size | Minor faults A1 → B1 (gc) | Aether system ms A1 → B1 |
|---|---|---|
| c01_spawn/1,000,000 | 40,116 → 2,218 (1,963) | 80 → 4 |
| c02_pingpong/1,000,000 | 31,277 → 1,054 (173) | 47 → 0 |
| c04_select/1,000,000 | 38,861 → 1,057 (177) | 68 → 0 |
| c05_sieve/3,000 | 74,585 → 4,213 (2,382) | 172 → 16 |
| g12_strings/5,000,000 | 165,544 → 4,204 (1,862) | 272 → 8 |
| m01_bintrees/17 | 229,918 → 9,492 (6,973) | 440 → 20 |
| m02_churn/10,000 | 101,548 → 17,010 (13,909) | 211 → 28 |
| m03_liveheap/600,000 | 57,675 → 18,975 (7,650) | 131 → 40 |

`madvise` calls (`strace -c`, untimed, default sizes, three runs:
`data/madvise_counts.txt`): m02 490 → 0, m01 104 → 2, g12 90 → 51, c02 5 → 1,
g13 2 → 0. c01 gave 12 in every A1 run and 1, 1, 853 under B1: the 853 are
A1's stack releases (`aether.gorelease`), whose count depends on where
collections fall in the schedule, not B1's heap releases.

**Time, B1/A1 unpinned** (95% interval; all "faster" by the rule):

| Workload/size | B1/A1 | B1/t0 | B1 ms |
|---|---|---|---|
| c01_spawn/1,000,000 | 0.773 (0.751–0.785) | 0.188 | 226.5 |
| c02_pingpong/1,000,000 | 0.670 (0.660–0.676) | 0.670 | 92.7 |
| c04_select/1,000,000 | 0.745 (0.734–0.757) | 0.751 | 168.1 |
| c05_sieve/3,000 | 0.887 (0.856–0.925) | 0.907 | 1016.2 |
| m01_bintrees/15 | 0.637 (0.619–0.652) | 0.627 | 131.2 |
| m01_bintrees/17 | 0.774 (0.761–0.783) | 0.792 | 1403.2 |
| m02_churn/10,000 | 0.675 (0.669–0.685) | 0.683 | 325.9 |
| m03_liveheap/600,000 | 0.935 (0.923–0.951) | 0.949 | 1319.2 |

The unpinned step runs only the c* and m* workloads. Pinned, the g*
workloads that allocate gain against t0: g12_strings 0.61 and 0.60 at
1,000,000 and 5,000,000; g09_slices, g13_maps, g14_sort and the rest are
inconclusive.

**Against gc** (Aether/gc in the B1 run, pinned, with the A1 run's ratio
for reference): c01_spawn/1,000,000 0.71 (0.69–0.73), was 1.01;
m02_churn/10,000 0.39, was 0.50; c02_pingpong/1,000,000 0.40, was 0.61;
c04_select/1,000,000 0.53, was 0.78; m01_bintrees/15 0.70, was 1.30. Still
slower than gc: m01_bintrees/17 1.43 (was 1.72), g12_strings/5,000,000 1.57
(was 2.64), m03_liveheap 3.0–4.4, and the compute workloads, which B1 does not
touch.

**Regressions.** No row is slower for B1 than A1 or t1, pinned or unpinned.
One row is slower than t0, g07_dispatch/100,000,000 pinned (1.24): t0 ran
757 ms against 936–964 for t1, A1 and B1, t1/t0 is 1.27 on identical code,
and g07 has 26 page faults in every tree: noise in t0's run, not B1.

**Memory.** Peak RSS is within 1% of A1's for 73 of the 77 rows;
m03_liveheap/50,000 is 2% lower. Higher: **g13_maps/2,000,000 131,868 → 148,352 KiB (+12.5%)**, the same
in all five runs; g13_maps/10,000 896 → 1,024 KiB; c05_sieve/1,000 +3%. The
likely cause for g13 (not verified): a growing map allocates each new index
array as a run larger than any of the free pages kept, so those pages stay
resident beside it instead of being released; this exceeds the plan's
expectation of no more than 10%.

## What this does not establish

- Pause time: Aether cannot report its collections' pauses. Zeroing kept
  pages costs about 73 ns per page (measured for the plan); its effect is
  inside the totals above.
- Workloads whose large allocations never fit the pages kept, like g13, pay
  up to the budget in extra resident memory; only g13 among the 27 shows it.
- One machine, under WSL2, where a fault costs about 1.9 µs; the gain
  elsewhere is not measured.
