package opt

import (
	"cmp"
	"slices"

	"github.com/stevenstank/aether/internal/ir"
)

// The inliner's budgets (D-066). They are not limits of correctness: they
// were set by measuring the workloads of benchmarks/2026-12-01-gc (their
// executed instructions) and the size of programs importing fmt and
// encoding/json.
const (
	// InlineCost is the largest cost (inlineCost) of a callee inlined at a
	// call in a loop. Above 60, no workload ran fewer instructions.
	InlineCost = 60
	// InlineColdCost is the largest elsewhere. Inlining everywhere at 60
	// made the fmt program's code 42% larger, at 20 28%, for the same
	// executed instructions within 5%; at 15, 26%, but the scheduler's
	// calls, outside loops, ran up to 24% more instructions.
	InlineColdCost = 20
	// InlineMaxValues bounds the values of a function after inlining, well
	// below the allocator's 2,000 (D-027), past which a function gets no
	// registers, so that D-064's split copies still fit.
	InlineMaxValues = 1200
	// InlineMemBytes bounds the bytes of local memory objects a callee may
	// bring, and the total a recursive function may gain, whose frame is
	// on the stack once per level of recursion.
	InlineMemBytes = 256
)

// Inline inlines calls in the functions of prog in SSA form (D-066), then
// folds and removes dead code (Fold, DCE) in each one changed. Functions
// are visited callees first, by the strongly connected components of the
// direct calls, so each callee is inlined as it will be emitted, itself
// with its calls inlined.
//
// A Call is inlined if its callee is in SSA form, returns, is not
// recursive (in a cyclic component: so no recursion is ever unrolled, and a
// recursive function keeps its stack check at each level), costs at most
// InlineCost if the call is in a loop of the caller (on a cycle of its
// blocks) and InlineColdCost if not, and brings at most InlineMemBytes of
// memory objects; and if the caller
// stays within InlineMaxValues and, when recursive, gains at most
// InlineMemBytes in all. Indirect calls are not inlined. Only the calls
// in a function before it is visited are candidates: the calls an inlined
// body brings were already considered in its callee.
//
// Inline reports the number of calls inlined.
func Inline(prog *ir.Program) (int, error) {
	n := 0
	recursive := map[*ir.Func]bool{} // the functions of cyclic components
	for _, scc := range callSCCs(prog) {
		if len(scc) > 1 || calls(scc[0], scc[0]) {
			for _, f := range scc {
				recursive[f] = true
			}
		}
		for _, f := range scc {
			if !f.SSA {
				continue
			}
			k, err := inlineCalls(f, recursive)
			if err != nil {
				return n, err
			}
			if k == 0 {
				continue
			}
			n += k
			if _, err := Fold(f); err != nil {
				return n, err
			}
			if _, err := DCE(f); err != nil {
				return n, err
			}
		}
	}
	return n, nil
}

// inlineCalls inlines the calls of f that Inline allows; recursive holds
// the functions of cyclic components visited so far, f's included.
func inlineCalls(f *ir.Func, recursive map[*ir.Func]bool) (int, error) {
	var sites []*ir.Instr
	hot := map[*ir.Instr]bool{}
	cyclic := inCycle(f)
	values := 0
	for _, b := range f.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.Call {
				sites = append(sites, in)
				hot[in] = cyclic[b.ID]
			}
			if in.Type != ir.NoType {
				values++
			}
		}
	}
	n := 0
	var memBytes int64
	for _, call := range sites {
		g := call.Callee
		if recursive[g] || !g.SSA {
			continue
		}
		cost, vals, mem, ok := inlineCost(g)
		budget := InlineColdCost
		if hot[call] {
			budget = InlineCost
		}
		if !ok || cost > budget || mem > InlineMemBytes || values+vals > InlineMaxValues ||
			recursive[f] && memBytes+mem > InlineMemBytes {
			continue
		}
		b, k := find(f, call)
		if b == nil {
			continue // in a block Fold removed: never the case before it runs
		}
		if err := ir.Inline(f, b, k); err != nil {
			return n, err
		}
		values += vals
		memBytes += mem
		n++
	}
	return n, nil
}

// inlineCost returns the cost of inlining g: the instructions that are
// more than a name for a value (all but Param and Const) or the end of a
// block (Jump, Ret), as an estimate of the code it adds; and the values it
// adds, and the bytes of its memory objects. ok is false if g never
// returns.
func inlineCost(g *ir.Func) (cost, values int, mem int64, ok bool) {
	for _, b := range g.Blocks {
		for _, in := range b.Instrs {
			switch in.Op {
			case ir.Param:
				continue
			case ir.Ret:
				ok = true
			case ir.Const, ir.Jump:
			default:
				cost++
			}
			if in.Type != ir.NoType {
				values++
			}
		}
	}
	for _, m := range g.Mems {
		mem += m.Size
	}
	return cost, values, mem, ok
}

// find returns the block of f holding in and its index there, or nil.
func find(f *ir.Func, in *ir.Instr) (*ir.Block, int) {
	for _, b := range f.Blocks {
		for k, x := range b.Instrs {
			if x == in {
				return b, k
			}
		}
	}
	return nil, -1
}

// calls reports whether f has a Call of g.
func calls(f, g *ir.Func) bool {
	for _, b := range f.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.Call && in.Callee == g {
				return true
			}
		}
	}
	return false
}

// callSCCs returns the strongly connected components of prog's functions
// under direct calls, each callee's before its callers' (Tarjan, 1972). The
// order depends only on the order of the functions and of their
// instructions.
func callSCCs(prog *ir.Program) [][]*ir.Func {
	type node struct {
		index, low int
		onStack    bool
	}
	nodes := map[*ir.Func]*node{}
	order := map[*ir.Func]int{}
	for i, f := range prog.Funcs {
		order[f] = i
	}
	var stack []*ir.Func
	var out [][]*ir.Func
	next := 0
	// An explicit stack of frames: call chains can be long (the standard
	// library's).
	type frame struct {
		f     *ir.Func
		succs []*ir.Func
		i     int
	}
	succs := func(f *ir.Func) []*ir.Func {
		var s []*ir.Func
		for _, b := range f.Blocks {
			for _, in := range b.Instrs {
				if in.Op == ir.Call {
					s = append(s, in.Callee)
				}
			}
		}
		return s
	}
	for _, root := range prog.Funcs {
		if nodes[root] != nil {
			continue
		}
		visit := func(f *ir.Func) frame {
			nodes[f] = &node{index: next, low: next, onStack: true}
			next++
			stack = append(stack, f)
			return frame{f: f, succs: succs(f)}
		}
		work := []frame{visit(root)}
		for len(work) > 0 {
			top := &work[len(work)-1]
			if top.i < len(top.succs) {
				g := top.succs[top.i]
				top.i++
				if ng := nodes[g]; ng == nil {
					work = append(work, visit(g))
				} else if ng.onStack {
					nf := nodes[top.f]
					nf.low = min(nf.low, ng.index)
				}
				continue
			}
			f := top.f
			nf := nodes[f]
			work = work[:len(work)-1]
			if len(work) > 0 {
				np := nodes[work[len(work)-1].f]
				np.low = min(np.low, nf.low)
			}
			if nf.low == nf.index {
				var scc []*ir.Func
				for {
					g := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					nodes[g].onStack = false
					scc = append(scc, g)
					if g == f {
						break
					}
				}
				// In program order, so that the result does not depend
				// on the order of discovery.
				slices.SortFunc(scc, func(a, b *ir.Func) int { return cmp.Compare(order[a], order[b]) })
				out = append(out, scc)
			}
		}
	}
	return out
}

// inCycle reports, by block ID, whether each block of f is on a cycle of
// its control flow: in a loop, reducible or not.
func inCycle(f *ir.Func) []bool {
	n := len(f.Blocks)
	index, low := make([]int, n), make([]int, n)
	for i := range index {
		index[i] = -1
	}
	onStack, cyclic := make([]bool, n), make([]bool, n)
	var stack []int
	next := 0
	type frame struct {
		b     int
		succs []*ir.Block
		i     int
	}
	for root := range n {
		if index[root] >= 0 {
			continue
		}
		visit := func(b int) frame {
			index[b], low[b] = next, next
			next++
			stack = append(stack, b)
			onStack[b] = true
			return frame{b: b, succs: ir.Succs(f.Blocks[b])}
		}
		work := []frame{visit(root)}
		for len(work) > 0 {
			top := &work[len(work)-1]
			if top.i < len(top.succs) {
				s := top.succs[top.i].ID
				top.i++
				if s == top.b {
					cyclic[s] = true
				}
				if index[s] < 0 {
					work = append(work, visit(s))
				} else if onStack[s] {
					low[top.b] = min(low[top.b], index[s])
				}
				continue
			}
			b := top.b
			work = work[:len(work)-1]
			if len(work) > 0 {
				p := work[len(work)-1].b
				low[p] = min(low[p], low[b])
			}
			if low[b] == index[b] {
				var comp []int
				for {
					x := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					onStack[x] = false
					comp = append(comp, x)
					if x == b {
						break
					}
				}
				if len(comp) > 1 {
					for _, x := range comp {
						cyclic[x] = true
					}
				}
			}
		}
	}
	return cyclic
}
