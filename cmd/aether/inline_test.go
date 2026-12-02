package main

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	"github.com/stevenstank/aether/internal/interp"
	"github.com/stevenstank/aether/internal/ir"
	"github.com/stevenstank/aether/internal/opt"
)

// TestInlineSuite inlines (opt.Inline, D-066) every program of the S2 suite
// and the comparison workloads at their smallest sizes, after
// buildPasses, as aether build does. The result must verify, inlining
// must be deterministic, every function must stay within the inliner's
// value bound unless it was over it before, and the interpreter must give
// the same stdout, stderr, and exit status as without inlining.
func TestInlineSuite(t *testing.T) {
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
		return prog
	}
	run := func(prog *ir.Program) (result, error) {
		var stdout, stderr bytes.Buffer
		code, err := interp.RunOptions(prog, &stderr, interp.Options{Stdout: &stdout, Steps: interpSteps})
		return result{stdout.String(), stderr.String(), code}, err
	}
	var inlined, changedProgs int
	var skipped []string
	for _, p := range progs {
		plain := build(p)
		want, err := run(plain)
		if errors.Is(err, interp.ErrSteps) {
			skipped = append(skipped, p.name)
			continue
		}
		if err != nil {
			t.Fatalf("%s: interpreter: %v", p.name, err)
		}
		before := map[string]int{}
		for _, f := range plain.Funcs {
			before[f.Name] = funcValues(f)
		}
		var text [2]string
		var prog *ir.Program
		var n int
		for i := range text {
			prog = build(p)
			if n, err = opt.Inline(prog); err != nil {
				t.Fatalf("%s: %v", p.name, err)
			}
			text[i] = prog.String()
		}
		if text[0] != text[1] {
			t.Fatalf("%s: inlining is not deterministic", p.name)
		}
		if n == 0 {
			continue
		}
		inlined += n
		changedProgs++
		if errs := ir.Verify(prog); len(errs) > 0 {
			t.Fatalf("%s: inlined IR does not verify: %v", p.name, errs[0])
		}
		for _, f := range prog.Funcs {
			if v := funcValues(f); v > opt.InlineMaxValues && v > before[f.Name] {
				t.Errorf("%s: %s grew to %d values, past %d", p.name, f.Name, v, opt.InlineMaxValues)
			}
		}
		got, err := run(prog)
		if err != nil || got != want {
			t.Fatalf("%s: interpreter results differ after inlining: %v\n%s", p.name, err, diffResults(got, want))
		}
	}
	if inlined == 0 {
		t.Fatal("nothing inlined")
	}
	t.Logf("%d programs run; %d changed, %d calls inlined", len(progs)-len(skipped), changedProgs, inlined)
	t.Logf("past the step budget, not run (TestBenchCmpWorkloads runs them natively): %v", skipped)
}

// funcValues returns the number of values of f.
func funcValues(f *ir.Func) int {
	n := 0
	for _, b := range f.Blocks {
		for _, in := range b.Instrs {
			if in.Type != ir.NoType {
				n++
			}
		}
	}
	return n
}

// inlinePrograms exercise what inlining must preserve (D-066): results
// through a tuple and through phis where several returns join, struct
// arguments and results in memory objects reused by a loop, the order of
// output and panics, unwinding through defer and recover, preemption in
// inlined loops and at inlined entries, and recursion, which is never
// inlined into itself.
var inlinePrograms = map[string]string{
	"inl_basic": `package main

var calls int

func sq(x int) int { return x * x & 0xffff }

func divmod(a, b int) (int, int) { return a / b, a % b }

func id(x int) int { return x }

func bump() { calls++ }

func c(x int) int { bump(); return x + 1 }
func b(x int) int { return c(x) * 2 }
func a(x int) int { return b(x) - c(x) }

type acc struct{ k int }

func (p *acc) add(x int) int { p.k += x; return p.k }

func main() {
	s := 0
	for i := 0; i < 1000; i++ {
		s += sq(i + s&3)
	}
	q, r := divmod(s, 7)
	println(s, q, r, id(q), a(5), calls)
	p := &acc{3}
	for i := 0; i < 10; i++ {
		s = p.add(s) ^ i
	}
	println(s, p.k)
}
`,
	"inl_multiret": `package main

func sign(x int) int {
	if x < 0 {
		return -1
	}
	if x == 0 {
		return 0
	}
	return 1
}

func classify(x int) (string, int) {
	switch {
	case x%15 == 0:
		return "fizzbuzz", 3
	case x%5 == 0:
		return "buzz", 2
	case x%3 == 0:
		return "fizz", 1
	}
	return "", 0
}

func sum(n int) int {
	t := 0
	for i := 0; i < n; i++ {
		t += i
	}
	return t
}

func even(x int) bool { return x&1 == 0 }

func main() {
	t, k := 0, 0
	for i := -5; i < 40; i++ {
		t += sign(i) * sum(i&7)
		s, n := classify(i)
		k += n
		if even(i) && len(s) > 0 {
			println(i, s)
		}
	}
	for i := 0; even(i) || i < 9; i++ {
		t ^= i
	}
	println(t, k)
}
`,
	"inl_structs": `package main

type vec struct{ x, y, z int }

func addv(a, b vec) vec { return vec{a.x + b.x, a.y + b.y, a.z + b.z} }

func clampv(a vec, lim int) vec {
	if a.x > lim || a.x < -lim {
		a.x = -a.x / 2
	}
	if a.y > lim {
		a.y = lim
	}
	return a
}

type pair struct {
	a [3]int
	s string
}

func mk(i int) pair { return pair{[3]int{i, i * 2, i * 3}, "p"} }

func swap(p pair) pair { p.a[0], p.a[2] = p.a[2], p.a[0]; return p }

func main() {
	v := vec{1, 2, 3}
	var hist []vec
	for i := 0; i < 50; i++ {
		v = clampv(addv(v, vec{i, -i, i * i}), 100)
		if i%10 == 0 {
			hist = append(hist, v)
		}
	}
	println(v.x, v.y, v.z, len(hist), hist[2].x)
	t := 0
	for i := 0; i < 5; i++ {
		p := swap(mk(i))
		t += p.a[0]*100 + p.a[2] + len(p.s)
	}
	println(t)
}
`,
	"inl_panic": `package main

func div(a, b int) int { return a / b }

func at(s []int, i int) int { return s[i] }

func main() {
	s := []int{1, 2, 3}
	t := 0
	for i := 3; i >= 0; i-- {
		t += div(12, i) + at(s, i-1)
		println(t)
	}
}
`,
	"inl_defer": `package main

func div(a, b int) int { return a / b }

func helper() any { return recover() }

func safe(a, b int) (q int, err string) {
	defer func() {
		if r := recover(); r != nil {
			err = "recovered"
		}
	}()
	return div(a, b), ""
}

func notHere() (r any) {
	defer func() { r = helper() }()
	panic("boom")
}

func main() {
	for _, b := range []int{2, 0, 5} {
		q, err := safe(10, b)
		println(q, err)
	}
	defer func() { println("main recovered:", recover() != nil) }()
	println(notHere() == nil)
}
`,
	"inl_goroutines": `package main

import "sync/atomic"

var done atomic.Int32

func step(x int) int { return (x*1103515245 + 12345) & 0x7fffffff }

func spin() int {
	n := 0
	for done.Load() == 0 {
		n = step(n)
	}
	return n & 0
}

func worker(c chan int, k int) {
	x := k
	for i := 0; i < 1000; i++ {
		x = step(x)
	}
	c <- x
}

func main() {
	c := make(chan int)
	for k := 0; k < 4; k++ {
		go worker(c, k)
	}
	t := 0
	for k := 0; k < 4; k++ {
		t ^= <-c
	}
	go func() { done.Store(1) }()
	println(t, spin())
}
`,
	"inl_recursion": `package main

func half(n int) int { return n / 2 }

func dec(n int) int { return n - 1 }

func fib(n int) int {
	if n < 2 {
		return n
	}
	return fib(dec(n)) + fib(dec(dec(n)))
}

func even(n int) bool {
	if n == 0 {
		return true
	}
	return odd(dec(n))
}

func odd(n int) bool {
	if n == 0 {
		return false
	}
	return even(dec(n))
}

type node struct{ l, r *node }

func mk(d int) *node {
	if d == 0 {
		return &node{}
	}
	return &node{mk(dec(d)), mk(dec(d))}
}

func count(t *node) int {
	if t.l == nil {
		return 1
	}
	return 1 + count(t.l) + count(t.r)
}

func main() {
	println(fib(20), even(1001), odd(1001), count(mk(half(24))))
}
`,
}

// TestInlinePrograms runs inlinePrograms by gc, the interpreter, and aether
// build with and without -O0 and with ABI-R1 (checkR1Programs); all must
// agree. Each program must have calls inlined, and the recursive calls
// none.
func TestInlinePrograms(t *testing.T) {
	progs := map[string][]byte{}
	for name, src := range inlinePrograms {
		progs[name] = []byte(src)
		prog, ds := compile([]source{{name + ".go", []byte(src)}})
		if len(ds) > 0 {
			t.Fatalf("%s: %v", name, ds)
		}
		if err := optimize(prog, buildPasses...); err != nil {
			t.Fatal(err)
		}
		n, err := opt.Inline(prog)
		if err != nil || n == 0 {
			t.Fatalf("%s: %d calls inlined, error %v", name, n, err)
		}
		for _, f := range prog.Funcs {
			for _, b := range f.Blocks {
				for _, in := range b.Instrs {
					if in.Op == ir.Call && in.Callee.Name == "main" {
						t.Errorf("%s: %s calls main", name, f.Name)
					}
				}
			}
			if name == "inl_recursion" && (f.Name == "fib" || f.Name == "even" || f.Name == "odd") {
				if !callsAny(f, "fib", "even", "odd") {
					t.Errorf("%s: recursion in %s was inlined", name, f.Name)
				}
			}
		}
	}
	checkR1Programs(t, progs)
}

// callsAny reports whether f has a Call of a function named one of names.
func callsAny(f *ir.Func, names ...string) bool {
	for _, b := range f.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.Call && slices.Contains(names, in.Callee.Name) {
				return true
			}
		}
	}
	return false
}
