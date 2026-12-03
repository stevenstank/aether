package main

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stevenstank/aether/internal/interp"
	"github.com/stevenstank/aether/internal/ir"
	"github.com/stevenstank/aether/internal/opt"
)

// TestScalarizeSuite scalarizes (ir.Scalarize, D-067) every program of the
// S2 suite and the comparison workloads at their smallest sizes, after
// buildPasses and inlining, as aether build does. The result must verify,
// be deterministic, keep every function within the allocator's values
// unless it was over them before, and give in the interpreter the same
// stdout, stderr, and exit status as without scalarization.
func TestScalarizeSuite(t *testing.T) {
	progs, _ := s2Suite(t)
	for _, w := range cmpWorkloads(t) {
		progs = append(progs, s2Program{w.name + ".go", w.at(w.sizesOrNone()[0])})
	}
	build := func(p s2Program) *ir.Program {
		prog, ds := compile([]source{{p.name, p.src}})
		if len(ds) > 0 {
			t.Fatalf("%s: %v", p.name, ds)
		}
		if err := optimize(prog, buildPasses...); err != nil {
			t.Fatalf("%s: %v", p.name, err)
		}
		if _, err := opt.Inline(prog); err != nil {
			t.Fatalf("%s: %v", p.name, err)
		}
		return prog
	}
	run := func(prog *ir.Program) (result, error) {
		var stdout, stderr bytes.Buffer
		code, err := interp.RunOptions(prog, &stderr, interp.Options{Stdout: &stdout, Steps: interpSteps})
		return result{stdout.String(), stderr.String(), code}, err
	}
	var objects, left, changedProgs, memOpsBefore, memOpsAfter int
	var skipped []string
	for _, p := range progs {
		plain := build(p)
		before := map[string]int{}
		for _, f := range plain.Funcs {
			before[f.Name] = funcValues(f)
		}
		var text [2]string
		var prog *ir.Program
		var n int
		var err error
		for i := range text {
			prog = build(p)
			if n, err = scalarize(prog); err != nil {
				t.Fatalf("%s: %v", p.name, err)
			}
			text[i] = prog.String()
		}
		if text[0] != text[1] {
			t.Fatalf("%s: scalarization is not deterministic", p.name)
		}
		if errs := ir.Verify(prog); len(errs) > 0 {
			t.Fatalf("%s: scalarized IR does not verify: %v", p.name, errs[0])
		}
		for _, f := range prog.Funcs {
			if v := funcValues(f); v > 2000 && v > before[f.Name] {
				t.Errorf("%s: %s grew to %d values, past the allocator's 2,000", p.name, f.Name, v)
			}
			left += len(f.Mems)
		}
		memOpsBefore += memOps(plain)
		memOpsAfter += memOps(prog)
		if n == 0 {
			continue
		}
		objects += n
		changedProgs++
		want, err := run(plain)
		if errors.Is(err, interp.ErrSteps) {
			skipped = append(skipped, p.name)
			continue
		}
		if err != nil {
			t.Fatalf("%s: interpreter: %v", p.name, err)
		}
		got, err := run(prog)
		if err != nil || got != want {
			t.Fatalf("%s: interpreter results differ after scalarization: %v\n%s", p.name, err, diffResults(got, want))
		}
	}
	if objects == 0 {
		t.Fatal("nothing scalarized")
	}
	t.Logf("%d programs; %d changed, %d memory objects scalarized, %d left; static ldm/stm %d -> %d",
		len(progs), changedProgs, objects, left, memOpsBefore, memOpsAfter)
	t.Logf("past the step budget, not run (TestBenchCmpWorkloads runs them natively): %v", skipped)
}

// memOps returns the number of LdM and StM instructions of prog's functions.
func memOps(prog *ir.Program) int {
	n := 0
	for _, f := range prog.Funcs {
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				if in.Op == ir.LdM || in.Op == ir.StM {
					n++
				}
			}
		}
	}
	return n
}

// scalarizePrograms exercise what scalarization must preserve (D-067):
// fields of every memory form (integers of each width, floats, bools,
// pointers, strings) carried through loops, branches, and inlined calls;
// objects kept in memory beside them (passed to a call that is not
// inlined, indexed at a variable offset, compared or copied whole, read
// through a pointer); the order of output, panics, and deferred calls with
// fields live across them; and preemption in loops that carry fields.
var scalarizePrograms = map[string]string{
	"sroa_fields": `package main

type vec struct{ x, y, z int }

type mixed struct {
	a int8
	b uint16
	c int32
	d bool
	e float64
	f float32
	g uint64
	p *int
	s string
}

func addv(a, b vec) vec { return vec{a.x + b.x, a.y + b.y, a.z + b.z} }

func clampv(a vec, lim int) vec {
	if a.x > lim || a.x < -lim {
		a.x = -a.x / 2
	}
	if a.y > lim || a.y < -lim {
		a.y = -a.y / 2
	}
	return a
}

func step(m mixed, k int) mixed {
	m.a += int8(k)
	m.b = m.b*3 + uint16(k)
	m.c ^= int32(k) << 20
	m.d = !m.d
	m.e = m.e*0.5 + float64(k)
	m.f += float32(k) / 4
	m.g = m.g*6364136223846793005 + 1442695040888963407
	if m.d {
		*m.p += k
	}
	m.s = m.s[1:] + m.s[:1]
	return m
}

func main() {
	v, w := vec{1, 2, 3}, vec{-5, 7, 11}
	for i := 0; i < 1000; i++ {
		v = clampv(addv(v, w), 100)
		if i%3 == 0 {
			v, w = w, v
		}
	}
	println(v.x, v.y, v.z, w.x, w.y, w.z)
	n := 0
	m := mixed{a: 120, b: 65530, c: -7, e: 1.5, f: 0.25, g: 1, p: &n, s: "abcd"}
	for k := 0; k < 300; k++ {
		m = step(m, k)
	}
	println(m.a, m.b, m.c, m.d, m.e, m.f, m.g, n, m.s)
	var z vec
	if v.x > 0 {
		z.x = 1
	} else {
		z.y = 2
	}
	println(z.x, z.y, z.z)
}
`,
	"sroa_kept": `package main

type vec struct{ x, y, z int }

//go:noinline
func far(v vec, n int) vec {
	if n == 0 {
		return v
	}
	return far(vec{v.y, v.z, v.x + n}, n-1)
}

func main() {
	a := [4]int{1, 2, 3, 4}
	s := 0
	for i := 0; i < 1000; i++ {
		a[i%4] += i
		s += a[(i+1)%4]
	}
	b := [3]int{5, 6, 7}
	b[1] = b[0] + b[2]
	v := far(vec{1, 2, 3}, 20)
	u := vec{v.z, v.y, v.x}
	same := u == vec{v.z, v.y, v.x}
	p := &u
	p.y++
	c := a
	c[0] = 0
	println(s, a[0], c[0], b[1], v.x, v.y, v.z, same, u.y)
}
`,
	"sroa_effects": `package main

type acc struct {
	n, sum int
	last   string
}

func (a acc) add(x int) acc {
	a.n++
	a.sum += 100 / x
	return a
}

func run(xs []int) (r acc) {
	defer func() {
		if e := recover(); e != nil {
			println("recovered at", r.n)
		}
	}()
	a := acc{last: "start"}
	for i, x := range xs {
		println(i, a.n, a.sum)
		a = a.add(x)
		r = a
	}
	return a
}

func main() {
	r := run([]int{1, 2, 5})
	println(r.n, r.sum, r.last)
	r = run([]int{4, 0, 3})
	println(r.n, r.sum)
	done := make(chan acc)
	go func() {
		a := acc{}
		for i := 1; i < 200000; i++ {
			a = a.add(i)
		}
		done <- a
	}()
	a := <-done
	println(a.n, a.sum)
	var t acc
	println(t.add(0).n)
}
`,
}

// TestScalarizePrograms checks scalarizePrograms natively against gc, in
// the interpreter, with and without -O0, and with ABI-R1, and that each
// scalarizes some objects and keeps others in memory, as their comments
// say.
func TestScalarizePrograms(t *testing.T) {
	progs := map[string][]byte{}
	for name, src := range scalarizePrograms {
		progs[name] = []byte(src)
		prog, ds := compile([]source{{name + ".go", []byte(src)}})
		if len(ds) > 0 {
			t.Fatalf("%s: %v", name, ds)
		}
		if err := optimize(prog, buildPasses...); err != nil {
			t.Fatal(err)
		}
		if _, err := opt.Inline(prog); err != nil {
			t.Fatal(err)
		}
		n, err := scalarize(prog)
		if err != nil || n == 0 {
			t.Fatalf("%s: %d objects scalarized, error %v", name, n, err)
		}
		if errs := ir.Verify(prog); len(errs) > 0 {
			t.Fatalf("%s: %v", name, errs[0])
		}
		left := 0
		for _, f := range prog.Funcs {
			left += len(f.Mems)
		}
		if name == "sroa_kept" && left == 0 {
			t.Errorf("%s: no object kept in memory", name)
		}
	}
	checkR1Programs(t, progs)
}
