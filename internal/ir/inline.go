package ir

import (
	"errors"
	"fmt"
	"slices"
)

// Inline replaces the Call at index k of block b of f by a copy of its
// callee's body (D-066). f and the callee must be in SSA form and well
// formed, as Verify checks, and the callee must not be f and must return:
// at least one of its blocks ends with Ret. Then the result is well formed
// too.
//
// The copy's params become the call's args, its local memory objects new
// ones of f (each Addr then gives f's instance: one per call of f, which
// no inlined body can tell from its own, since it reads only bytes it
// wrote, D-034), and every instruction takes the call's position, since
// positions are in f's file. The copy's entry joins b, after the
// instructions before the call. Each Ret becomes a jump to the block that
// continues after the call, which holds the rest of b; with a single Ret,
// that block is the Ret's own, so a single-block callee is spliced into b
// with no new block. Where several Rets join, a phi per result merges them.
// The call's value, or each Extract of its tuple, is replaced by its result.
//
// Nothing else changes: every instruction of the callee is copied, in its
// order, Preempts included, and the instructions of f keep theirs, so
// calls, panics, and memory and global accesses keep their order (D-024).
// The blocks of the copy follow b, the continuation after them, and the
// blocks are renumbered in that order.
func Inline(f *Func, b *Block, k int) error {
	if !f.SSA {
		return errors.New("inline: func " + f.Name + " is not in SSA form")
	}
	if k < 0 || k >= len(b.Instrs) || b.Instrs[k].Op != Call {
		return fmt.Errorf("inline: func %s: instruction %d of b%d is not a call", f.Name, k, b.ID)
	}
	call := b.Instrs[k]
	callee := call.Callee
	if callee == f || !callee.SSA {
		return fmt.Errorf("inline: func %s: cannot inline %s", f.Name, callee.Name)
	}
	g := callee.Clone()
	var rets []*Block
	for _, cb := range g.Blocks {
		if t := cb.Instrs[len(cb.Instrs)-1]; t.Op == Ret {
			rets = append(rets, cb)
		}
	}
	if len(rets) == 0 {
		return fmt.Errorf("inline: func %s: %s never returns", f.Name, callee.Name)
	}

	// The memory objects, values, and positions of the copy become f's;
	// its params are the call's args.
	mems := map[*Mem]*Mem{}
	for _, m := range g.Mems {
		c := *m
		c.ID = len(f.Mems)
		f.Mems = append(f.Mems, &c)
		mems[m] = &c
	}
	repl := map[*Instr]*Instr{}
	for _, cb := range g.Blocks {
		cb.Instrs = slices.DeleteFunc(cb.Instrs, func(in *Instr) bool {
			if in.Op == Param {
				repl[in] = call.Args[in.Index]
				return true
			}
			return false
		})
		for _, in := range cb.Instrs {
			if in.Type != NoType {
				in.ID = f.nextValue
				f.nextValue++
			}
			in.Pos = call.Pos
			if m := mems[in.Mem]; m != nil {
				in.Mem = m
			}
		}
	}
	for _, cb := range g.Blocks {
		for _, in := range cb.Instrs {
			for i, a := range in.Args {
				if r := repl[a]; r != nil {
					in.Args[i] = r
				}
			}
		}
	}

	// tail is what runs after the call: the rest of b and its terminator,
	// which moves to the block cont.
	tail := slices.Clone(b.Instrs[k+1:])
	entry := g.Blocks[0]
	inner := g.Blocks[1:] // the copy's other blocks, entered only from its entry
	b.Instrs = append(b.Instrs[:k:k], entry.Instrs...)
	var cont *Block
	results := make([]*Instr, len(callee.Results))
	retBlock := func(cb *Block) *Block {
		if cb == entry {
			return b
		}
		return cb
	}
	if len(rets) == 1 {
		r := retBlock(rets[0])
		ret := r.Instrs[len(r.Instrs)-1]
		copy(results, ret.Args)
		r.Instrs = append(r.Instrs[:len(r.Instrs)-1], tail...)
		cont = r
	} else {
		cont = &Block{Instrs: tail}
		for i, t := range callee.Results {
			phi := &Instr{Op: Phi, Type: t, ID: f.nextValue, Pos: call.Pos}
			f.nextValue++
			results[i] = phi
		}
		cont.Instrs = append(slices.Clone(results), cont.Instrs...)
		for _, cb := range rets {
			r := retBlock(cb)
			ret := r.Instrs[len(r.Instrs)-1]
			for i, phi := range results {
				phi.AddIncoming(Edge{r, 0}, ret.Args[i])
			}
			r.Instrs[len(r.Instrs)-1] = &Instr{Op: Jump, ID: -1, Targets: []*Block{cont}, Pos: call.Pos}
		}
	}

	// The edges that left b now leave cont, and those that left the copy's
	// entry leave b. The two sets of targets are disjoint: f's blocks, and
	// the copy's.
	moveEdges(tail[len(tail)-1], b, cont)
	moveEdges(b.Instrs[len(b.Instrs)-1], entry, b)

	// The call's results replace its uses, and the Extracts of a tuple
	// go.
	val := map[*Instr]*Instr{}
	if call.Type == Tuple {
		cont.Instrs = slices.DeleteFunc(cont.Instrs, func(in *Instr) bool {
			if in.Op == Extract && in.Args[0] == call {
				val[in] = results[in.Index]
				return true
			}
			return false
		})
	} else if call.Type != NoType {
		val[call] = results[0]
	}
	if len(val) > 0 {
		for _, fb := range f.Blocks {
			replaceArgs(fb, val)
		}
		for _, cb := range inner {
			replaceArgs(cb, val)
		}
		if cont != b && !slices.Contains(inner, cont) {
			replaceArgs(cont, val)
		}
	}

	// Order: b, the copy's blocks, the continuation, then the rest.
	i := slices.Index(f.Blocks, b)
	added := slices.Clone(inner)
	if cont != b && !slices.Contains(inner, cont) {
		added = append(added, cont)
	}
	f.Blocks = slices.Insert(f.Blocks, i+1, added...)
	for id, fb := range f.Blocks {
		fb.ID = id
	}
	return nil
}

// moveEdges makes the phis of the targets of t, a terminator now ending
// block to, take their values along t's edges from to instead of from.
func moveEdges(t *Instr, from, to *Block) {
	if from == to {
		return
	}
	for _, s := range t.Targets {
		for _, in := range s.Instrs {
			if in.Op != Phi {
				break
			}
			for j, e := range in.Edges {
				if e.From == from {
					in.Edges[j].From = to
				}
			}
		}
	}
}

// replaceArgs replaces each operand of b's instructions found in val by
// its value there.
func replaceArgs(b *Block, val map[*Instr]*Instr) {
	for _, in := range b.Instrs {
		for i, a := range in.Args {
			if v, ok := val[a]; ok {
				in.Args[i] = v
			}
		}
	}
}
