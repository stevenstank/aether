package opt

import (
	"errors"

	"github.com/stevenstank/aether/internal/ir"
)

// NilChecks replaces each comparison of a Ptr with nil (Eq or Ne with a
// Const 0 Ptr, either way round) by its constant result where the pointer
// is provably not nil (D-068), so that Fold then removes the branch and the
// panic it guards. f must be in SSA form and well formed; it reports
// whether it changed f. Nothing that could panic is removed, and no
// instruction moves, so panics keep their order.
//
// A pointer is proved not nil only from:
//   - provenance, everywhere: the Ptr of an Alloc (a zero-size one is the
//     runtime's zerobase), an Addr, a Str, or a FuncAddr; a PAdd of a
//     pointer not nil (PAdd's precondition keeps the result in the same
//     object, or it is its operand); and a phi all of whose values are not
//     nil, as the greatest fixed point, so a loop's phi of such values
//     qualifies;
//   - a dominating comparison of the same value: where a branch on p == nil
//     (or p != nil) continues at a block for p not nil, and that block's
//     only predecessor is the branch's block, p is not nil in every block
//     that block dominates.
//
// Nothing is inferred from a load, a call's result, a parameter, a global,
// an earlier access through the pointer, or a comparison of another value,
// even one derived from the same pointer.
func NilChecks(f *ir.Func) (bool, error) {
	if !f.SSA {
		return false, errors.New("nilchecks: func " + f.Name + " is not in SSA form")
	}
	nonNil := provenNonNil(f)
	d := ir.Dominators(f)

	// The facts of dominating comparisons: p is not nil in the blocks
	// dominated by each of its blocks.
	facts := map[*ir.Instr][]*ir.Block{}
	for _, b := range f.Blocks {
		t := b.Instrs[len(b.Instrs)-1]
		if t.Op != ir.Branch || !d.Reachable(b) {
			continue
		}
		p, eq, ok := nilCompare(t.Args[0])
		if !ok {
			continue
		}
		then, els := t.Targets[0], t.Targets[1]
		if then == els {
			continue
		}
		target := then // p != nil
		if eq {
			target = els
		}
		if preds := d.Preds(target); len(preds) == 1 && preds[0] == b {
			facts[p] = append(facts[p], target)
		}
	}

	changed := false
	for _, b := range f.Blocks {
		if !d.Reachable(b) {
			continue
		}
		for _, in := range b.Instrs {
			p, eq, ok := nilCompare(in)
			if !ok {
				continue
			}
			proved := nonNil[p]
			for _, t := range facts[p] {
				proved = proved || d.Dominates(t, b)
			}
			if !proved {
				continue
			}
			v := int64(0) // p == nil is false
			if !eq {
				v = 1
			}
			in.Op, in.Args, in.Const = ir.Const, nil, v
			changed = true
		}
	}
	return changed, nil
}

// nilCompare reports whether in compares a Ptr p with nil, and whether
// for equality.
func nilCompare(in *ir.Instr) (p *ir.Instr, eq, ok bool) {
	if in.Op != ir.Eq && in.Op != ir.Ne || len(in.Args) != 2 {
		return nil, false, false
	}
	isNil := func(x *ir.Instr) bool { return x.Op == ir.Const && x.Type == ir.Ptr && x.Const == 0 }
	x, y := in.Args[0], in.Args[1]
	if x.Type != ir.Ptr {
		return nil, false, false
	}
	switch {
	case isNil(y) && !isNil(x):
		p = x
	case isNil(x) && !isNil(y):
		p = y
	default:
		return nil, false, false
	}
	return p, in.Op == ir.Eq, true
}

// provenNonNil returns the Ptr values of f not nil by provenance alone.
func provenNonNil(f *ir.Func) map[*ir.Instr]bool {
	nonNil := map[*ir.Instr]bool{}
	var derived []*ir.Instr // the PAdds and phis, assumed not nil at first
	for _, b := range f.Blocks {
		for _, in := range b.Instrs {
			if in.Type != ir.Ptr {
				continue
			}
			switch in.Op {
			case ir.Alloc, ir.Addr, ir.Str, ir.FuncAddr:
				nonNil[in] = true
			case ir.PAdd, ir.Phi:
				nonNil[in] = true
				derived = append(derived, in)
			}
		}
	}
	// Demote until nothing changes: a PAdd of a pointer that may be nil, a
	// phi with a value that may be.
	for changed := true; changed; {
		changed = false
		for _, in := range derived {
			if !nonNil[in] {
				continue
			}
			args := in.Args
			if in.Op == ir.PAdd {
				args = args[:1]
			}
			for _, a := range args {
				if !nonNil[a] {
					nonNil[in] = false
					changed = true
					break
				}
			}
		}
	}
	return nonNil
}
