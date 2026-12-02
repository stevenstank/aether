# B1 amended: kept pages released when the heap grows (2026-12-02)

B1 (D-063) kept free heap pages up to the next cycle's budget. On
g13_maps/2,000,000 that raised peak RSS 12.5% (131,868 → 148,352 KiB, the same
in every run). This report traces the cause, evaluates two adjustments, and
measures the adopted one, X: when the heap must grow and the last collection
kept free pages, every free page is first released (`.Lshed`, once per cycle;
D-063 amended). The earlier reports are not modified.

## Cause (`investigation/`)

A scratch build of the A1 and B1 runtimes (`tools/trace_patch.py`, never in the
repository) wrote the page table and `mincore` residency before and after every
collection, and every heap extension, to fd 3 (`g13_trace.txt`, decoded by
`tools/decode.py`). Both reproduced the benchmark (131,892 and 148,352 KiB).

- The extensions are identical in A1 and B1: the same 35, at the same pages.
  Retention changed no placement and blocked no allocation.
- At the peak (before the last collection), in-use pages had the same residency
  in both, 131,752 KiB. Free pages: 0 KiB resident in A1, 16,432 KiB in B1, the
  whole difference.
- The resident free pages before each collection equal those kept by the one
  before: no kept page was ever allocated.
- Why: the map's index arrays double. Each cycle's new arrays (503, 988, 1,898,
  3,454, then 5,277 and 4,097 pages) exceed the largest free run (108, 205,
  398, 781, 1,541 pages), so every one extends the heap.

The churn workloads B1 speeds up extend the heap only while warming up
(`extensions.txt`: none, or a few pages, in the second half of their cycles);
g13 and g09 extend throughout.

**A1's extra faults on g13** (85,849 against B1's 72,309): without the
program's third phase, word counting with string concatenation, the faults
are equal (67,648, 67,671, 67,671 for A1, B1, X; `phase3_faults.txt`). That
phase refills small pages from the lowest free pages after the last
collection: B1 kept them resident, A1 had released them. X releases on its
growths before that phase, so it lands between (76,416).

## Adjustments evaluated (`investigation/variants/`)

Against B1, memory step on all workloads, pinned step on 11 allocating ones:

- **E**, budget less the bytes the heap grew by in the last cycle: g13
  147,240 KiB, barely changed; about 1,000–7,000 more faults on every
  churn workload (m03/600,000 18,975 → 26,033). Rejected.
- **X**: g13 131,868 KiB (A1's); every other row's RSS and faults unchanged.
  Adopted on the owner's approval.

## Measurements of X

Five trees in one session, interleaved by step, `tools/benchcmp.sh` unchanged
(CPU 6, seed 1, 15 rounds, 5 memory runs; `data/tools/run.sh`, which expects the
clones in `../bench`): t0 `4ef67d0` with the harness, t1 `2a79c9e`, A1
`8acad16`, B1 `4680fad`, X = `4680fad` plus this change. Ratios of medians,
95% bootstrap intervals, the baseline's verdict rule (`data/tools/analyze.py`,
`data/*_analysis.txt`). Environment as before; `data/*/environment.txt`.

**Memory** (`data/memory_analysis.txt`, all 77 rows): X equals B1 in peak RSS
on 75 rows, and in minor faults within 1% on 66; the other nine differ by one
or two faults out of 18–34 in programs that do not allocate. The two rows
that differ are g13:

| Row | Peak RSS KiB A1 / B1 / X | Minor faults A1 / B1 / X |
|---|---|---|
| g13_maps/2,000,000 | 131,868 / 148,352 / **131,868** | 85,849 / 72,309 / 76,416 |
| g13_maps/100,000 | 7,232 / 7,168 / 7,232 | 3,015 / 2,746 / 3,030 |

B1's fault reductions stand under X: c01 at 1,000,000 40,116 → 2,218; m01/17
229,918 → 9,492; m02/10,000 101,548 → 17,010; g12/5,000,000 165,544 → 4,204;
c02, c04 at 1,000,000 about 31,000 and 38,800 → 1,054 and 1,058.

**`madvise` calls** (`data/madvise_counts.txt`, default sizes, three runs): X
equals B1 on c01, c02, c05, g09, g12, m01, m02, m03; g13 0 → 2 (A1: 2).

**Time.** Unpinned (c*, m*), every X/B1 ratio is inconclusive; X/A1 and X/t0
are faster wherever B1 was. Kernel time X equals B1 (c01 at 1,000,000: 8 ms
against A1's 72 and t1's 1,064; m01/17 28 against 476). Pinned, X/B1 leans
3–12% slower on a few rows, among them g15_matmul/400, which never reaches
`.Lshed`; the X run was slower overall (gc's own medians 1.3% higher than in
the B1 run, up to 10%). Those rows run alternately, B1 and X built from the
same source (`data/alternating_X_vs_B1.txt`, 21 pairs, CPU 6) give X/B1 0.978
to 1.012, every interval but m02's (1.001–1.019, within the rule) spanning 1.

Against gc (unpinned, X run): c01_spawn/1,000,000 0.59, c02/1,000,000 0.37,
c04/1,000,000 0.52, m02/10,000 1.15, m01/17 2.36. gc's unpinned run uses its
threads; the pinned A1 and B1 reports give the pinned ratios.

## What this does not establish

- A program that grows the heap with large objects while churning small ones
  gives up, in that cycle, the pages kept for it; none of the 27 workloads
  isolates that case.
- One machine, under WSL2.
