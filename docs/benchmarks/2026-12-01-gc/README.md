# Aether against gc (2026-12-01)

The first comparison of the whole current compiler (all phases through 13)
with gc: run time, memory, collection, concurrency, executable size,
start-up, and compile time, on 27 checked-in workloads
(`cmd/aether/testdata/bench_cmp`) and the generated programs of
`scaleAxes`, followed by an analysis of where the differences come from and
an ordered list of the work that would close them. Every figure here was
measured; hypotheses are marked as such. The raw data is in `data/`.

**Convention.** A ratio is **Aether / gc**, of medians. **Above 1, Aether is
slower** (or larger); below 1, it is faster (or smaller).

## Environment

| | |
|---|---|
| Machine | AMD Ryzen 7 7435HS, 8 cores / 16 threads, 16 MiB L3 |
| Virtualization | **WSL2** (Hyper-V); kernel 6.18.58.1-microsoft-standard-WSL2; Ubuntu 24.04.4 |
| Memory | 11.8 GiB visible to WSL2, 3 GiB swap (none used by the runs) |
| Compilers | Aether at commit `4ef67d0` (no tracked file modified; only the harness, the workloads, and this report are new); go1.26.1 linux/amd64 |
| gc settings | `go build` defaults with `GOAMD64=v1` (Aether's baseline ISA: no FMA, so both round every float operation alike, D-032), `GOFLAGS=`, `GOGC` and `GOMAXPROCS` unset |
| Aether settings | `aether build` defaults (SSA, folding, DCE, RA-0, selection, ABI-R1, coalescing) |
| Tools | GNU as and ld 2.42; GNU time |
| Pinning | timed runs on CPU 6 (`taskset -c 6`), except the unpinned set |

`data/machine-*.txt` has the full `lscpu`, memory, load, and busiest
processes at the start (and end) of each step.

**Limits of this environment.**
- WSL2 exposes **no hardware performance counters** (no `perf`; it is not
  installed and would have no PMU to read), no CPU frequency governor
  (`scaling_governor` is absent), and no control over the host's boost or
  power policy. `hyperfine` and `valgrind` are not installed; nothing was
  installed. Times are wall clock and the kernel's user and system CPU time;
  instruction counts come from Aether's own instrumentation
  (`TestBenchCmpProfile`), which has no gc counterpart.
- Pinning to one virtual CPU does not pin a physical core: Hyper-V
  schedules the vCPU, and the sibling thread and other host work can
  interfere. The spread recorded with every result is the measure of this.
- User and system CPU times are accounted at the kernel tick (about 4 ms):
  they are used here only for runs of 100 ms or more.
- **Code placement** moved some workloads by up to 57% in earlier
  measurements (`../2026-11-06-abi`). This comparison times one layout per
  executable; differences under about 10% between the compilers should not
  be attributed to code generation without the layout test.
- The machine was otherwise idle (load 0.6–1.2, the measuring process
  included). The session that ran the benchmarks did only light work
  (reading files) during the timed runs.

## Method

`tools/benchcmp.sh OUT [CPU]` runs every step; `BENCHMARKS.md` describes the
harness. In short:

1. **Same programs.** Each workload is one source file built unchanged by
   both compilers. Its size is a package variable (`var size = N`) that the
   harness rewrites per size, so neither compiler can fold the work away;
   inputs come from fixed-seed generators in the program; every workload
   prints a checksum of its results.
2. **Correctness first.** `name.gcout` records gc's exit status, stdout, and
   stderr at every size. Every executable, from both compilers, must
   reproduce it **on every run**, timed or not; a mismatch fails the step.
   All 27 workloads at all 3 sizes passed this on every one of the 3,450
   pinned and 900 unpinned timed runs. `TestBenchCmpWorkloads`, in the normal test suite, builds
   each with Aether at its smallest size and checks it.
3. **No unsupported substitutes.** Every workload is inside Aether's subset;
   none needed changing for Aether. (No workload was marked unsupported.)
4. **Warm-up, then rounds.** One untimed verifying run per executable, then
   15 rounds; each round runs every executable once (start-up workloads 20
   times) in an order shuffled by a generator seeded with 1, so drift is
   spread over both compilers. Runs never overlap.
5. **Statistics.** Median, quartiles, range, and outliers (beyond 3 IQR of
   the quartiles: counted, never removed) per executable; per comparison
   the ratio of medians and its 95% bootstrap interval (2,000 resamples,
   fixed seed). **Verdict**: "slower" if the whole interval is above 1.02,
   "faster" if below 0.98, otherwise **inconclusive**.
6. **Raw data kept**: `runtime_raw.tsv` has every run (round, position,
   wall, user, and system ns); `compile_raw.tsv` every compile; 
   `memory_raw.tsv` every RSS run.

**Sizes.** Three per workload, about 10× apart, the largest chosen so that
gc takes 0.2–1 s. The smallest sizes run for a few milliseconds, where
start-up dominates (below); **the largest size is the steady-state
comparison**.

## Results

### Start-up and executable size

| | Aether | gc | aether/gc |
|---|---|---|---|
| Empty program, wall median (300 runs) | 0.232 ms (IQR 0.215–0.256) | 0.994 ms (0.960–1.060) | 0.23 |
| One `fmt.Println`, wall median | 0.349 ms | 1.110 ms | 0.31 |
| Empty program, peak RSS | 264 KiB | 1,532 KiB | 0.17 |
| Executable, workloads without imports | 27–32 KB | 1.82–1.84 MB | ≈ 0.016 |
| Executable, `fmt` program | 422 KB | 2.40 MB | 0.18 |
| Loadable bytes (no symbols), empty program | 18,301 | 1,192,985 | 0.015 |

gc's executables carry its whole runtime (scheduler threads, concurrent
collector, DWARF), so they are not comparable in kind: Aether's runtime is
about 3,300 lines of assembly (`internal/amd64/rt`). The 0.76 ms difference
in start-up is a fixed cost in every gc run, and it is why Aether "wins"
most smallest-size runs below: the 4–10 ms runs measure start-up as much
as code.

### Run time, single CPU (pinned)

The like-for-like comparison: Aether runs every goroutine on one thread
(D-048), and pinned to one CPU gc's `GOMAXPROCS` is 1 too.
`data/pinned/runtime_summary.tsv` has every executable's statistics.

| Workload | What it stresses | aether/gc at the three sizes (95% interval) | gc ms, largest | Aether ms, largest | Largest size |
|---|---|---|---|---|---|
| g01_intarith | integer `/`, `%` by run-time values, shifts | 0.77 (0.73–0.78); 0.96 (0.95–0.97); 1.00 (0.995–1.005) | 406.6 | 406.4 | **inconclusive** |
| g05_branch | unpredictable branches, `switch` | 0.73 (0.71–0.76); 0.95 (0.94–0.96); 0.98 (0.973–0.985) | 326.6 | 319.8 | **inconclusive** |
| g11_pointers | shuffled linked list, BST | 0.77; 1.05; 1.12 (1.07–1.18) | 242.9 | 270.9 | slower |
| g09_slices | sieve, `append`, `copy` | 1.05; 1.47; 1.21 (1.19–1.24) | 1030.7 | 1251.1 | slower |
| g14_sort | quicksort | 1.13; 1.39; 1.42 (1.41–1.43) | 333.1 | 473.6 | slower |
| g08_recursion | `fib`, tree recursion | 1.37; 1.72; 1.76 (1.75–1.77) | 232.7 | 409.0 | slower |
| g04_loops | tight nested loops, prefix sums | 1.50; 1.83; 1.81 (1.80–1.82) | 180.6 | 326.3 | slower |
| g06_calls | small direct and method calls | 1.19; 1.72; 1.82 (1.80–1.82) | 227.2 | 412.4 | slower |
| g13_maps | `map[int]int`, `map[string]int` | 0.71; 1.29; 1.83 (1.77–1.90) | 448.7 | 822.4 | slower |
| g12_strings | concatenation, comparison, conversion | 1.42; 2.49; 2.68 (2.65–2.73) | 225.6 | 604.6 | slower |
| g15_matmul | `float64` matrix product | 1.89; 2.91; 3.12 (3.08–3.19) | 287.4 | 895.4 | slower |
| g07_dispatch | interface methods, closure | 2.63; 3.13; 3.15 (3.12–3.17) | 296.5 | 933.5 | slower |
| g03_spectral | `float64` with calls | 2.59; 3.51; 3.66 (3.63–3.69) | 300.3 | 1098.1 | slower |
| g02_mandel | `float64` arithmetic | 2.83; 3.80; 3.99 (3.98–4.01) | 373.4 | 1491.3 | slower |
| g10_structs | struct values through calls | 8.91; 10.56; 10.76 (10.68–10.84) | 310.0 | 3336.5 | **slower, 10.8×** |
| m02_churn | short-lived objects, small live set | 0.64; 0.66; 0.58 (0.54–0.59) | 831.2 | 479.2 | **faster** |
| m01_bintrees | binary trees | 1.04; 1.15; 1.83 (1.80–1.87) | 1019.2 | 1865.8 | slower |
| m03_liveheap | large live pointer graph | 2.89; 4.84 (4.42–5.62); 3.31 (2.87–3.39) | 420.0 | 1391.0 | slower |
| c02_pingpong | unbuffered channel round trips | 0.48; 0.58; 0.60 (0.59–0.60) | 232.7 | 139.0 | **faster** |
| c04_select | `select` over 3 channels | 0.58; 0.72; 0.72 (0.71–0.73) | 309.8 | 224.1 | **faster** |
| c06_parallel | 8 CPU-bound goroutines | 0.74; 0.85; 0.86 (0.85–0.86) | 392.2 | 336.2 | **faster** |
| c03_buffered | buffered producer/consumer | 0.68; 0.89; 0.93 (0.91–0.94) | 277.0 | 257.7 | **faster** |
| c07_contend | 16 goroutines, channel as lock | 0.55; 0.94; 1.09 (1.08–1.11) | 69.3 | 75.8 | slower |
| c05_sieve | prime sieve, goroutine chain | 0.94; 1.12; 1.82 (1.72–1.90) | 651.2 | 1182.8 | slower |
| c01_spawn | goroutine creation | 2.73; 3.51; 3.75 (3.70–3.82) | 325.7 | 1222.1 | slower |

At the largest size: **5 faster** (4 concurrency, 1 allocation), **2
inconclusive**, **18 slower**. The geometric mean over the 15 single-threaded
`g*` workloads is 2.13 (range 0.98–10.76): a summary only, since the
workloads are not a sample of any population of programs. Outliers were
rare (at most 3 of 15 runs; 8–25 of 300 for start-up) and are kept. One result is noisy:
m03_liveheap at size 200,000 (interval 4.42–5.62), so its middle size should
not be read as a trend.

### Run time, all CPUs (unpinned)

gc with `GOMAXPROCS` = 16, against Aether, which still uses one thread
(`data/unpinned`). The wall ratio is what a user sees; the CPU ratio is the
work done.

| Workload | aether/gc wall at the three sizes | aether/gc CPU, largest | gc ms | Aether ms |
|---|---|---|---|---|
| c06_parallel | 1.84; 4.28; **4.99** | 0.71 | 68.2 | 340.2 |
| c05_sieve | 1.62; 4.22; **8.81** | 0.59 | 142.5 | 1255.9 |
| c01_spawn | 2.41; 3.01; 2.96 | 0.56 | 423.8 | 1255.4 |
| m01_bintrees | 1.13; 1.40; 2.80 | 1.22 | 697.0 | 1953.2 |
| m03_liveheap | 2.77; 5.25; 3.16 | 2.92 | 458.2 | 1447.8 |
| m02_churn | 0.67; 1.14; 1.47 | 0.53 | 342.0 | 502.9 |
| c03_buffered | 0.64; 0.79; 0.82 | 0.71 | 317.6 | 261.1 |
| c04_select | 0.59; 0.67; 0.68 | 0.53 | 340.2 | 232.3 |
| c02_pingpong | 0.45; 0.53; 0.53 | 0.44 | 265.2 | 140.6 |
| c07_contend | 0.26; 0.20; **0.21** | 0.17 | 391.9 | 80.7 |

With more CPUs, gc wins what parallelizes (c06 5×, c05 8.8×; its
concurrent collector also takes m01 and m02), and loses more where
goroutines only hand work to each other: gc's cross-thread wake-ups and
lock contention make c07 4.8× slower for gc than Aether's single thread,
which does the same work as plain function calls and switches.

### Memory and collection

Peak RSS (GNU time `%M`, median of 5 runs) and minor page faults at the
largest size (`data/memory/memory_summary.tsv`, with each min–max). Aether's
runs did not vary; gc's varied by up to 51% (m01_bintrees at 15).

| Workload | Aether KiB | gc KiB | aether/gc | Aether minor faults | gc minor faults |
|---|---|---|---|---|---|
| no-heap workloads (g01–g08, g10, c06, c07) | 264 | 1,532–1,660 | 0.16–0.17 | 18–45 | 172–197 |
| g09_slices | 208,512 | 289,020 | 0.72 | 63,408 | 72,103 |
| g12_strings | 4,224 | 6,784 | 0.62 | **165,544** | 1,964 |
| g13_maps | 131,868 | 43,020 | **3.07** | 85,849 | 10,680 |
| g14_sort | 39,040 | 40,956 | 0.95 | 9,795 | 10,067 |
| m01_bintrees | 23,888 | 20,344 | 1.17 | **229,918** | 6,391 |
| m02_churn | 12,360 | 21,592 | 0.57 | **101,548** | 12,776 |
| m03_liveheap | 70,600 | 26,384 | **2.68** | 57,675 | 7,646 |
| c01_spawn | 8,228 | 8,444 | 0.97 | **40,115** | 2,002 |
| c02, c03, c04 | 4,096–4,164 | 1,532–1,556 | 2.67 | 2,431–38,835 | 173–177 |
| c05_sieve | 16,680 | 9,984 | 1.67 | 74,585 | 2,385 |

**gc's collection** (`data/memory/gcstats.tsv`; each workload rebuilt
with a second file that prints `runtime.MemStats` after `main`, untimed): at
the largest sizes m01 allocates 471 MB in 29.4 M objects over 77
collections, with 716 µs of stop-the-world pauses in total (max 17.7 µs);
m02 487 MB, 77 collections, 646 µs; g12 604 MB, 197 collections, 966 µs.

**Aether's collection cannot be measured yet.** Its runtime reports no
count of collections, pauses, or bytes allocated, and adding one changes
the runtime, which this baseline did not do (roadmap item 8). What is
known from the design (D-046): Aether's collector is stop-the-world
mark-sweep, conservative and non-moving, paced like `GOGC=100` with a 4 MiB
minimum; **every collection is one pause**, while gc's pauses bracket a
concurrent mark. Pause times are therefore not comparable even once
measured; total collection time is.

### Compile time

Medians of 11 builds after a warm-up, pinned (`data/compile`). Aether's
`check` is loading through lowering (with any standard packages compiled
from GOROOT source); `emit` is promotion, passes, register allocation,
selection, and assembly text; `as` assembles the program and the eight
runtime files; `ld` links. gc's front and back end are its own `-bench`
figures; `compile` and `link` are its tools run directly with the standard
library's export data cached; `go build` is end to end with the main
package recompiled each time.

| Program | Aether check+emit ms | gc front+back ms | ratio | Aether as+ld ms | gc link ms | `aether build` ms | `go build` ms | ratio |
|---|---|---|---|---|---|---|---|---|
| workloads without imports (26) | 0.15–7.3 | 2.2–9.6 | 0.07–0.92 | 17.7–19.5 | 66.2–69.6 | 23.0–30.0 | 134.7–143.8 | 0.17–0.21 |
| s02_fmt (imports `fmt`) | **867.7** | 7.9 | **110** | 91.5 | 96.8 | **994.1** | 185.4 | **5.36** |
| scale_funcs_4096 (4,096 functions) | 225.8 | 1,096.9 | 0.21 | 65.7 | 86.2 | 302.7 | 1,280.8 | 0.24 |
| scale_nest_4096 (4,096 nested ifs) | 938.6 | 9,597.8 | 0.10 | 102.4 | 66.4 | 1,053.6 | 9,668.6 | 0.11 |
| scale_stmts_256 | 5.7 | 144.7 | 0.04 | 17.8 | 70.4 | 28.3 | 283.9 | 0.10 |
| scale_stmts_1024 | 17.4 | **52,695.8** | 0.0003 | 21.4 | 71.5 | 45.0 | 53,012.6 | 0.0008 |
| scale_stmts_4096 | 94.1 | **> 300,000** (killed) | — | 57.9 | — | 162.9 | — | — |

- **Aether's compiler proper is faster on every workload without imports**,
  by 1.1× to 14×, and on the generated programs except scale_nest_1024
  (1.12). This is not a like-for-like comparison of quality: gc inlines,
  analyzes escapes, and runs many more SSA passes; Aether runs two.
- **Aether's builds are dominated by GNU as**: 15–17 ms of the 23–30 ms,
  since every build reassembles the eight runtime files (`as` is 54–67% of
  `aether build`). gc's dominant cost is its link (66–70 ms) of its
  runtime.
- **Importing the standard library is Aether's worst case.** It compiles
  `fmt` and its dependencies from source on every build (550 ms check, 318
  ms emit); gc reads cached export data. End to end, 5.4× slower.
- **gc has a pathology on long straight-line code.** On `scale_stmts` (one
  function of n assignments in a chain), gc's back end took 0.14 s at 256,
  52.7 s at 1,024, and over 300 s at 4,096 (killed); single builds at other
  sizes gave 1.66 s at 512 and 400 s at 1,536. `go tool compile
  -d=ssa/all/time` attributes 98% of it to the generic `opt` pass (1.47 s of
  1.5 s at 512; 55.8 s at 1,024). Aether optimized the 1,024 program (it was
  promoted to SSA) in 17 ms. **Caveat**: functions over Aether's promotion
  limits (D-027) are not promoted, so at 4,096 statements, and for
  `scale_nest` at 1,024 and 4,096, Aether's speed partly comes from
  skipping optimization altogether.

## Why: the bottlenecks

Evidence: the run time and its user/system split (`runtime_raw.tsv`), page
faults, Aether's dynamic instruction counts by IR operation
(`data/profile/profile.tsv`, at the smallest sizes; runtime helpers not
counted), and the assembly Aether emits for the hot loops (`aether build
-work`). gc's assembly was not read; where gc's behavior is named (inlining,
strength reduction), it is gc's documented behavior, not a measurement.

**B1. Values do not survive calls in registers (D-026, D-030).** Every value
live across a call is in a frame cell, reloaded at each use. In
g10_structs's loop the pointer `b` is reloaded from `-32(%rbp)` before
every field access. Frame-cell memory operands number 16–36% of all executed
instructions on call-heavy and loop-heavy workloads (g06 28%, g08 28%, g09
36%, g10 17%, g12 26%). *Affects:* every workload with a call in a loop.

**B2. No inlining, and expensive calls.** The prologue (the stack-bound
check, `push %rbp`, frame set-up) is 40% of executed instructions in
g08_recursion, 21% in g06, 19% in g07, 33% in m01; a leaf like `sq` still
gets the full prologue. gc inlines small functions like `sq`, `addv`, and
`apply`. Interface calls on value receivers go through a wrapper that
copies the receiver and calls again (`main..i0.apply`): two calls per
dispatch. *Affects:* g03, g06, g07, g08, g10, m01, c01, c05 (1.8–10.8×).

**B3. Aggregates go through memory.** Struct arguments and results are
copied into stack temporaries and passed by address (`addv` builds its
result at `-24(%rbp)`, then copies it to the caller's area); nothing is
kept as scalars. With B1 and B2, this makes g10 10.8× slower; `ldm`/`stm`
are 42% of its instructions.

**B4. Floats live in general registers.** The allocator gives `float64`
values integer registers, so every float operation is `movq` to XMM, the
operation, `movq` back: `fmul` alone is 40% of g02's executed instructions;
float constants are rebuilt with `movabsq` inside the loop. *Affects:* g02,
g03, g15 (3.1–4.0×).

**B5. Comparisons, branches, and loop shape.** A comparison used by a
branch is materialized (`setl; movzbl; testq; jne`), branches to the next
block are emitted as `jcc` plus `jmp`, and loops are not rotated, so each
iteration runs both an exit test and a jump back. `branch` plus `jump` are
20–69% of executed instructions (g11 69%, g09 60%, g04 39%). *Affects:*
every loop.

**B6. Redundant checks and no strength reduction.** Bounds checks provable
from the loop condition stay (g04's `a[k]`, `a[k-1]` with `1 ≤ k < 1024`),
and each sits behind a `jae`+`jmp` pair; the same pointer is nil-checked at
every field access (g10, four checks per statement); `i%3` is an `idivq`,
where gc multiplies by a reciprocal. *Affects:* g04, g09, g14, g07.

**B7. The runtime returns memory to the kernel too eagerly.**
- Every goroutine exit calls `madvise(MADV_DONTNEED)` over the whole 64 MiB
  stack slot (`aether.goexit`, `rt/goroutine.s:164`). In c01_spawn at
  1,000,000 goroutines Aether's user time equals gc's (312 ms against
  317 ms), but it spends **904 ms in the kernel** against gc's 8 ms: the
  whole 3.75× is the system call.
- Every sweep releases every empty page (`.Lflush`, `rt/heap.s:674`), which
  the next allocations fault back: 230 k minor faults against gc's 6.4 k on
  m01, 166 k against 2 k on g12, and 16–40% of Aether's run time in the
  kernel on m01, m02, g12, g13, against 2–5% for gc.

**B8. The conservative collector scans everything.** m03_liveheap (a live
graph of 600,000 nodes) is 3.3× slower in user time, not system time
(1,283 ms against 408 ms user). *Hypothesis, not measured* (Aether reports
no collection statistics): every collection scans the whole live graph and
every word as a possible pointer, with no generational or concurrent work,
and the 4 MiB pacing minimum makes collections frequent at this live size.
g13_maps's 3.07× peak RSS is a separate, unexamined question (map layout or
fragmentation).

**Where Aether wins, and why.**
- **Start-up**: 0.23 ms against 0.99 ms; gc starts threads, its scheduler,
  and its collector.
- **Channel handoff on one thread** (c02, c03, c04, c06 pinned, c07
  unpinned): Aether's scheduler is generated code with no locks or atomics
  (one OS thread, D-048), and a blocked goroutine hands over directly. gc
  pays for locks and atomics even with `GOMAXPROCS=1`. *Hypothesis for the
  size of the gap; the mechanism is from the design.*
- **Allocation churn** (m02, pinned, 0.58): Aether's free-list allocation
  with a small live set beat gc's, even with the page-fault cost above; its
  user time was 304 ms against gc's 802 ms. *Not established why.*
- **Integer and branch code without calls** (g01, g05): parity. With no
  call in the loop, RA-0 keeps everything in registers and selection gives
  similar code.

## Optimization roadmap

Ordered by expected effect per unit of risk, from the measurements above.
The expected effects are estimates drawn from those measurements, not
measurements of the change. Each needs, per `BENCHMARKS.md`, the measurement that shows its effect
before and after, on these workloads.

| # | Work | Evidence | Expected effect | Complexity | Correctness risk |
|---|---|---|---|---|---|
| 1 | **Stop `madvise` per goroutine exit**: keep freed stack slots populated up to a bound, release in bulk | B7: c01 904 ms of 1,222 in the kernel | c01 3.75× → about 1× (user time is equal already) | small: `rt/goroutine.s` | low; the collector's stack scan is unaffected |
| 2 | **Hysteresis in the sweep's page release**: keep a reserve of free pages; release only beyond it, or only pages idle for a cycle | B7: 8–84× gc's page faults on the allocating workloads; 16–40% system time on m01, m02, g12, g13 | the system-time share of m01, m02, g12, g13 (up to 40%) | small–medium: `rt/heap.s` (zeroing on reuse instead of relying on fresh pages) | medium: "free pages are zero" is an invariant the allocator relies on; `FuzzGC` and `TestGCStress` cover it |
| 3 | **Floats in XMM registers** in the allocator | B4: `fmul` 40% of g02 | g02, g03, g15 3–4× → perhaps 1.5–2× (*estimate*) | medium: a second register class in `regalloc.go` | medium; the float differential tests and FMA rule (D-032) apply |
| 4 | **Branch and loop code**: branch on flags without materializing, fall through to the next block, rotate loops | B5: branch+jump 20–60% of instructions | every loop; size unknown until measured, and code placement can mask it (test at eight offsets) | medium: `internal/amd64` | low–medium |
| 5 | **Callee-saved registers across calls** (revisit D-026/D-030 "no value in a register across a call") | B1: cell traffic 16–36% | g06, g08, g10, g12, m01 | large: ABI, allocator, and the collector's roots (D-046 relies on it: the collector would have to scan saved registers in every frame) | **high**: needs a new decision |
| 6 | **Inlining of small leaf functions**, and direct method wrappers | B2: prologue up to 40% | g06, g07, g08, g10, g03 | large: an IR pass, panics and positions, recursion limits | medium–high |
| 7 | **Aggregates as scalars** (scalar replacement of small structs; results in registers) | B3: g10 10.8× | g10, and any code passing small structs | large | medium |
| 8 | **Collector statistics** (`AETHER_GCTRACE`: collections, pauses, bytes): measurement, not optimization | B8 cannot be tested without it | none; it makes B8 and item 2 measurable | small: `rt/heap.s`, a runtime-interface decision | low |
| 9 | **Bounds- and nil-check elimination; division by constants** | B6 | g04, g09, g14, g07 | medium: needs a range analysis that is proven correct | medium: a wrong elimination is a missed panic |
| 10 | **Compile speed: preassembled runtime objects**, and caching compiled standard packages | `as` 54–67% of `aether build`; `fmt` 868 ms per build | builds 23–30 ms → perhaps 10 ms; `fmt` programs 5.4× → near gc | medium; D-008 revisit trigger is already met | low; reproducibility (M1 P3, P6) must still hold |

**Outcome** (added at the project's closure, 2026-12-04; the table above is
unchanged). Phases 14 to 16 carried out part of this roadmap; each decision
entry has the measurements:

| # | Outcome |
|---|---|
| 1 | Done, Phase 14 (A1, D-062): freed stack slots keep their pages and are released after a collection cycle in which they stayed free; measured in [2026-12-01-runtime-a1](../2026-12-01-runtime-a1/README.md) |
| 2 | Done, Phase 14 (B1 with X, D-063); measured in [2026-12-01-runtime-b1](../2026-12-01-runtime-b1/README.md) and [2026-12-02-runtime-b1x](../2026-12-02-runtime-b1x/README.md) |
| 3 | Done for `float64`, Phase 15 (D-065); `float32` stays in general registers |
| 4 | Not done |
| 5 | Not done. Phase 15 split values live across calls instead (D-064), which keeps them in registers between calls; callee-saved registers were considered there and not chosen |
| 6 | Done for small direct calls, Phase 16 (D-066) |
| 7 | In part, Phase 16 (D-067): frame memory objects reached only at constant offsets become SSA values; results in registers not done |
| 8 | Not done |
| 9 | In part, Phase 16 (D-068): redundant nil checks; bounds checks and division by constants not done |
| 10 | Not done |

Not recommended now: anything aimed at concurrency throughput (Aether
already wins on one thread; multithreading is a new execution model, D-048),
and any change for the `scale_stmts` gc pathology, which is gc's.

## What this does not establish

- No result says how fast Aether is "in general": 27 small workloads on one
  machine under WSL2.
- Causes are attributed from Aether's instruction counts, kernel time, page
  faults, and its assembly; without hardware counters, cache misses, branch
  mispredictions, and gc's dynamic counts are unknown.
- gc's own optimizations were not inspected in its assembly.
- Aether's collector costs (B8) are hypotheses until item 8 exists.
- One code layout per executable (see Environment).

## Reproducing

From the repository root, at this commit, with `OUT` a new directory:

```
go test -count=1 ./cmd/aether -run '^TestBenchCmpWorkloads$'   # normal suite
tools/benchcmp.sh OUT 6                                        # everything: about 1.5 h
AETHER_BENCH_OUT=OUT/profile taskset -c 6 \
  go test -count=1 ./cmd/aether -run '^TestBenchCmpProfile$'
```

The data here came from four invocations, because the first stopped twice
on harness faults that were then fixed (a workload without a newline after
`func main() {` in the gc statistics wrapper; a compile step with no time
limit, which gc's `scale_stmts_4096` exceeded): runtime steps from the first
(`machine-runtime.txt`), binary from the second, compile from the third,
memory from the fourth, each recorded in its `machine-*.txt`. No result of a
completed step was discarded. The gc `opt`-pass figures came from a single
command per size, not from the harness:
`go tool compile -p main -importcfg CFG -d=ssa/all/time FILE`.
