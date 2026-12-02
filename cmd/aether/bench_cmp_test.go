package main

// The comparison with gc (BENCHMARKS.md, "Comparison with gc"). The
// workloads are testdata/bench_cmp/*.go. Each starts with a header
//
//	// bench: category=C sizes=S1,S2,S3
//
// and, if it has sizes, one line "var size = N", which the harness rewrites
// to each size: a package variable, so neither compiler can fold the work
// away. name.gcout records gc's output at every size (cmpRecord), and every
// executable measured must reproduce it exactly, on every run.
//
// TestBenchCmpWorkloads, in the normal suite, checks the workloads and
// their outputs at the smallest size. The others run only when
// AETHER_BENCH_OUT is set:
//
//	TestBenchCmpGcout    gc's outputs against name.gcout (-update rewrites them)
//	TestBenchCmpRuntime  run time, interleaved in a seeded random order
//	TestBenchCmpMemory   peak RSS, and gc's allocation and collection counts
//	TestBenchCmpBinary   executable sizes
//	TestBenchCmpCompile  compile time by stage, both compilers (bench_cmp_compile_test.go)
//
// AETHER_BENCH_FILTER, a comma-separated list of categories or workload
// names, limits them; AETHER_BENCH_SEED (default 1) seeds the order.
// tools/benchcmp.sh runs them all as BENCHMARKS.md describes.

import (
	"bytes"
	"debug/elf"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// cmpWorkload is one workload of testdata/bench_cmp.
type cmpWorkload struct {
	name, category string
	sizes          []int // none for a workload without a size
	src            []byte
}

var (
	cmpHeader  = regexp.MustCompile(`(?m)^// bench: category=([a-z]+)(?: sizes=([0-9,]+))?$`)
	cmpSizeVar = regexp.MustCompile(`(?m)^var size = [0-9]+$`)
)

// cmpWorkloads returns the workloads in name order, limited by
// AETHER_BENCH_FILTER.
func cmpWorkloads(t *testing.T) []cmpWorkload {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("testdata", "bench_cmp", "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no workloads in testdata/bench_cmp: %v", err)
	}
	slices.Sort(files)
	filter := strings.Split(os.Getenv("AETHER_BENCH_FILTER"), ",")
	var ws []cmpWorkload
	for _, path := range files {
		w := cmpWorkload{name: strings.TrimSuffix(filepath.Base(path), ".go")}
		if w.src, err = os.ReadFile(path); err != nil {
			t.Fatal(err)
		}
		m := cmpHeader.FindSubmatch(w.src)
		if m == nil {
			t.Fatalf("%s: no // bench: header", path)
		}
		w.category = string(m[1])
		for _, s := range strings.Split(string(m[2]), ",") {
			if s == "" {
				continue
			}
			n, err := strconv.Atoi(s)
			if err != nil || n <= 0 {
				t.Fatalf("%s: bad size %q", path, s)
			}
			w.sizes = append(w.sizes, n)
		}
		if got, want := len(cmpSizeVar.FindAll(w.src, -1)), min(len(w.sizes), 1); got != want {
			t.Fatalf("%s: %d \"var size = N\" lines, want %d", path, got, want)
		}
		if filter[0] == "" || slices.Contains(filter, w.category) || slices.Contains(filter, w.name) {
			ws = append(ws, w)
		}
	}
	return ws
}

// sizesOrNone returns the workload's sizes, or 0 alone for none.
func (w cmpWorkload) sizesOrNone() []int {
	if len(w.sizes) == 0 {
		return []int{0}
	}
	return w.sizes
}

// at returns the program with its size set to n (0: unchanged).
func (w cmpWorkload) at(n int) []byte {
	if n == 0 {
		return w.src
	}
	return cmpSizeVar.ReplaceAll(w.src, []byte("var size = "+strconv.Itoa(n)))
}

// cmpID names a workload at a size: g01_intarith/1000, or s01_empty.
func cmpID(name string, n int) string {
	if n == 0 {
		return name
	}
	return name + "/" + strconv.Itoa(n)
}

// cmpRecord formats what a run did at size n, as name.gcout holds it: the
// exit status, then stdout and stderr, each with its length.
func cmpRecord(n int, r result) string {
	return fmt.Sprintf("== size %d\nexit %d\nstdout %d\n%s\nstderr %d\n%s\n", n, r.exit, len(r.stdout), r.stdout, len(r.stderr), r.stderr)
}

// cmpGcout returns the records of name.gcout by size.
func cmpGcout(t *testing.T, name string) map[int]result {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "bench_cmp", name+".gcout"))
	if err != nil {
		t.Fatalf("%v (go test -run TestBenchCmpGcout -update writes it)", err)
	}
	s := string(data)
	recs := map[int]result{}
	for s != "" {
		var n, exit, lo, le int
		if _, err := fmt.Sscanf(s, "== size %d\nexit %d\nstdout %d\n", &n, &exit, &lo); err != nil {
			t.Fatalf("%s.gcout: %v", name, err)
		}
		s = s[strings.Index(s, "stdout ")+len(fmt.Sprintf("stdout %d\n", lo)):]
		r := result{exit: exit, stdout: s[:lo]}
		s = s[lo+1:]
		if _, err := fmt.Sscanf(s, "stderr %d\n", &le); err != nil {
			t.Fatalf("%s.gcout: %v", name, err)
		}
		s = s[len(fmt.Sprintf("stderr %d\n", le)):]
		r.stderr = s[:le]
		s = s[le+1:]
		recs[n] = r
	}
	return recs
}

// TestBenchCmpWorkloads checks, in the normal suite, every workload's
// header and gc output, and that aether build reproduces it at the
// smallest size.
func TestBenchCmpWorkloads(t *testing.T) {
	requireTools(t)
	for _, w := range cmpWorkloads(t) {
		t.Run(w.name, func(t *testing.T) {
			t.Parallel()
			want := cmpGcout(t, w.name)
			if len(want) != len(w.sizesOrNone()) {
				t.Fatalf("%s.gcout has %d records for %d sizes", w.name, len(want), len(w.sizesOrNone()))
			}
			n := w.sizesOrNone()[0]
			exe := filepath.Join(t.TempDir(), "out")
			cmpAetherBuild(t, w.name, w.at(n), exe)
			if got := runExe(t, exe); got != want[n] {
				t.Errorf("at size %d:\n%s", n, diffResults(got, want[n]))
			}
		})
	}
}

// cmpAetherBuild builds src with aether build, in process.
func cmpAetherBuild(t *testing.T, name string, src []byte, exe string) {
	t.Helper()
	ds, err := build([]source{{name + ".go", src}}, buildOptions{out: exe}, io.Discard)
	if len(ds) > 0 || err != nil {
		t.Fatalf("%s: aether build: %v %v", name, ds, err)
	}
}

// cmpExe is one executable measured: a workload at a size, by one compiler.
type cmpExe struct {
	w       cmpWorkload
	size    int
	variant string // "aether" or "gc"
	path    string
	want    result
}

func (e cmpExe) id() string { return cmpID(e.w.name, e.size) }

// cmpBuild builds every workload at every size with both compilers, gc with
// GOAMD64=v1 (gcBuild), into dir, and runs each executable once, as its
// warm-up, requiring the output of name.gcout.
func cmpBuild(t *testing.T, ws []cmpWorkload, dir string) []cmpExe {
	t.Helper()
	progs := map[string][]byte{}
	var exes []cmpExe
	for _, w := range ws {
		want := cmpGcout(t, w.name)
		for _, n := range w.sizesOrNone() {
			key := strings.ReplaceAll(cmpID(w.name, n), "/", "_")
			progs[key] = w.at(n)
			a := cmpExe{w: w, size: n, variant: "aether", path: filepath.Join(dir, "aether_"+key), want: want[n]}
			cmpAetherBuild(t, w.name, w.at(n), a.path)
			exes = append(exes, a)
			exes = append(exes, cmpExe{w: w, size: n, variant: "gc", path: key, want: want[n]})
		}
	}
	bin := gcBuild(t, "go", progs)
	for i := range exes {
		if exes[i].variant == "gc" {
			exes[i].path = filepath.Join(bin, exes[i].path)
		}
		if got, _ := cmpRun(t, exes[i].path, nil); got != exes[i].want {
			t.Fatalf("%s %s:\n%s", exes[i].id(), exes[i].variant, diffResults(got, exes[i].want))
		}
	}
	return exes
}

// cmpTimes is one run's wall-clock time and the CPU time the kernel
// charged the process, in nanoseconds.
type cmpTimes struct{ wall, user, sys int64 }

// cmpRun runs an executable with env added to the environment, and returns
// what it did and its times. The output goes to buffers, so a run never
// waits on a terminal.
func cmpRun(t *testing.T, path string, env []string) (result, cmpTimes) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(path)
	if env != nil {
		cmd.Env = append(os.Environ(), env...)
	}
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	start := time.Now()
	err := cmd.Start()
	for try := 0; errors.Is(err, syscall.ETXTBSY) && try < 50; try++ {
		time.Sleep(10 * time.Millisecond)
		start = time.Now()
		err = cmd.Start()
	}
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	err = cmd.Wait()
	wall := time.Since(start).Nanoseconds()
	r := result{stdout: stdout.String(), stderr: stderr.String()}
	if err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("%s: %v", path, err)
		}
		r.exit = ee.ExitCode()
	}
	ps := cmd.ProcessState
	return r, cmpTimes{wall, ps.UserTime().Nanoseconds(), ps.SystemTime().Nanoseconds()}
}

// TestBenchCmpGcout builds every workload at every size with gc and checks
// its output against name.gcout, or with -update rewrites name.gcout.
func TestBenchCmpGcout(t *testing.T) {
	benchOut(t)
	for _, w := range cmpWorkloads(t) {
		progs := map[string][]byte{}
		for _, n := range w.sizesOrNone() {
			progs[strconv.Itoa(n)] = w.at(n)
		}
		bin := gcBuild(t, "go", progs)
		var file strings.Builder
		for _, n := range w.sizesOrNone() {
			r, tm := cmpRun(t, filepath.Join(bin, strconv.Itoa(n)), nil)
			t.Logf("%s: %.1f ms", cmpID(w.name, n), float64(tm.wall)/1e6)
			if r.exit != 0 {
				t.Errorf("%s: gc's executable exits %d:\n%s", cmpID(w.name, n), r.exit, r.stderr)
			}
			file.WriteString(cmpRecord(n, r))
		}
		path := filepath.Join("testdata", "bench_cmp", w.name+".gcout")
		if *update {
			if err := os.WriteFile(path, []byte(file.String()), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if old, err := os.ReadFile(path); err != nil || string(old) != file.String() {
			t.Errorf("%s differs from gc's output (%v)", path, err)
		}
	}
}

// cmpStartupReps is how many times a start-up workload runs per round:
// each run takes about a millisecond, so one sample per round would be few.
const cmpStartupReps = 20

// TestBenchCmpRuntime times every executable of cmpBuild AETHER_BENCH_RUNS
// times. Each round runs every executable once (start-up workloads
// cmpStartupReps times) in an order drawn from a generator seeded with
// AETHER_BENCH_SEED, so slow drift of the machine spreads over both
// compilers instead of favoring the one run first. Every run's output must
// equal gc's recorded output, or the test fails. It writes runtime_raw.tsv,
// every run, and runtime_summary.tsv (cmpSummary).
func TestBenchCmpRuntime(t *testing.T) {
	out := benchOut(t)
	runs := benchRuns(t)
	seed := uint64(1)
	if s := os.Getenv("AETHER_BENCH_SEED"); s != "" {
		var err error
		if seed, err = strconv.ParseUint(s, 10, 64); err != nil {
			t.Fatalf("AETHER_BENCH_SEED=%q", s)
		}
	}
	exes := cmpBuild(t, cmpWorkloads(t), t.TempDir())
	rng := rand.New(rand.NewPCG(seed, 0))
	var raw strings.Builder
	fmt.Fprintf(&raw, "# seed %d, %d rounds\nround\tposition\tworkload\tsize\tcategory\tvariant\twall ns\tuser ns\tsys ns\n", seed, runs)
	start := time.Now()
	for round := range runs {
		for pos, i := range rng.Perm(len(exes)) {
			e := exes[i]
			reps := 1
			if e.w.category == "startup" {
				reps = cmpStartupReps
			}
			for range reps {
				got, tm := cmpRun(t, e.path, nil)
				if got != e.want {
					t.Fatalf("round %d: %s %s:\n%s", round, e.id(), e.variant, diffResults(got, e.want))
				}
				fmt.Fprintf(&raw, "%d\t%d\t%s\t%d\t%s\t%s\t%d\t%d\t%d\n", round, pos, e.w.name, e.size, e.w.category, e.variant, tm.wall, tm.user, tm.sys)
			}
		}
		t.Logf("round %d done after %v", round, time.Since(start).Round(time.Second))
	}
	writeReport(t, out, "runtime_raw.tsv", raw.String())
	sum, err := cmpSummary(raw.String())
	if err != nil {
		t.Fatal(err)
	}
	writeReport(t, out, "runtime_summary.tsv", sum)
}

// cmpSample is the times of one executable's runs, in milliseconds.
type cmpSample struct{ wall, cpu []float64 }

// cmpSummary summarizes runtime_raw.tsv. Per executable: the number of
// runs, the median, quartiles, and range of the wall time, the runs beyond
// three interquartile ranges of the quartiles (counted, never dropped), and
// the median CPU time. Per workload and size: aether/gc, the ratio of the
// median wall times (above 1: Aether is slower), its 95% bootstrap interval,
// the ratio of the median CPU times, and a verdict: "aether slower" if the
// whole interval is above 1.02, "aether faster" if it is below 0.98, and
// otherwise "inconclusive".
func cmpSummary(raw string) (string, error) {
	type key struct{ id, variant string }
	samples := map[key]*cmpSample{}
	category := map[string]string{}
	var ids []string
	for i, line := range strings.Split(strings.TrimSuffix(raw, "\n"), "\n") {
		if i < 2 {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 9 {
			return "", fmt.Errorf("runtime line %d: %q", i+1, line)
		}
		var ns [3]float64
		for j := range ns {
			v, err := strconv.ParseInt(f[6+j], 10, 64)
			if err != nil {
				return "", fmt.Errorf("runtime line %d: %v", i+1, err)
			}
			ns[j] = float64(v) / 1e6
		}
		n, _ := strconv.Atoi(f[3])
		id := cmpID(f[2], n)
		if _, ok := category[id]; !ok {
			ids = append(ids, id)
			category[id] = f[4]
		}
		k := key{id, f[5]}
		if samples[k] == nil {
			samples[k] = &cmpSample{}
		}
		samples[k].wall = append(samples[k].wall, ns[0])
		samples[k].cpu = append(samples[k].cpu, ns[1]+ns[2])
	}
	slices.SortFunc(ids, cmpIDOrder)
	var b strings.Builder
	b.WriteString("workload\tcategory\tvariant\tn\twall median ms\twall Q1\twall Q3\twall min\twall max\toutliers\tcpu median ms\n")
	for _, id := range ids {
		for _, v := range []string{"aether", "gc"} {
			s := samples[key{id, v}]
			if s == nil {
				continue
			}
			w := slices.Sorted(slices.Values(s.wall))
			c := slices.Sorted(slices.Values(s.cpu))
			q1, q3 := quartiles(w)
			out := 0
			for _, x := range w {
				if x > q3+3*(q3-q1) || x < q1-3*(q3-q1) {
					out++
				}
			}
			fmt.Fprintf(&b, "%s\t%s\t%s\t%d\t%.3f\t%.3f\t%.3f\t%.3f\t%.3f\t%d\t%.3f\n", id, category[id], v, len(w),
				median(w), q1, q3, w[0], w[len(w)-1], out, median(c))
		}
	}
	b.WriteString("\nworkload\tcategory\taether/gc wall\t95% interval\taether/gc cpu\tverdict\n")
	for _, id := range ids {
		a, g := samples[key{id, "aether"}], samples[key{id, "gc"}]
		if a == nil || g == nil {
			continue
		}
		r := median(slices.Sorted(slices.Values(a.wall))) / median(slices.Sorted(slices.Values(g.wall)))
		lo, hi := bootstrapRatio(a.wall, g.wall)
		rc := median(slices.Sorted(slices.Values(a.cpu))) / median(slices.Sorted(slices.Values(g.cpu)))
		verdict := "inconclusive"
		if lo > 1.02 {
			verdict = "aether slower"
		} else if hi < 0.98 {
			verdict = "aether faster"
		}
		fmt.Fprintf(&b, "%s\t%s\t%.3f\t%.3f-%.3f\t%.3f\t%s\n", id, category[id], r, lo, hi, rc, verdict)
	}
	return b.String(), nil
}

// cmpIDOrder orders workload IDs by name, then by size numerically.
func cmpIDOrder(x, y string) int {
	xn, xs, _ := strings.Cut(x, "/")
	yn, ys, _ := strings.Cut(y, "/")
	if xn != yn {
		return strings.Compare(xn, yn)
	}
	a, _ := strconv.Atoi(xs)
	b, _ := strconv.Atoi(ys)
	return a - b
}

// bootstrapRatio returns the 2.5th and 97.5th percentiles of the ratio of
// medians median(a)/median(b) over 2,000 resamplings of a and b with
// replacement, from a fixed seed, so the interval is reproducible.
func bootstrapRatio(a, b []float64) (lo, hi float64) {
	rng := rand.New(rand.NewPCG(2, 0))
	const iters = 2000
	ratios := make([]float64, iters)
	ra, rb := make([]float64, len(a)), make([]float64, len(b))
	for i := range ratios {
		for j := range ra {
			ra[j] = a[rng.IntN(len(a))]
		}
		for j := range rb {
			rb[j] = b[rng.IntN(len(b))]
		}
		slices.Sort(ra)
		slices.Sort(rb)
		ratios[i] = median(ra) / median(rb)
	}
	slices.Sort(ratios)
	return ratios[iters*25/1000], ratios[iters*975/1000-1]
}

// TestBenchCmpMemory measures, for every executable of cmpBuild, its peak
// resident set (GNU time's %M, which peakRSS explains) and its minor page
// faults (%R), AETHER_BENCH_RUNS times in order, checking the output each
// time (memory_raw.tsv, memory_summary.tsv). For gc it also runs each workload once wrapped so
// that it prints runtime.MemStats after main (cmpGCStats): bytes and
// objects allocated, collections, and their stop-the-world pauses
// (gcstats.tsv). Aether's runtime reports no such counts.
func TestBenchCmpMemory(t *testing.T) {
	out := benchOut(t)
	runs := benchRuns(t)
	if _, err := os.Stat("/usr/bin/time"); err != nil {
		t.Skip("GNU time not found")
	}
	ws := cmpWorkloads(t)
	exes := cmpBuild(t, ws, t.TempDir())
	tmp := t.TempDir()
	var raw strings.Builder
	raw.WriteString("workload\tsize\tcategory\tvariant\trun\tpeak RSS KiB\tminor faults\n")
	rss, faults := map[string][]float64{}, map[string][]float64{}
	for _, e := range exes {
		for r := range runs {
			kf := filepath.Join(tmp, "rss")
			var stdout, stderr bytes.Buffer
			cmd := exec.Command("/usr/bin/time", "-f", "%M %R", "-o", kf, e.path)
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			got := result{stdout: stdout.String(), stderr: stderr.String()}
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				got.exit = ee.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if got != e.want {
				t.Fatalf("%s %s:\n%s", e.id(), e.variant, diffResults(got, e.want))
			}
			data, err := os.ReadFile(kf)
			if err != nil {
				t.Fatal(err)
			}
			var kib, minflt int64
			if _, err := fmt.Sscanf(string(data), "%d %d", &kib, &minflt); err != nil {
				t.Fatalf("GNU time wrote %q", data)
			}
			fmt.Fprintf(&raw, "%s\t%d\t%s\t%s\t%d\t%d\t%d\n", e.w.name, e.size, e.w.category, e.variant, r, kib, minflt)
			rss[e.id()+"\t"+e.variant] = append(rss[e.id()+"\t"+e.variant], float64(kib))
			faults[e.id()+"\t"+e.variant] = append(faults[e.id()+"\t"+e.variant], float64(minflt))
		}
	}
	writeReport(t, out, "memory_raw.tsv", raw.String())
	var sum strings.Builder
	sum.WriteString("workload\tcategory\taether KiB\taether min-max\tgc KiB\tgc min-max\taether/gc\taether minor faults\tgc minor faults\n")
	for i := 0; i < len(exes); i += 2 {
		a := slices.Sorted(slices.Values(rss[exes[i].id()+"\taether"]))
		g := slices.Sorted(slices.Values(rss[exes[i].id()+"\tgc"]))
		fa := slices.Sorted(slices.Values(faults[exes[i].id()+"\taether"]))
		fg := slices.Sorted(slices.Values(faults[exes[i].id()+"\tgc"]))
		fmt.Fprintf(&sum, "%s\t%s\t%.0f\t%.0f-%.0f\t%.0f\t%.0f-%.0f\t%.2f\t%.0f\t%.0f\n", exes[i].id(), exes[i].w.category,
			median(a), a[0], a[len(a)-1], median(g), g[0], g[len(g)-1], median(a)/median(g), median(fa), median(fg))
	}
	writeReport(t, out, "memory_summary.tsv", sum.String())
	writeReport(t, out, "gcstats.tsv", cmpGCStats(t, ws))
}

// cmpStatsMain is the file added to a workload to report gc's MemStats:
// the workload's main is renamed benchMain, and nothing else changes.
const cmpStatsMain = `package main

import "runtime"

func main() {
	benchMain()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	var maxPause uint64
	for i := 0; i < int(min(m.NumGC, 256)); i++ {
		maxPause = max(maxPause, m.PauseNs[i])
	}
	println("gcstats", m.TotalAlloc, m.Mallocs, m.NumGC, m.PauseTotalNs, maxPause, m.HeapSys, m.Sys)
}
`

// cmpGCStats builds every workload at every size with gc, wrapped with
// cmpStatsMain, and returns its counts as gcstats.tsv. These executables
// are only for the counts; nothing times them.
func cmpGCStats(t *testing.T, ws []cmpWorkload) string {
	t.Helper()
	var b strings.Builder
	b.WriteString("workload\tcategory\tbytes allocated\tobjects allocated\tcollections\tSTW pause total us\tSTW pause max us\theap from OS KiB\truntime from OS KiB\n")
	for _, w := range ws {
		for _, n := range w.sizesOrNone() {
			src := w.at(n)
			if bytes.Count(src, []byte("\nfunc main() {")) != 1 {
				t.Fatalf("%s: not exactly one func main", w.name)
			}
			dir := t.TempDir()
			for name, data := range map[string][]byte{
				"go.mod":    []byte("module stats\n\ngo 1.26\n"),
				"main.go":   bytes.Replace(src, []byte("\nfunc main() {"), []byte("\nfunc benchMain() {"), 1),
				"z_main.go": []byte(cmpStatsMain),
			} {
				if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("go", "build", "-o", "stats", ".")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOFLAGS=", "GOAMD64=v1")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s: %v\n%s", w.name, err, out)
			}
			r, _ := cmpRun(t, filepath.Join(dir, "stats"), nil)
			i := strings.LastIndex(r.stderr, "gcstats ")
			if i < 0 || r.exit != 0 {
				t.Fatalf("%s: no gcstats line, exit %d", cmpID(w.name, n), r.exit)
			}
			var v [7]uint64
			if _, err := fmt.Sscanf(r.stderr[i:], "gcstats %d %d %d %d %d %d %d", &v[0], &v[1], &v[2], &v[3], &v[4], &v[5], &v[6]); err != nil {
				t.Fatalf("%s: %v", w.name, err)
			}
			fmt.Fprintf(&b, "%s\t%s\t%d\t%d\t%d\t%.1f\t%.1f\t%d\t%d\n", cmpID(w.name, n), w.category,
				v[0], v[1], v[2], float64(v[3])/1e3, float64(v[4])/1e3, v[5]>>10, v[6]>>10)
		}
	}
	return b.String()
}

// TestBenchCmpBinary reports the size of every workload's executable at its
// first size, by both compilers: the file, the bytes of its loadable
// segments (what is mapped at start-up, without symbols), and .text
// (binary.tsv). gc's executables are as go build makes them, with symbols
// and DWARF.
func TestBenchCmpBinary(t *testing.T) {
	out := benchOut(t)
	ws := cmpWorkloads(t)
	for i := range ws {
		ws[i].sizes = ws[i].sizes[:min(len(ws[i].sizes), 1)]
	}
	var b strings.Builder
	b.WriteString("workload\tvariant\tfile bytes\tloadable bytes\ttext bytes\tsections\n")
	for _, e := range cmpBuild(t, ws, t.TempDir()) {
		fi, err := os.Stat(e.path)
		if err != nil {
			t.Fatal(err)
		}
		f, err := elf.Open(e.path)
		if err != nil {
			t.Fatal(err)
		}
		var load, text uint64
		for _, p := range f.Progs {
			if p.Type == elf.PT_LOAD {
				load += p.Filesz
			}
		}
		if s := f.Section(".text"); s != nil {
			text = s.Size
		}
		fmt.Fprintf(&b, "%s\t%s\t%d\t%d\t%d\t%d\n", e.id(), e.variant, fi.Size(), load, text, len(f.Sections))
		f.Close()
	}
	writeReport(t, out, "binary.tsv", b.String())
}

// benchCmpVariant is the compiled variant TestBenchCmpProfile profiles:
// aether build's.
var benchCmpVariant = "inline"

// TestBenchCmpProfile counts, at each workload's smallest size, the
// instructions Aether's executable runs, with the profiler of
// bench_profile_test.go: in total, per instruction executed the memory
// operands to frame cells (values kept on the stack), the operands of the
// calling convention (arguments, push, pop, call, ret, the prologue's
// check), calls to Aether functions and to runtime helpers, and the IR
// operations that emitted the most (profile.tsv). The runtime's helpers
// are not counted. Workloads that import packages are skipped: the
// profiler builds single files without imports. gc has no counterpart:
// WSL2 exposes no hardware counters.
func TestBenchCmpProfile(t *testing.T) {
	if v := os.Getenv("AETHER_BENCH_VARIANT"); v != "" {
		// Another compiled variant of benchEmit, to compare with.
		benchCmpVariant = v
	}
	out := benchOut(t)
	var b strings.Builder
	b.WriteString("workload\tinstructions\tcell mem ops\tconvention mem ops\tother mem ops\tcalls\thelper calls\tcell share\ttop IR ops by instructions\n")
	for _, w := range cmpWorkloads(t) {
		if bytes.Contains(w.src, []byte("\nimport ")) {
			continue
		}
		n := w.sizesOrNone()[0]
		want := cmpGcout(t, w.name)[n]
		if want.stdout != "" || want.exit != 0 {
			t.Fatalf("%s: the profiler needs a program that writes only stderr and exits 0", w.name)
		}
		name := cmpID(w.name, n)
		prog, asm := benchEmit(t, w.name+".go", w.at(n), benchCmpVariant)
		d, _, _ := profile(t, prog, asm, filepath.Join(t.TempDir(), "prof"), []byte(want.stderr))
		type opCount struct {
			op string
			n  int64
		}
		var ops []opCount
		for op, k := range d.byOp {
			ops = append(ops, opCount{op, k})
		}
		slices.SortFunc(ops, func(x, y opCount) int {
			if x.n != y.n {
				return int(min(max(y.n-x.n, -1), 1))
			}
			return strings.Compare(x.op, y.op)
		})
		var top []string
		for _, o := range ops[:min(6, len(ops))] {
			top = append(top, fmt.Sprintf("%s %.1f%%", o.op, 100*float64(o.n)/float64(d.instrs)))
		}
		cell, abi := d.cell(), d.abi()
		fmt.Fprintf(&b, "%s\t%d\t%d\t%d\t%d\t%d\t%d\t%.3f\t%s\n", name, d.instrs, cell, abi, d.mem()-cell-abi,
			d.calls, d.helperCalls, float64(cell)/float64(d.instrs), strings.Join(top, ", "))
	}
	writeReport(t, out, "profile.tsv", b.String())
}

// TestBenchCmpSummary checks cmpSummary's ratios and verdicts on runs made
// up for the purpose: Aether twice as slow, 20% faster, and equal.
func TestBenchCmpSummary(t *testing.T) {
	var raw strings.Builder
	raw.WriteString("# seed 1, 9 rounds\nround\tposition\tworkload\tsize\tcategory\tvariant\twall ns\tuser ns\tsys ns\n")
	cases := []struct {
		name      string
		aether    float64 // Aether's time relative to gc's
		verdict   string
		ratioText string
	}{
		{"slow", 2, "aether slower", "\t2.000\t"},
		{"fast", 0.8, "aether faster", "\t0.800\t"},
		{"same", 1, "inconclusive", "\t1.000\t"},
	}
	for round := range 9 {
		jitter := float64(round%3) * 1e5 // 0.1 ms steps around 10 ms
		for _, c := range cases {
			gc := 10e6 + jitter
			fmt.Fprintf(&raw, "%d\t0\t%s\t100\tint\tgc\t%.0f\t%.0f\t0\n", round, c.name, gc, gc)
			fmt.Fprintf(&raw, "%d\t1\t%s\t100\tint\taether\t%.0f\t%.0f\t0\n", round, c.name, gc*c.aether, gc*c.aether)
		}
	}
	sum, err := cmpSummary(raw.String())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		var line string
		for _, l := range strings.Split(sum, "\n") {
			if strings.HasPrefix(l, c.name+"/100\tint\t") && strings.HasSuffix(l, "\t"+c.verdict) {
				line = l
			}
		}
		if line == "" || !strings.Contains(line, c.ratioText) {
			t.Errorf("%s: no comparison line with ratio %q and verdict %q in:\n%s", c.name, strings.TrimSpace(c.ratioText), c.verdict, sum)
		}
	}
	if _, err := cmpSummary("#\nheader\nnot\ta\trow\n"); err == nil {
		t.Error("a malformed row was accepted")
	}
}
