package main

import (
	"bufio"
	"bytes"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stevenstank/aether/internal/amd64"
)

// cmpCompileSizes are the sizes of the generated programs of scaleAxes
// whose compile time is compared, besides the workloads.
var cmpCompileSizes = []int{256, 1024, 4096}

// TestBenchCmpCompile measures compile time with both compilers,
// AETHER_BENCH_RUNS times after a warm-up, on every workload (at its source
// size) and on the generated programs of scaleAxes at cmpCompileSizes.
//
// Aether, in process: stageRun's stages, for programs without imports;
// and for every program its pipeline as aether build runs it: check
// (compileGOROOT: loading, parsing, type checking, the gate, lowering, the
// standard packages it imports included), emit (emitProgram: promotion,
// passes, register allocation, selection, and assembly text), then GNU as
// on each file and GNU ld, as processes, timed apart. And aether build as a
// process, end to end.
//
// gc: its compile and link commands from GOTOOLDIR, run directly as
// processes with the standard packages' export data from the build cache
// (a warm cache, as any gc user has), timed as processes and, through
// compile's -bench, by its own front end and back end; and go build end to
// end, with a comment unique to each run so that the main package is
// compiled every time while the standard library stays cached.
//
// It writes compile_raw.tsv, every run, as it is measured, and
// compile_summary.tsv, medians. A command still running after
// AETHER_BENCH_COMPILE_TIMEOUT (default 5m) is killed and recorded as a
// timeout, and that compiler is not timed again on that program.
func TestBenchCmpCompile(t *testing.T) {
	out := benchOut(t)
	runs := benchRuns(t)
	type prog struct {
		name string
		src  []byte
	}
	var progs []prog
	for _, w := range cmpWorkloads(t) {
		progs = append(progs, prog{w.name, w.src})
	}
	if os.Getenv("AETHER_BENCH_FILTER") == "" {
		for _, ax := range scaleAxes {
			for _, n := range cmpCompileSizes {
				progs = append(progs, prog{fmt.Sprintf("scale_%s_%d", ax.name, n), []byte(ax.gen(n))})
			}
		}
	}
	bin := aetherBinary(t)
	asPath, _ := gnuTool(t, "as", "--version", "GNU assembler")
	ldPath, _ := gnuTool(t, "ld", "--version", "GNU ld")
	tooldir := goEnv(t, "GOTOOLDIR")
	cfg := filepath.Join(t.TempDir(), "importcfg")
	list := exec.Command("go", "list", "-export", "-deps", "-f", "{{if .Export}}packagefile {{.ImportPath}}={{.Export}}{{end}}", "runtime", "fmt")
	data, err := list.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	if err := os.WriteFile(cfg, data, 0o644); err != nil {
		t.Fatal(err)
	}
	gcEnv := append(os.Environ(), "GOTOOLCHAIN=local", "GOFLAGS=", "GOAMD64=v1")

	limit := 300 * time.Second
	if v := os.Getenv("AETHER_BENCH_COMPILE_TIMEOUT"); v != "" {
		if limit, err = time.ParseDuration(v); err != nil {
			t.Fatalf("AETHER_BENCH_COMPILE_TIMEOUT=%q: %v", v, err)
		}
	}
	// Every row is written as it is measured, so an interrupted run keeps
	// what it measured.
	raw, err := os.Create(filepath.Join(out, "compile_raw.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	fmt.Fprintf(raw, "# command time limit %v\nprogram\tcompiler\tphase\trun\tns\n", limit)
	type key struct{ prog, phase string }
	med := map[key][]float64{}
	timedOut := map[key]bool{}
	record := func(p, compiler, phase string, run int, ns int64) {
		if run >= 0 && ns >= 0 {
			fmt.Fprintf(raw, "%s\t%s\t%s\t%d\t%d\n", p, compiler, phase, run, ns)
			med[key{p, compiler + " " + phase}] = append(med[key{p, compiler + " " + phase}], float64(ns))
		}
	}
	// timed runs cmd and returns its wall time. A command still running
	// after limit is killed; that is recorded as a "timeout" row for the
	// program and compiler, and timed returns -1.
	timed := func(p, compiler string, cmd *exec.Cmd) int64 {
		var errb bytes.Buffer
		cmd.Stderr = &errb
		start := time.Now()
		if err := cmd.Start(); err != nil {
			t.Fatalf("%v: %v", cmd.Args, err)
		}
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("%v: %v\n%s", cmd.Args, err, errb.String())
			}
			return time.Since(start).Nanoseconds()
		case <-time.After(limit):
			cmd.Process.Kill()
			<-done
			fmt.Fprintf(raw, "%s\t%s\ttimeout %s\t-\t%d\n", p, compiler, filepath.Base(cmd.Args[0]), limit.Nanoseconds())
			timedOut[key{p, compiler}] = true
			t.Logf("%s: %s %s still running after %v; killed", p, compiler, filepath.Base(cmd.Args[0]), limit)
			return -1
		}
	}
	for _, p := range progs {
		dir := t.TempDir()
		srcPath := filepath.Join(dir, p.name+".go")
		if err := os.WriteFile(srcPath, p.src, 0o644); err != nil {
			t.Fatal(err)
		}
		exe := filepath.Join(dir, "exe")
		imports := bytes.Contains(p.src, []byte("\nimport "))
		if !imports {
			checkStages(t, p.name+".go", p.src)
		}
		// Run -1 is the warm-up, not recorded.
		for run := -1; run < runs; run++ {
			if !imports {
				c, _, _ := stageRun(t, p.name+".go", p.src, exe, false)
				for i, s := range stageNames {
					record(p.name, "aether", "stage "+s, run, int64(c.ns[i]))
				}
			}
			start := time.Now()
			ir, ds, err := compileGOROOT([]source{{srcPath, p.src}})
			if len(ds) > 0 || err != nil {
				t.Fatalf("%s: %v %v", p.name, ds, err)
			}
			record(p.name, "aether", "check", run, time.Since(start).Nanoseconds())
			start = time.Now()
			asm, err := emitProgram(ir)
			if err != nil {
				t.Fatal(err)
			}
			record(p.name, "aether", "emit", run, time.Since(start).Nanoseconds())
			files := append([]amd64.File{{Name: "prog.s", Data: asm}}, amd64.Runtime()...)
			var asNs int64
			var objs []string
			for _, f := range files {
				if err := os.WriteFile(filepath.Join(dir, f.Name), f.Data, 0o644); err != nil {
					t.Fatal(err)
				}
				obj := strings.TrimSuffix(f.Name, ".s") + ".o"
				cmd := exec.Command(asPath, "--64", "-o", obj, f.Name)
				cmd.Dir = dir
				asNs += timed(p.name, "aether", cmd)
				objs = append(objs, obj)
			}
			record(p.name, "aether", "as", run, asNs)
			cmd := exec.Command(ldPath, append(slices.Clone(linkArgs), objs...)...)
			cmd.Dir = dir
			record(p.name, "aether", "ld", run, timed(p.name, "aether", cmd))
			record(p.name, "aether", "build process", run, timed(p.name, "aether", exec.Command(bin, "build", "-o", exe, srcPath)))

			if timedOut[key{p.name, "gc"}] {
				continue
			}

			gcDir := filepath.Join(dir, "gc")
			if run == -1 {
				if err := os.Mkdir(gcDir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(gcDir, "go.mod"), []byte("module benchmain\n\ngo 1.26\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			mainGo := filepath.Join(gcDir, "main.go")
			if err := os.WriteFile(mainGo, p.src, 0o644); err != nil {
				t.Fatal(err)
			}
			bench := filepath.Join(dir, fmt.Sprintf("bench%d", run+1))
			cmd = exec.Command(filepath.Join(tooldir, "compile"), "-p", "main", "-importcfg", cfg, "-pack", "-bench", bench, "-o", "main.a", "main.go")
			cmd.Dir, cmd.Env = gcDir, gcEnv
			ns := timed(p.name, "gc", cmd)
			if ns < 0 {
				continue
			}
			record(p.name, "gc", "compile process", run, ns)
			fe, be := gcBenchPhases(t, bench)
			record(p.name, "gc", "frontend", run, fe)
			record(p.name, "gc", "backend", run, be)
			cmd = exec.Command(filepath.Join(tooldir, "link"), "-importcfg", cfg, "-o", "exe", "main.a")
			cmd.Dir, cmd.Env = gcDir, gcEnv
			record(p.name, "gc", "link process", run, timed(p.name, "gc", cmd))
			unique := append(slices.Clone(p.src), fmt.Sprintf("\n// run %d %d\n", run, time.Now().UnixNano())...)
			if err := os.WriteFile(mainGo, unique, 0o644); err != nil {
				t.Fatal(err)
			}
			cmd = exec.Command("go", "build", "-o", "exe2", ".")
			cmd.Dir, cmd.Env = gcDir, gcEnv
			record(p.name, "gc", "go build process", run, timed(p.name, "gc", cmd))
		}
		t.Logf("%s done", p.name)
	}

	phases := []string{"aether check", "aether emit", "aether as", "aether ld", "aether build process",
		"gc frontend", "gc backend", "gc compile process", "gc link process", "gc go build process"}
	var b strings.Builder
	b.WriteString("program\tsource bytes")
	for _, ph := range phases {
		b.WriteString("\t" + ph + " ms")
	}
	b.WriteString("\tcompiler aether/gc\tas+ld/link\tend to end aether/go build\n")
	for _, p := range progs {
		m := func(ph string) float64 {
			xs := slices.Sorted(slices.Values(med[key{p.name, ph}]))
			if len(xs) == 0 {
				return math.NaN() // timed out: see compile_raw.tsv
			}
			return median(xs) / 1e6
		}
		fmt.Fprintf(&b, "%s\t%d", p.name, len(p.src))
		for _, ph := range phases {
			fmt.Fprintf(&b, "\t%.3f", m(ph))
		}
		fmt.Fprintf(&b, "\t%.2f\t%.2f\t%.2f\n",
			(m("aether check")+m("aether emit"))/(m("gc frontend")+m("gc backend")),
			(m("aether as")+m("aether ld"))/m("gc link process"),
			m("aether build process")/m("gc go build process"))
	}
	b.WriteString("\nprogram")
	for _, s := range stageNames {
		b.WriteString("\t" + s + " ms")
	}
	b.WriteString("\n")
	for _, p := range progs {
		if _, ok := med[key{p.name, "aether stage parse"}]; !ok {
			continue
		}
		b.WriteString(p.name)
		for _, s := range stageNames {
			fmt.Fprintf(&b, "\t%.3f", median(slices.Sorted(slices.Values(med[key{p.name, "aether stage " + s}])))/1e6)
		}
		b.WriteString("\n")
	}
	writeReport(t, out, "compile_summary.tsv", b.String())
}

// goEnv returns a variable of go env.
func goEnv(t *testing.T, name string) string {
	t.Helper()
	out, err := exec.Command("go", "env", name).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

// gcBenchPhases returns the front-end and back-end subtotals that gc's
// compile -bench wrote to file, in nanoseconds.
func gcBenchPhases(t *testing.T, file string) (fe, be int64) {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 3 {
			continue
		}
		v, err := strconv.ParseInt(fields[2], 10, 64)
		switch {
		case err != nil:
		case strings.HasSuffix(fields[0], ":fe:subtotal"):
			fe = v
		case strings.HasSuffix(fields[0], ":be:subtotal"):
			be = v
		}
	}
	if fe == 0 || be == 0 {
		t.Fatalf("%s: no front-end or back-end subtotal", file)
	}
	return fe, be
}
