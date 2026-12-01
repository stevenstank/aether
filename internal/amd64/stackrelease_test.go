package amd64

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stevenstank/aether/internal/interp"
	"github.com/stevenstank/aether/internal/ir"
)

// Tests of D-062: a freed goroutine slot keeps its pages, and each
// collection releases those of the slots free for a whole cycle.

// loop appends to b a loop of n iterations whose body, built by body from
// its first block and the iteration's index, ends in the block it returns;
// it returns the block after the loop.
func loop(f *ir.Func, b *ir.Block, n int64, body func(b *ir.Block, i *ir.Instr) *ir.Block) *ir.Block {
	i := f.NewSlot(fmt.Sprintf("i%d", len(f.Slots)), ir.I64, p1)
	head, first, done := f.NewBlock(), f.NewBlock(), f.NewBlock()
	f.Store(b, i, f.Const(b, 0, p1), p1)
	f.Jump(b, head, p1)
	f.Branch(head, f.Compare(head, ir.Lt, f.Load(head, i, p1), f.Const(head, n, p1), p1), first, done, p1)
	last := body(first, f.Load(first, i, p1))
	f.Store(last, i, f.Binary(last, ir.Add, f.Load(last, i, p1), f.Const(last, 1, p1), p1), p1)
	f.Jump(last, head, p1)
	return done
}

// deepFunc returns a function deep(n) that recurses n levels, each with a
// frame of frame bytes written at both ends and a heap object referenced
// only from its frame, and returns the sum of 0..n, read back from the
// objects and the frames. With park, the deepest level switches to main
// first, so the goroutine is suspended with all its frames below it.
func deepFunc(p *ir.Program, name string, frame int64, park bool) *ir.Func {
	f := p.NewFunc(name, "p.go", p1)
	f.Params = []ir.Type{ir.I64}
	f.Results = []ir.Type{ir.I64}
	n, o, r := f.NewSlot("n", ir.I64, p1), f.NewSlot("o", ir.Ptr, p1), f.NewSlot("r", ir.I64, p1)
	m := f.NewMem("m", frame, 8, p1)
	b0, leaf, rec, join := f.Entry(), f.NewBlock(), f.NewBlock(), f.NewBlock()
	f.Store(b0, n, f.Param(b0, 0, p1), p1)
	obj := f.Alloc(b0, f.Const(b0, 16, p1), p1)
	f.StM(b0, obj, f.Const(b0, 8, p1), f.Load(b0, n, p1), p1)
	f.Store(b0, o, obj, p1)
	f.StM(b0, f.Addr(b0, m, p1), f.Const(b0, 0, p1), f.Load(b0, n, p1), p1)
	f.StM(b0, f.Addr(b0, m, p1), f.Const(b0, frame-8, p1), f.Load(b0, n, p1), p1)
	f.Branch(b0, f.Compare(b0, ir.Eq, f.Load(b0, n, p1), f.Const(b0, 0, p1), p1), leaf, rec, p1)
	if park {
		f.GoSwitch(leaf, f.Const(leaf, 0, p1), p1)
	}
	f.Store(leaf, r, f.Const(leaf, 0, p1), p1)
	f.Jump(leaf, join, p1)
	sub := f.Binary(rec, ir.Sub, f.Load(rec, n, p1), f.Const(rec, 1, p1), p1)
	f.Store(rec, r, f.Call(rec, f, []*ir.Instr{sub}, p1), p1)
	f.Jump(rec, join, p1)
	v := f.Binary(join, ir.Add, f.Load(join, r, p1), f.LdM(join, ir.I64, f.Load(join, o, p1), f.Const(join, 8, p1), p1), p1)
	hi := f.LdM(join, ir.I64, f.Addr(join, m, p1), f.Const(join, frame-8, p1), p1)
	lo := f.LdM(join, ir.I64, f.Addr(join, m, p1), f.Const(join, 0, p1), p1)
	f.Ret(join, p1, f.Binary(join, ir.Add, v, f.Binary(join, ir.Sub, hi, lo, p1), p1))
	return f
}

// The shape of stackReuseProgram.
const (
	reuseRounds   = 6
	reuseWorkers  = 4
	reuseChurners = 6
	reuseDepth    = 96
	reuseFrame    = 128
)

// stackReuseProgram checks that slots are released only when free and
// that reused slots' old contents do no harm. In each round, workers
// recurse and park at the bottom, their objects referenced only from
// their frames; churners recurse, park, and then all end, so several
// slots are free at once; main collects twice, the second time releasing
// the churners' slots, which were free for a whole cycle, allocates, and
// resumes the workers, which return through their frames and end. The
// next round reuses the slots, released or not.
func stackReuseProgram() *ir.Program {
	p := &ir.Program{}
	main := p.NewFunc("main", "p.go", p1)
	sum := p.NewGlobal("sum", ir.I64, "p.go", p1)
	chk := p.NewGlobal("chk", ir.I64, "p.go", p1)
	hold := deepFunc(p, "hold", reuseFrame, true)
	burn := deepFunc(p, "burn", reuseFrame, false)

	worker := p.NewFunc("worker", "p.go", p1)
	wb := worker.Entry()
	s := worker.Call(wb, hold, []*ir.Instr{worker.Const(wb, reuseDepth, p1)}, p1)
	worker.GStore(wb, sum, worker.Binary(wb, ir.Add, worker.GLoad(wb, sum, p1), s, p1), p1)
	worker.GoExit(wb, worker.Const(wb, 0, p1), p1)

	churner := p.NewFunc("churner", "p.go", p1)
	cb := churner.Entry()
	x := churner.NewSlot("x", ir.I64, p1)
	churner.Store(cb, x, churner.Call(cb, burn, []*ir.Instr{churner.Const(cb, reuseDepth, p1)}, p1), p1)
	churner.GoSwitch(cb, churner.Const(cb, 0, p1), p1)
	churner.GStore(cb, chk, churner.Binary(cb, ir.Add, churner.GLoad(cb, chk, p1), churner.Load(cb, x, p1), p1), p1)
	churner.GoExit(cb, churner.Const(cb, 0, p1), p1)

	f := main
	arr := f.NewSlot("arr", ir.Ptr, p1)
	b := f.Entry()
	f.Store(b, arr, f.Alloc(b, f.Const(b, 8*(reuseWorkers+reuseChurners), p1), p1), p1)
	start := func(b *ir.Block, g *ir.Func, idx *ir.Instr) *ir.Block {
		h := f.GoNew(b, g, p1)
		f.StM(b, f.Load(b, arr, p1), f.Binary(b, ir.Mul, idx, f.Const(b, 8, p1), p1), h, p1)
		f.GoSwitch(b, h, p1)
		return b
	}
	resume := func(b *ir.Block, idx *ir.Instr) *ir.Block {
		off := f.Binary(b, ir.Mul, idx, f.Const(b, 8, p1), p1)
		f.GoSwitch(b, f.LdM(b, ir.I64, f.Load(b, arr, p1), off, p1), p1)
		return b
	}
	plus := func(b *ir.Block, i *ir.Instr, k int64) *ir.Instr {
		return f.Binary(b, ir.Add, i, f.Const(b, k, p1), p1)
	}
	b = loop(f, b, reuseRounds, func(b *ir.Block, _ *ir.Instr) *ir.Block {
		b = loop(f, b, reuseWorkers, func(b *ir.Block, i *ir.Instr) *ir.Block { return start(b, worker, i) })
		b = loop(f, b, reuseChurners, func(b *ir.Block, i *ir.Instr) *ir.Block {
			return start(b, churner, plus(b, i, reuseWorkers))
		})
		b = loop(f, b, reuseChurners, func(b *ir.Block, i *ir.Instr) *ir.Block {
			return resume(b, plus(b, i, reuseWorkers))
		})
		f.Sys(b, ir.SysGC, ir.NoType, p1)
		b = loop(f, b, 200, func(b *ir.Block, _ *ir.Instr) *ir.Block {
			f.Alloc(b, f.Const(b, 256, p1), p1)
			return b
		})
		f.Sys(b, ir.SysGC, ir.NoType, p1)
		return loop(f, b, reuseWorkers, func(b *ir.Block, i *ir.Instr) *ir.Block { return resume(b, i) })
	})
	f.Println(b, []*ir.Instr{f.GLoad(b, sum, p1), f.GLoad(b, chk, p1)}, p1)
	f.Ret(b, p1)
	return p
}

func stackReuseWant() string {
	tri := int64(reuseDepth * (reuseDepth + 1) / 2)
	return fmt.Sprintln(reuseRounds*reuseWorkers*tri, reuseRounds*reuseChurners*tri)
}

// TestGoroutineStackReuse runs stackReuseProgram in the interpreter and
// natively with every backend variant, with and without AETHER_GCSTRESS.
func TestGoroutineStackReuse(t *testing.T) {
	want := stackReuseWant()
	var got bytes.Buffer
	if code, err := interp.Run(stackReuseProgram(), &got); err != nil || code != 0 || got.String() != want {
		t.Fatalf("interpreter: exit %d, %v, output %q, want %q", code, err, got.String(), want)
	}
	rt := runtimeFiles()
	for _, v := range memVariants {
		exe := buildVariant(t, stackReuseProgram(), v, rt)
		for _, env := range [][]string{nil, stressEnv} {
			if out, code := executeEnv(t, exe, env); code != 0 || out != want {
				t.Errorf("%s %v: exit %d, output %q, want %q", v.name, env, code, out, want)
			}
		}
	}
}

const releaseCall = "\tcall\taether.gorelease\t# idle goroutine stacks (D-062)\n"

// releaseLiveAsm releases, like aether.gorelease, the slots of every live
// goroutine that is not running: the defect TestGoroutineStackReuse must
// catch.
const releaseLiveAsm = `	.text
	.globl	test.releaselive
test.releaselive:
	movq	aether.gregion(%rip), %r9
	testq	%r9, %r9
	jz	9f
	movq	aether.gused(%rip), %r10
	addq	$0x4000000-64, %r9
1:	testq	%r10, %r10
	jz	9f
	cmpq	$1, 8(%r9)
	jne	2f
	cmpq	aether.gcur(%rip), %r9
	je	2f
	leaq	64-0x4000000(%r9), %rdi
	movl	$0x4000000-4096, %esi
	movl	$4, %edx
	movl	$28, %eax
	syscall
2:	addq	$0x4000000, %r9
	decq	%r10
	jmp	1b
9:	ret
	.section	.note.GNU-stack,"",@progbits
`

// TestGoroutineStackReuseControl is the negative control of
// TestGoroutineStackReuse: with collections releasing the stacks of live,
// suspended goroutines instead of free slots, stackReuseProgram must fail.
func TestGoroutineStackReuseControl(t *testing.T) {
	rt := runtimeFiles()
	heap := string(rt["heap.s"])
	if strings.Count(heap, releaseCall) != 1 {
		t.Fatalf("heap.s has %d lines %q, want 1", strings.Count(heap, releaseCall), releaseCall)
	}
	rt["heap.s"] = []byte(strings.Replace(heap, releaseCall, "\tcall\ttest.releaselive\n", 1))
	rt["zz_control.s"] = []byte(releaseLiveAsm)
	want := stackReuseWant()
	for _, v := range memVariants {
		exe := buildVariant(t, stackReuseProgram(), v, rt)
		// The defect ends the program with SIGSEGV. Where the kernel
		// pipes core dumps to a handler (WSL), the dump of the runtime's
		// reservations takes minutes, regardless of RLIMIT_CORE, so a run
		// killed at the timeout also counts as failing.
		var stderr bytes.Buffer
		cmd := commandTimeout(t, controlTimeout, exe)
		cmd.Env = []string{}
		cmd.Stderr = &stderr
		err := cmd.Run()
		switch {
		case err == nil && stderr.String() == want:
			t.Errorf("%s: the program ran correctly with live stacks released", v.name)
		case cmd.timedOut(err):
			t.Logf("%s: killed at the %v timeout", v.name, controlTimeout)
		default:
			t.Logf("%s: %v, output %.60q", v.name, err, stderr.String())
		}
	}
}

// controlTimeout bounds a negative control's run, which normally takes
// well under a second.
const controlTimeout = 5 * time.Second

// The shape of stackRSSProgram: rssGoroutines goroutines, each touching
// about 1 MiB of stack, then rssObjects heap objects of 4 KiB, about as
// much, all live at the end.
const (
	rssGoroutines = 96
	rssDepth      = 256
	rssFrame      = 4096
	rssObjects    = rssGoroutines << 8
	// rssBound is between the peak with the stacks released before the
	// heap grows (about 100 MiB) and without (about 200 MiB).
	rssBound = 150 << 20
)

// stackRSSProgram makes rssGoroutines goroutines live at once, each having
// recursed rssDepth levels of rssFrame bytes, ends them all, collects
// twice (the second collection finds their slots free for a whole cycle),
// and then builds a list of rssObjects objects of 4 KiB.
func stackRSSProgram() *ir.Program {
	p := &ir.Program{}
	main := p.NewFunc("main", "p.go", p1)
	sum := p.NewGlobal("sum", ir.I64, "p.go", p1)
	deep := deepFunc(p, "deep", rssFrame, false)
	g := p.NewFunc("g", "p.go", p1)
	gb := g.Entry()
	s := g.Call(gb, deep, []*ir.Instr{g.Const(gb, rssDepth, p1)}, p1)
	g.GStore(gb, sum, g.Binary(gb, ir.Add, g.GLoad(gb, sum, p1), s, p1), p1)
	g.GoSwitch(gb, g.Const(gb, 0, p1), p1)
	g.GoExit(gb, g.Const(gb, 0, p1), p1)

	f := main
	arr, list, n := f.NewSlot("arr", ir.Ptr, p1), f.NewSlot("list", ir.Ptr, p1), f.NewSlot("n", ir.I64, p1)
	b := f.Entry()
	f.Store(b, arr, f.Alloc(b, f.Const(b, 8*rssGoroutines, p1), p1), p1)
	f.Store(b, list, f.TypedConst(b, ir.Ptr, 0, p1), p1)
	b = loop(f, b, rssGoroutines, func(b *ir.Block, i *ir.Instr) *ir.Block {
		h := f.GoNew(b, g, p1)
		f.StM(b, f.Load(b, arr, p1), f.Binary(b, ir.Mul, i, f.Const(b, 8, p1), p1), h, p1)
		f.GoSwitch(b, h, p1)
		return b
	})
	b = loop(f, b, rssGoroutines, func(b *ir.Block, i *ir.Instr) *ir.Block {
		off := f.Binary(b, ir.Mul, i, f.Const(b, 8, p1), p1)
		f.GoSwitch(b, f.LdM(b, ir.I64, f.Load(b, arr, p1), off, p1), p1)
		return b
	})
	f.Sys(b, ir.SysGC, ir.NoType, p1)
	f.Sys(b, ir.SysGC, ir.NoType, p1)
	b = loop(f, b, rssObjects, func(b *ir.Block, _ *ir.Instr) *ir.Block {
		o := f.Alloc(b, f.Const(b, 4088, p1), p1)
		f.StM(b, o, f.Const(b, 0, p1), f.Load(b, list, p1), p1)
		f.Store(b, list, o, p1)
		return b
	})
	f.Store(b, n, f.Const(b, 0, p1), p1)
	head, body, done := f.NewBlock(), f.NewBlock(), f.NewBlock()
	f.Jump(b, head, p1)
	f.Branch(head, f.Compare(head, ir.Ne, f.Load(head, list, p1), f.TypedConst(head, ir.Ptr, 0, p1), p1), body, done, p1)
	f.Store(body, list, f.LdM(body, ir.Ptr, f.Load(body, list, p1), f.Const(body, 0, p1), p1), p1)
	f.Store(body, n, f.Binary(body, ir.Add, f.Load(body, n, p1), f.Const(body, 1, p1), p1), p1)
	f.Jump(body, head, p1)
	f.Println(done, []*ir.Instr{f.GLoad(done, sum, p1), f.Load(done, n, p1)}, p1)
	f.Ret(done, p1)
	return p
}

// peakRSS runs exe in a fresh process of this test binary
// (TestStackRSSHelper), so that the peak counts none of this process's
// memory, and returns its output and peak resident memory in bytes.
func peakRSS(t *testing.T, exe string) (string, int64) {
	t.Helper()
	out, rss, _ := usage(t, exe)
	return out, rss
}

// usage is peakRSS that also returns the process's minor page faults.
func usage(t *testing.T, exe string) (string, int64, int64) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := command(t, os.Args[0], "-test.run=^TestStackRSSHelper$")
	cmd.Env = append(os.Environ(), "AETHER_STACKRSS_EXE="+exe)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		cmd.checkTimeout(t, err)
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	var rss, minflt int64
	if _, err := fmt.Sscanf(stdout.String(), "maxrss %d minflt %d\n", &rss, &minflt); err != nil {
		t.Fatalf("helper output %q: %v", stdout.String(), err)
	}
	return stderr.String(), rss, minflt
}

// TestStackRSSHelper, run by peakRSS in a fresh process, runs the
// executable named by AETHER_STACKRSS_EXE, copies its stderr, and writes
// its peak resident memory in bytes and its minor page faults to stdout.
func TestStackRSSHelper(t *testing.T) {
	exe := os.Getenv("AETHER_STACKRSS_EXE")
	if exe == "" {
		t.Skip("run by peakRSS")
	}
	cmd := command(t, exe)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	ru := cmd.ProcessState.SysUsage().(*syscall.Rusage)
	fmt.Printf("maxrss %d minflt %d\n", maxRSS(cmd.ProcessState), ru.Minflt)
}

// maxRSS returns the peak resident memory, in bytes, of an ended process.
func maxRSS(ps *os.ProcessState) int64 {
	return ps.SysUsage().(*syscall.Rusage).Maxrss << 10
}

// TestGoroutineStackRelease checks that the stacks of ended goroutines are
// released once free for a whole cycle: stackRSSProgram's peak resident
// memory stays below rssBound. Its negative control, without the release,
// must exceed it.
func TestGoroutineStackRelease(t *testing.T) {
	want := fmt.Sprintln(rssGoroutines*rssDepth*(rssDepth+1)/2, rssObjects)
	v := memVariants[len(memVariants)-1]
	rt := runtimeFiles()
	exe := buildVariant(t, stackRSSProgram(), v, rt)
	out, rss := peakRSS(t, exe)
	t.Logf("peak resident memory %d KiB", rss>>10)
	if out != want {
		t.Errorf("output %q, want %q", out, want)
	}
	if rss > rssBound {
		t.Errorf("peak resident memory %d bytes, above the bound %d", rss, rssBound)
	}

	heap := string(rt["heap.s"])
	if strings.Count(heap, releaseCall) != 1 {
		t.Fatalf("heap.s has %d lines %q, want 1", strings.Count(heap, releaseCall), releaseCall)
	}
	rt["heap.s"] = []byte(strings.Replace(heap, releaseCall, "", 1))
	exe = buildVariant(t, stackRSSProgram(), v, rt)
	out, rss = peakRSS(t, exe)
	t.Logf("control, without the release: peak resident memory %d KiB", rss>>10)
	if out != want {
		t.Errorf("control: output %q, want %q", out, want)
	}
	if rss <= rssBound {
		t.Errorf("control: peak resident memory %d bytes, not above the bound %d without the release", rss, rssBound)
	}
}
