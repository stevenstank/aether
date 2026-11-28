# Benchmarks

Benchmarks exist to decide which optimizations are worth their risk and to
catch regressions. They are not for comparisons that flatter Aether: its code is
much slower than gc's in general. This document has no numbers of its own; the
recorded measurements are under [`benchmarks/`](benchmarks/).

## Rules

- **Measure, don't assert.** No number is reported that was not measured, and
  every result records its environment: CPU, kernel, OS, Aether commit, Go
  version, binutils version, and virtualization (results under WSL2 are
  labeled as such).
- **Repeat.** Report the median and the spread of repeated runs, never a single
  run. Pin timing runs to one CPU (`taskset`) on an idle machine, with a
  discarded warm-up.
- **Code placement matters.** Placement alone moved some workloads by up to 57%
  (`benchmarks/2026-11-06-abi/`), so calling-convention changes are timed at
  eight code offsets and judged on the median of the per-offset medians.
- **Workloads are checked in** (`cmd/aether/testdata/bench*`) and never changed
  without being renamed. Each has a `.gcout` file with gc's output, and every
  measured executable must reproduce it exactly.
- **Regressions** beyond the measured noise must be explained. If the cause is
  not established, it is recorded as unresolved, with measurements and
  hypotheses kept apart (as for `b08_ackermann` in D-029).
- **Comparisons with gc** state both versions exactly, use the same programs,
  state equivalent settings (gc default against Aether's default, or
  `-gcflags=all='-N -l'` against `-O0`), and note that gc's binaries carry a
  full runtime, so size and start-up are not comparable.
- **An optimization is implemented only** when a measurement shows the cost it
  targets on a checked-in workload, and the same measurement shows its effect
  afterwards. A pass with no measurable effect is a candidate for removal, since
  every pass adds miscompilation risk.

Metrics are reported separately, never combined into one score: compile
latency per stage, compiler memory, executable size, run time, static and
dynamic instruction counts, register pressure, and scalability with program
size.

## The harness

The harness is test code in `cmd/aether` (`bench_*_test.go`). It uses the
compiler's own stages, so its variants are exactly what the build produces. It
does not change the compiler. The benchmark tests skip unless
`AETHER_BENCH_OUT` names an output directory; the normal suite only tests the
harness itself.

**Variants.** Each adds one step to the one before, so their differences
measure that step:

| Variant | What it is |
|---|---|
| `slot` | `aether build -O0`: every value in a cell |
| `ssa` | promoted to SSA, every value in a cell |
| `ra` | with registers (D-027), no selection |
| `isel` | with instruction selection (D-029), ABI-S0 |
| `abir1` | with ABI-R1 (D-031) |
| `two` | with register forms of arithmetic |
| `fold` | with constant folding |
| `dce` | with dead code elimination |
| `copy` | with coalescing: what `aether build` produces today |
| `gc`, `gcN` | `go build`, and with `-gcflags=all='-N -l'`, as reference points |

**Dynamic counts without hardware counters.** `bench_profile_test.go`
instruments a copy of each executable's assembly with a counter at the start of
every straight-line region and a probe of `%rsp` in every entry block. Region
counts times region contents give exact dynamic counts of instructions and
memory operands, by operand class and by the IR operation that emitted them.
The runtime's helpers are not counted.

**Register pressure** (`bench_pressure_test.go`) is SSA liveness, static and
weighted by measured block frequencies. **The model** (`writeModel`) estimates
what a register allocator would leave; it is an estimate, never reported as a
measurement. **The calling-convention model** (`bench_abi_test.go`) rewrites
the assembly into candidate conventions so they can be counted and timed
without changing the compiler.

**Commands**, from the repository root, with `OUT` an empty directory:

```
# gc variants, checked against the recorded outputs
AETHER_BENCH_OUT=$OUT go test -count=1 ./cmd/aether -run 'TestBenchOracle$' -v
# Aether variants, checked and profiled: summary, functions, pressure, ops, model .tsv
AETHER_BENCH_OUT=$OUT go test -count=1 -timeout 30m ./cmd/aether -run 'TestBenchMeasure$' -v
# static pressure of the S2 suite: suite_pressure.tsv
AETHER_BENCH_OUT=$OUT go test -count=1 ./cmd/aether -run 'TestBenchSuitePressure$'
# timing, after the two above: times.tsv and times_summary.tsv
AETHER_BENCH_OUT=$OUT AETHER_BENCH_RUNS=15 taskset -c 6 \
  go test -count=1 -timeout 30m ./cmd/aether -run 'TestBenchTime$' -v

# compile latency by stage: latency.tsv, latency_summary.tsv
AETHER_BENCH_OUT=$OUT AETHER_BENCH_RUNS=21 taskset -c 6 \
  go test -count=1 ./cmd/aether -run '^TestBenchLatency$' -v
# compiler memory (peak RSS of an aether build process, via GNU time) and scalability
AETHER_BENCH_OUT=$OUT AETHER_BENCH_RUNS=11 taskset -c 6 \
  go test -count=1 ./cmd/aether -run '^TestBenchMemory$' -v
AETHER_BENCH_OUT=$OUT AETHER_BENCH_RUNS=7 taskset -c 6 \
  go test -count=1 -timeout 60m ./cmd/aether -run '^TestBenchScale$' -v

# calling-convention model, after the gc variants
AETHER_BENCH_OUT=$OUT go test -count=1 -timeout 30m ./cmd/aether \
  -run '^(TestABICounts|TestABIAttribution|TestABIArity|TestABISuite)$' -v
AETHER_BENCH_OUT=$OUT AETHER_BENCH_RUNS=15 taskset -c 6 \
  go test -count=1 -timeout 60m ./cmd/aether -run '^TestABITime$' -v
# the same at eight code offsets: abi_layout.tsv, abi_layout_summary.tsv
AETHER_ABI_LAYOUT=1 AETHER_BENCH_OUT=$OUT AETHER_BENCH_RUNS=7 taskset -c 6 \
  go test -count=1 -timeout 60m ./cmd/aether -run '^TestABITime$' -v
```

`AETHER_ABI_VARIANTS` (comma-separated) limits `TestABITime` to the variants
named, plus `isel` as the baseline. Aggregates, heap, and slices have their own
workloads and tests (`TestBenchAgg`, `TestBenchHeap`, `TestBenchSlice`). Each
run writes `environment.txt` next to its results. Everything except the times is
byte-identical across runs at the same commit, and `TestBenchBaselineData`
checks the first two recorded data sets against the current harness.

## Recorded results

| Directory | What was measured | Used by |
|---|---|---|
| [2026-11-05-regalloc](benchmarks/2026-11-05-regalloc/REPORT.md) | baseline before register allocation: pressure, dynamic counts, the model | D-026 |
| [2026-11-06-ra0](benchmarks/2026-11-06-ra0/REPORT.md) | register allocation RA-0 | D-026, D-027 |
| [2026-11-06-isel](benchmarks/2026-11-06-isel/REPORT.md) | instruction selection | D-029 |
| [2026-11-06-abi](benchmarks/2026-11-06-abi/REPORT.md) | the calling-convention model and code placement | D-030 |
| [2026-11-07-abir1](benchmarks/2026-11-07-abir1/README.md) | ABI-R1 as implemented | D-031 |
| [2026-11-08-phase5](benchmarks/2026-11-08-phase5/README.md) | Phase 5 summary and compile latency | — |
| [2026-11-08-copy](benchmarks/2026-11-08-copy/README.md) | coalescing of register moves | — |
| [2026-11-08-memory](benchmarks/2026-11-08-memory/README.md) | compiler memory and scalability | — |
| [2026-11-14-aggregates](benchmarks/2026-11-14-aggregates/README.md) | arrays and structs | — |
| [2026-11-15-heap](benchmarks/2026-11-15-heap/README.md) | memory growth with the bump allocator | — |
| [2026-11-15-slices](benchmarks/2026-11-15-slices/README.md) | slices | — |

All were measured under WSL2. Later changes (D-058 to D-060) recorded their
measurements in their decision entries.
