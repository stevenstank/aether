package amd64

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/stevenstank/aether/internal/ir"
)

// Tests of D-063: a collection keeps the lowest free heap pages, up to the
// new .Lnextgc, zeroing those it freed, and releases the others; until
// then the pages it freed are .Lfreed in the page table.

// reuseSizes are the sizes pageReuseProgram allocates, of every kind: small
// objects of several classes, of the largest class, and large objects of
// one to five pages.
var reuseSizes = []int64{8, 40, 248, 1000, 4088, 8184, 16376, 24568, 40952}

const (
	pageRounds = 6
	// pageKindBytes is about how many bytes of each size a round
	// allocates: 9 sizes of 640 KiB, more than the 4 MiB minimum budget,
	// so that some freed pages are released without AETHER_GCSTRESS too.
	pageKindBytes = 640 << 10
	pageFill      = 0x5a5a5a5a5a5a5a5a
)

// pageReuseProgram checks that every page the allocator reuses is zero,
// whatever kind of object it held. Each round, a function of its own,
// allocates objects of every size in reuseSizes, starting with a different
// one each round, ORs every word of each new object into acc before
// filling it with pageFill, keeps them all live, and returns; main then
// collects, so that the next round reuses their pages for other kinds.
// (A round's frame is gone when main collects: stale words in it would
// keep the objects alive.) It prints acc, which must be 0, the sum of each
// object's last word minus pageFill, read back at the round's end, which
// must be 0, and the objects' count.
func pageReuseProgram() (*ir.Program, string) {
	p := &ir.Program{}
	main := p.NewFunc("main", "p.go", p1)
	acc, diff, count := p.NewGlobal("acc", ir.I64, "p.go", p1), p.NewGlobal("diff", ir.I64, "p.go", p1), p.NewGlobal("count", ir.I64, "p.go", p1)
	mb := main.Entry()
	var objects int64
	for r := range pageRounds {
		f := p.NewFunc(fmt.Sprintf("round%d", r), "p.go", p1)
		arr, o := f.NewSlot("arr", ir.Ptr, p1), f.NewSlot("o", ir.Ptr, p1)
		b := f.Entry()
		var n int64
		for _, size := range reuseSizes {
			n += pageKindBytes / size
		}
		f.Store(b, arr, f.Alloc(b, f.Const(b, 8*n, p1), p1), p1)
		at := int64(0)
		for k := range reuseSizes {
			size := reuseSizes[(r+k)%len(reuseSizes)]
			words, base := size/8, at
			at += pageKindBytes / size
			b = loop(f, b, pageKindBytes/size, func(b *ir.Block, i *ir.Instr) *ir.Block {
				f.Store(b, o, f.Alloc(b, f.Const(b, size, p1), p1), p1)
				slot := f.Binary(b, ir.Mul, f.Binary(b, ir.Add, i, f.Const(b, base, p1), p1), f.Const(b, 8, p1), p1)
				f.StM(b, f.Load(b, arr, p1), slot, f.Load(b, o, p1), p1)
				f.GStore(b, count, f.Binary(b, ir.Add, f.GLoad(b, count, p1), f.Const(b, 1, p1), p1), p1)
				return loop(f, b, words, func(b *ir.Block, j *ir.Instr) *ir.Block {
					off := f.Binary(b, ir.Mul, j, f.Const(b, 8, p1), p1)
					w := f.LdM(b, ir.I64, f.Load(b, o, p1), off, p1)
					f.GStore(b, acc, f.Binary(b, ir.Or, f.GLoad(b, acc, p1), w, p1), p1)
					f.StM(b, f.Load(b, o, p1), off, f.Const(b, pageFill, p1), p1)
					return b
				})
			})
			b = loop(f, b, pageKindBytes/size, func(b *ir.Block, i *ir.Instr) *ir.Block {
				slot := f.Binary(b, ir.Mul, f.Binary(b, ir.Add, i, f.Const(b, base, p1), p1), f.Const(b, 8, p1), p1)
				w := f.LdM(b, ir.I64, f.LdM(b, ir.Ptr, f.Load(b, arr, p1), slot, p1), f.Const(b, size-8, p1), p1)
				d := f.Binary(b, ir.Sub, w, f.Const(b, pageFill, p1), p1)
				f.GStore(b, diff, f.Binary(b, ir.Add, f.GLoad(b, diff, p1), d, p1), p1)
				return b
			})
		}
		f.Ret(b, p1)
		objects += n
		main.Call(mb, f, nil, p1)
		main.Sys(mb, ir.SysGC, ir.NoType, p1)
	}
	main.Println(mb, []*ir.Instr{main.GLoad(mb, acc, p1), main.GLoad(mb, diff, p1), main.GLoad(mb, count, p1)}, p1)
	main.Ret(mb, p1)
	return p, fmt.Sprintln(0, 0, objects)
}

// TestHeapPageReuse runs pageReuseProgram natively with every backend
// variant, with and without AETHER_GCSTRESS, under which the collector
// also poisons the pages it frees and checks those it keeps.
func TestHeapPageReuse(t *testing.T) {
	rt := runtimeFiles()
	for _, v := range memVariants {
		prog, want := pageReuseProgram()
		exe := buildVariant(t, prog, v, rt)
		for _, env := range [][]string{nil, stressEnv} {
			if out, code := executeEnv(t, exe, env); code != 0 || out != want {
				t.Errorf("%s %v: exit %d, output %q, want %q", v.name, env, code, out, want)
			}
		}
	}
}

// patchHeap returns the runtime with each old string of heap.s, which must
// occur exactly once, replaced by its new string.
func patchHeap(t *testing.T, pairs ...string) map[string][]byte {
	t.Helper()
	rt := runtimeFiles()
	heap := string(rt["heap.s"])
	for i := 0; i < len(pairs); i += 2 {
		if n := strings.Count(heap, pairs[i]); n != 1 {
			t.Fatalf("heap.s has %d of %q, want 1", n, pairs[i])
		}
		heap = strings.Replace(heap, pairs[i], pairs[i+1], 1)
	}
	rt["heap.s"] = []byte(heap)
	return rt
}

// runControl runs exe, a negative control's, with env and the bound
// controlTimeout, and returns its stderr and its exit code, -1 if killed
// at the timeout (see TestGoroutineStackReuseControl).
func runControl(t *testing.T, exe string, env []string) (string, int) {
	t.Helper()
	var stderr bytes.Buffer
	cmd := commandTimeout(t, controlTimeout, exe)
	cmd.Env = append([]string{}, env...)
	cmd.Stderr = &stderr
	err := cmd.Run()
	switch {
	case err == nil:
		return stderr.String(), 0
	case cmd.timedOut(err):
		return stderr.String(), -1
	}
	return stderr.String(), cmd.ProcessState.ExitCode()
}

const (
	zeroing   = "\tmovq\t%r8, %rdi\t\t# zeroed\n\tmovl\t$.Lpage/8, %ecx\n\txorl\t%eax, %eax\n\trep stosq\n"
	freeEntry = "2:\tmovq\t$0, (%rbx,%r12,8)\n"
	released  = "5:\ttestq\t%rbp, %rbp\t\t# released\n"
	budget    = "\tmovq\t%rax, %r14\t\t# the budget, in pages\n"
	badPage   = "fatal error: aether: bad free page\n"
)

// TestHeapPageReuseControl is the negative control of TestHeapPageReuse:
// with the pages kept not zeroed, pageReuseProgram must give a wrong
// output or fail without AETHER_GCSTRESS, and the stress check must end it
// with its message.
func TestHeapPageReuseControl(t *testing.T) {
	rt := patchHeap(t, zeroing, "")
	prog, want := pageReuseProgram()
	exe := buildVariant(t, prog, memVariants[len(memVariants)-1], rt)
	if out, code := runControl(t, exe, nil); code == 0 && out == want {
		t.Errorf("the program ran correctly with kept pages not zeroed")
	} else {
		t.Logf("exit %d, output %.60q", code, out)
	}
	if out, code := runControl(t, exe, stressEnv); code != 2 || out != badPage {
		t.Errorf("under stress: exit %d, output %q, want exit 2, %q", code, out, badPage)
	}
}

// TestHeapPageSentinelControl checks the stress check of the page table:
// with the pages kept left .Lfreed, it must end pageReuseProgram with its
// message.
func TestHeapPageSentinelControl(t *testing.T) {
	rt := patchHeap(t, freeEntry, "2:\n", released, "5:\tmovq\t$0, (%rbx,%r12,8)\n"+released[3:])
	prog, _ := pageReuseProgram()
	exe := buildVariant(t, prog, memVariants[len(memVariants)-1], rt)
	if out, code := runControl(t, exe, stressEnv); code != 2 || out != badPage {
		t.Errorf("exit %d, output %q, want exit 2, %q", code, out, badPage)
	}
}

// The shape of churnProgram: churnCycles cycles, each allocating
// churnObjects one-page objects, 1 MiB, all dropped by its collection.
const (
	churnCycles  = 400
	churnObjects = 128
	// churnFaultBound is between the minor faults with the pages kept
	// (about a thousand) and with every freed page released, which the
	// next cycle faults in again: two 4 KiB pages for each object of
	// each cycle, about 100,000.
	churnFaultBound = 20000
)

// churnProgram allocates churnObjects objects of one page, holds them in
// an array, drops them, and collects, churnCycles times; it prints the
// number of objects.
func churnProgram() (*ir.Program, string) {
	p := &ir.Program{}
	f := p.NewFunc("main", "p.go", p1)
	arr, n := f.NewSlot("arr", ir.Ptr, p1), f.NewSlot("n", ir.I64, p1)
	b := f.Entry()
	f.Store(b, n, f.Const(b, 0, p1), p1)
	b = loop(f, b, churnCycles, func(b *ir.Block, _ *ir.Instr) *ir.Block {
		f.Store(b, arr, f.Alloc(b, f.Const(b, 8*churnObjects, p1), p1), p1)
		b = loop(f, b, churnObjects, func(b *ir.Block, i *ir.Instr) *ir.Block {
			o := f.Alloc(b, f.Const(b, 8184, p1), p1)
			f.StM(b, o, f.Const(b, 4096, p1), i, p1)
			f.StM(b, f.Load(b, arr, p1), f.Binary(b, ir.Mul, i, f.Const(b, 8, p1), p1), o, p1)
			f.Store(b, n, f.Binary(b, ir.Add, f.Load(b, n, p1), f.Const(b, 1, p1), p1), p1)
			return b
		})
		f.Store(b, arr, f.TypedConst(b, ir.Ptr, 0, p1), p1)
		f.Sys(b, ir.SysGC, ir.NoType, p1)
		return b
	})
	f.Println(b, []*ir.Instr{f.Load(b, n, p1)}, p1)
	f.Ret(b, p1)
	return p, fmt.Sprintln(churnCycles * churnObjects)
}

// TestHeapPageRetention checks that freed pages within the budget are
// kept: churnProgram's minor faults stay below churnFaultBound. Its
// negative control, with a budget of 0, must exceed it.
func TestHeapPageRetention(t *testing.T) {
	v := memVariants[len(memVariants)-1]
	for _, control := range []bool{false, true} {
		rt := runtimeFiles()
		if control {
			rt = patchHeap(t, budget, "\txorl\t%r14d, %r14d\n")
		}
		prog, want := churnProgram()
		out, _, faults := usage(t, buildVariant(t, prog, v, rt))
		t.Logf("control %v: %d minor faults", control, faults)
		if out != want {
			t.Errorf("control %v: output %q, want %q", control, out, want)
		}
		if !control && faults > churnFaultBound {
			t.Errorf("%d minor faults, above the bound %d", faults, churnFaultBound)
		}
		if control && faults <= churnFaultBound {
			t.Errorf("control: %d minor faults, not above the bound %d with nothing kept", faults, churnFaultBound)
		}
	}
}

// dropProgram builds a list of rssObjects objects of 4 KiB, about 96 MiB,
// counts it, drops it, and collects: what it frees beyond the budget, 4
// MiB, is released. Then rssGoroutines goroutines are live at once, each
// having recursed rssDepth levels of rssFrame bytes, about as much. It
// prints the goroutines' sum and the list's length.
func dropProgram() (*ir.Program, string) {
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
	f.Store(b, list, f.TypedConst(b, ir.Ptr, 0, p1), p1)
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
	b = done
	f.Sys(b, ir.SysGC, ir.NoType, p1)
	f.Store(b, arr, f.Alloc(b, f.Const(b, 8*rssGoroutines, p1), p1), p1)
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
	f.Println(b, []*ir.Instr{f.GLoad(b, sum, p1), f.Load(b, n, p1)}, p1)
	f.Ret(b, p1)
	return p, fmt.Sprintln(rssGoroutines*rssDepth*(rssDepth+1)/2, rssObjects)
}

// TestHeapPageRelease checks that the free pages beyond the budget are
// released when the live heap drops: dropProgram's peak resident memory
// stays below rssBound, the stacks reusing the memory the list released.
// Its negative control, keeping every free page, must exceed it.
func TestHeapPageRelease(t *testing.T) {
	v := memVariants[len(memVariants)-1]
	for _, control := range []bool{false, true} {
		rt := runtimeFiles()
		if control {
			rt = patchHeap(t, budget, "\tmovq\t$-1, %r14\n")
		}
		prog, want := dropProgram()
		out, rss, _ := usage(t, buildVariant(t, prog, v, rt))
		t.Logf("control %v: peak resident memory %d KiB", control, rss>>10)
		if out != want {
			t.Errorf("control %v: output %q, want %q", control, out, want)
		}
		if !control && rss > rssBound {
			t.Errorf("peak resident memory %d bytes, above the bound %d", rss, rssBound)
		}
		if control && rss <= rssBound {
			t.Errorf("control: peak resident memory %d bytes, not above the bound %d keeping every free page", rss, rssBound)
		}
	}
}

// The shape of doublingProgram: growSteps arrays, from growFirst bytes,
// each twice the last.
const (
	growSteps = 10
	growFirst = 64 << 10
	// growBound is between the peak resident memory with the pages kept
	// released when the heap grows (the last two arrays, 48 MiB, and a
	// little more) and without (the older arrays kept too, about 64 MiB).
	growBound = 56 << 20
	shedCall  = "\tcall\t.Lshed\t\t\t# the heap grows past the pages kept\n"
)

// doublingProgram grows an array as a map's index does: each step, a
// function of its own, allocates an array twice the size of the current
// one, held in the global cur, checks that one word of each 4 KiB of it is
// zero and writes it, and drops the old one; main collects after each
// step. Every new array is larger than all the free pages below it, so
// the heap grows past those the collection kept. It prints the OR of the
// words read, which must be 0, and the sum of the values written.
func doublingProgram() (*ir.Program, string) {
	p := &ir.Program{}
	main := p.NewFunc("main", "p.go", p1)
	cur, acc, sum := p.NewGlobal("cur", ir.Ptr, "p.go", p1), p.NewGlobal("acc", ir.I64, "p.go", p1), p.NewGlobal("sum", ir.I64, "p.go", p1)
	mb := main.Entry()
	var want int64
	for k := range growSteps {
		size := int64(growFirst) << k
		f := p.NewFunc(fmt.Sprintf("grow%d", k), "p.go", p1)
		b := f.Entry()
		f.GStore(b, cur, f.Alloc(b, f.Const(b, size-8, p1), p1), p1)
		b = loop(f, b, size/4096-1, func(b *ir.Block, i *ir.Instr) *ir.Block {
			off := f.Binary(b, ir.Mul, i, f.Const(b, 4096, p1), p1)
			w := f.LdM(b, ir.I64, f.GLoad(b, cur, p1), off, p1)
			f.GStore(b, acc, f.Binary(b, ir.Or, f.GLoad(b, acc, p1), w, p1), p1)
			f.StM(b, f.GLoad(b, cur, p1), off, i, p1)
			f.GStore(b, sum, f.Binary(b, ir.Add, f.GLoad(b, sum, p1), i, p1), p1)
			return b
		})
		f.Ret(b, p1)
		n := size/4096 - 1
		want += n * (n - 1) / 2
		main.Call(mb, f, nil, p1)
		main.Sys(mb, ir.SysGC, ir.NoType, p1)
	}
	main.Println(mb, []*ir.Instr{main.GLoad(mb, acc, p1), main.GLoad(mb, sum, p1)}, p1)
	main.Ret(mb, p1)
	return p, fmt.Sprintln(0, want)
}

// TestHeapGrowthRelease checks that the pages a collection kept are
// released when the heap grows past them: doublingProgram gives its output
// with every backend variant, with and without AETHER_GCSTRESS, and its
// peak resident memory stays below growBound. Its negative control,
// without the release, must exceed it.
func TestHeapGrowthRelease(t *testing.T) {
	rt := runtimeFiles()
	for _, v := range memVariants {
		prog, want := doublingProgram()
		exe := buildVariant(t, prog, v, rt)
		for _, env := range [][]string{nil, stressEnv} {
			if out, code := executeEnv(t, exe, env); code != 0 || out != want {
				t.Errorf("%s %v: exit %d, output %q, want %q", v.name, env, code, out, want)
			}
		}
	}
	v := memVariants[len(memVariants)-1]
	for _, control := range []bool{false, true} {
		rt := runtimeFiles()
		if control {
			rt = patchHeap(t, shedCall, "")
		}
		prog, want := doublingProgram()
		out, rss, _ := usage(t, buildVariant(t, prog, v, rt))
		t.Logf("control %v: peak resident memory %d KiB", control, rss>>10)
		if out != want {
			t.Errorf("control %v: output %q, want %q", control, out, want)
		}
		if !control && rss > growBound {
			t.Errorf("peak resident memory %d bytes, above the bound %d", rss, growBound)
		}
		if control && rss <= growBound {
			t.Errorf("control: peak resident memory %d bytes, not above the bound %d without the release", rss, growBound)
		}
	}
}
