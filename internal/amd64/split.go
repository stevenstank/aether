package amd64

// Live ranges split at calls (D-064), with EmitOptions.Split.
//
// RA-0 keeps a value live across a call in its cell for its whole life
// (regalloc.go), because no register survives a call (D-026, D-030). With
// Split, before allocation, each such value v gets a second value, its cell,
// and copies between the two, so that v needs memory only across calls:
//
//   - s = copy v right after v's definition (after all of its block's φs, or
//     after the last param of the entry block, as ABI-R1 requires). s is live
//     across the calls, so the allocator gives it a cell, as before; v and
//     its reloads are live across none, so they are candidates for registers.
//   - Each use of v that no definition of v or reload reaches in a register
//     gets a reload r = copy s just before it, and later uses read r. A φ
//     operand is used at the end of its edge's source block: its reload
//     goes before the block's terminator, and before a comparison that
//     selection could fuse into the terminator (select.go).
//   - A block that enters a loop v is live into gets a reload at its end
//     too, if v is not in a register there, so that a loop without calls
//     reads v from a register in every iteration instead of reloading it.
//   - Operands of println and print read s itself: they are passed in memory
//     anyway, and the allocator keeps them in cells (regalloc.go).
//
// Which register version reaches a point is a forward must-analysis per
// split value: on entry to a block, the version every incoming edge carries
// if they agree, and otherwise none, so that the first use reloads. A call,
// or any instruction that clobbers registers, leaves none. The analysis
// starts optimistic at loop headers and descends to its greatest fixed point,
// which is sound for a must-analysis whose start (v's definition) is fixed:
// a version is reported only where it is defined, unclobbered, on every
// path. Every path to such a point therefore passes its definition, so the
// definition dominates the point, and the result is SSA without new φs.
//
// The pass works on a clone (emitFunc), so the program's IR is unchanged.
// It is checked as the rest of RA-0 is: the clone verifies (TestSplit*), and
// checkAllocation, checkSelection, checkArith, and checkR1 check its code.

import (
	"maps"
	"slices"

	"github.com/stevenstank/aether/internal/ir"
)

// splitTok is a register version of the value being split, in the analysis:
// unknown (not computed yet), none (clobbered, or never defined on some
// path), the value itself, or the reload placed before instruction at of
// block blk (at = len(Instrs) for the reload of a φ operand at the end).
type splitTok struct {
	kind    int
	blk, at int
}

const (
	tokUnknown = iota
	tokNone
	tokDef
	tokReload
)

// splitCandidates returns the values of the SSA function f that splitCalls
// splits, in value-number order: those live across an instruction that
// clobbers registers, and the operands of println and print that have
// another use, which a register serves better: an operand of println and
// print alone keeps its cell, which they read anyway (regalloc.go).
// Constants are left out: selection makes most of them immediates, which
// need no location (select.go).
func splitCandidates(f *ir.Func, d *ir.DomTree, lv *liveSets) []*ir.Instr {
	vs, _ := splitNeeds(f, d, lv)
	return vs
}

// splitNeeds is splitCandidates, with the blocks where each candidate needs
// its cell: those of the clobbers it is live across, and of the println and
// print it is an operand of.
func splitNeeds(f *ir.Func, d *ir.DomTree, lv *liveSets) ([]*ir.Instr, map[*ir.Instr][]*ir.Block) {
	var buf []uint64
	need := map[*ir.Instr][]*ir.Block{}
	mark := func(v *ir.Instr, b *ir.Block) {
		if bs := need[v]; len(bs) == 0 || bs[len(bs)-1] != b {
			need[v] = append(bs, b)
		}
	}
	// Values with a use other than an operand of println or print, and the
	// blocks where each value is printed: those read its cell too.
	other := valueSet{}
	printed := map[*ir.Instr][]*ir.Block{}
	for _, b := range f.Blocks {
		if d.Reachable(b) {
			for _, x := range b.Instrs {
				if x.Op != ir.Println && x.Op != ir.Print {
					for _, a := range x.Args {
						other[a] = true
					}
				}
			}
		}
	}
	for _, b := range f.Blocks {
		if !d.Reachable(b) {
			continue
		}
		var after [][]uint64
		after, buf = lv.afterSets(b, buf)
		for j, x := range b.Instrs {
			if x.Op == ir.Println || x.Op == ir.Print {
				for _, a := range x.Args {
					if splittable(a) {
						printed[a] = append(printed[a], b)
						if other[a] {
							mark(a, b)
						}
					}
				}
			}
			if !clobbers(x) {
				continue
			}
			lv.each(after[j], func(v *ir.Instr) {
				if v != x && splittable(v) {
					mark(v, b)
				}
			})
		}
	}
	vs := make([]*ir.Instr, 0, len(need))
	for v := range need {
		vs = append(vs, v)
		need[v] = append(need[v], printed[v]...)
	}
	slices.SortFunc(vs, func(x, y *ir.Instr) int { return x.ID - y.ID })
	return vs, need
}

// loopNest returns, for each reachable block of f, the IDs of the headers of
// the natural loops that contain it, in increasing order (its loop depth is
// their number), and whether f's control flow is reducible: whether every
// cycle has a header that dominates it. Loops are found from the back edges,
// those to a block that dominates their source; the body of a header's loop
// is every block that reaches one of its back edges without passing it.
func loopNest(f *ir.Func, d *ir.DomTree) ([][]int, bool) {
	preds := make([][]*ir.Block, len(f.Blocks))
	for _, b := range f.Blocks {
		if d.Reachable(b) {
			for _, s := range ir.Succs(b) {
				preds[s.ID] = append(preds[s.ID], b)
			}
		}
	}
	headers := make([][]int, len(f.Blocks))
	for _, h := range f.Blocks {
		if !d.Reachable(h) {
			continue
		}
		in := map[int]bool{h.ID: true}
		var work []*ir.Block
		for _, p := range preds[h.ID] {
			if d.Dominates(h, p) && !in[p.ID] {
				in[p.ID] = true
				work = append(work, p)
			}
		}
		if len(work) == 0 && !slices.ContainsFunc(preds[h.ID], func(p *ir.Block) bool { return p == h }) {
			continue
		}
		for len(work) > 0 {
			b := work[len(work)-1]
			work = work[:len(work)-1]
			for _, p := range preds[b.ID] {
				if !in[p.ID] {
					in[p.ID] = true
					work = append(work, p)
				}
			}
		}
		for id := range in {
			headers[id] = append(headers[id], h.ID)
		}
	}
	for _, hs := range headers {
		slices.Sort(hs)
	}
	// Irreducible: an edge back to a block on the depth-first path that
	// does not dominate its source.
	reducible := true
	state := make([]int, len(f.Blocks)) // 0 new, 1 on the path, 2 done
	var visit func(b *ir.Block)
	visit = func(b *ir.Block) {
		state[b.ID] = 1
		for _, s := range ir.Succs(b) {
			switch state[s.ID] {
			case 0:
				visit(s)
			case 1:
				if !d.Dominates(s, b) {
					reducible = false
				}
			}
		}
		state[b.ID] = 2
	}
	visit(f.Entry())
	return headers, reducible
}

// splittable reports whether splitCalls may split v.
func splittable(v *ir.Instr) bool {
	switch {
	case v.ID < 0 || v.Type == ir.Tuple || v.Type == ir.NoType:
		return false
	case v.Op == ir.Const:
		return false
	case v.Op == ir.Conv && v.Args[0].Op == ir.Const:
		// Possibly an immediate (selectFunc).
		return false
	}
	return true
}

// SplitCalls splits, in place, the values of the SSA function f that are
// live across calls, as described above, and returns how many it split.
// EmitOptions.Split applies it to a clone of each function; it is exported
// so that tests can run the split IR on the interpreter.
func SplitCalls(f *ir.Func) int {
	if !f.SSA {
		return 0
	}
	d := ir.Dominators(f)
	lv := liveness(f, d)
	cands, needs := splitNeeds(f, d, lv)
	if len(cands) == 0 {
		return 0
	}
	loops, reducible := loopNest(f, d)
	order := reversePostorder(f, d)
	rpo := make([]int, len(f.Blocks)) // each reachable block's position in order
	for i, b := range order {
		rpo[b.ID] = i
	}
	preds := make([][]*ir.Block, len(f.Blocks))
	for _, b := range order {
		for _, s := range ir.Succs(b) {
			preds[s.ID] = append(preds[s.ID], b)
		}
	}
	// header: the blocks that a back edge enters, from a block they
	// dominate.
	header := make([]bool, len(f.Blocks))
	for _, b := range order {
		for _, s := range ir.Succs(b) {
			if d.Dominates(s, b) {
				header[s.ID] = true
			}
		}
	}
	defBlock := map[*ir.Instr]*ir.Block{}
	for _, b := range order {
		for _, x := range b.Instrs {
			defBlock[x] = b
		}
	}
	// The copies to insert, by block, each before the original instruction
	// it names, in the order made.
	type insertion struct {
		before int
		in     *ir.Instr
	}
	inserts := make([][]insertion, len(f.Blocks))
	for _, v := range cands {
		db := defBlock[v]
		// The blocks whose state matters: v's and those it is live into,
		// all dominated by v's, in reverse postorder. Every predecessor of
		// one of the latter is among them, since v is live out of it.
		blocks := []*ir.Block{db}
		for _, b := range order {
			if b != db && lv.has(lv.liveIn(b), v) {
				blocks = append(blocks, b)
			}
		}
		slices.SortFunc(blocks, func(x, y *ir.Block) int { return rpo[x.ID] - rpo[y.ID] })
		// edgeUse: the blocks at whose end a φ operand reads v.
		edgeUse := map[*ir.Block]bool{}
		for _, b := range blocks {
			for _, s := range ir.Succs(b) {
				for _, phi := range s.Instrs {
					if phi.Op != ir.Phi {
						break
					}
					for k, a := range phi.Args {
						if a == v && phi.Edges[k].From == b {
							edgeUse[b] = true
						}
					}
				}
			}
		}
		// atEnd: the blocks that end with v in a register if it is not
		// already: those that read v as a φ operand, and those that enter a
		// loop v is live into, so that the loop reads a register version
		// from outside instead of reloading in every iteration. If the loop
		// calls, its header still reloads, and this one is wasted.
		atEnd := maps.Clone(edgeUse)
		for _, b := range blocks {
			for _, s := range ir.Succs(b) {
				if header[s.ID] && !d.Dominates(s, b) && lv.has(lv.liveIn(s), v) {
					atEnd[b] = true
				}
			}
		}
		// walk runs the analysis over b from the version cur on entry. With
		// visit, it is also called for each use in a register, with the
		// version that use reads, before the instruction updates it.
		walk := func(b *ir.Block, cur splitTok, visit func(j int, x *ir.Instr, t splitTok)) splitTok {
			for j, x := range b.Instrs {
				if x.Op == ir.Phi {
					if x == v {
						cur = splitTok{kind: tokDef}
					}
					continue
				}
				if x.Op != ir.Println && x.Op != ir.Print && slices.Contains(x.Args, v) {
					if cur.kind == tokNone {
						cur = splitTok{tokReload, b.ID, j}
					}
					if visit != nil {
						visit(j, x, cur)
					}
				}
				if clobbers(x) {
					cur = splitTok{kind: tokNone}
				}
				if x == v {
					cur = splitTok{kind: tokDef}
				}
			}
			if cur.kind == tokNone && atEnd[b] {
				cur = splitTok{tokReload, b.ID, len(b.Instrs)}
			}
			return cur
		}
		in := make([]splitTok, len(f.Blocks))
		out := make([]splitTok, len(f.Blocks))
		for changed := true; changed; {
			changed = false
			for _, b := range blocks {
				t := splitTok{kind: tokNone}
				if b != db {
					t = splitTok{kind: tokUnknown}
					for _, p := range preds[b.ID] {
						switch o := out[p.ID]; {
						case o.kind == tokUnknown:
						case t.kind == tokUnknown:
							t = o
						case t != o:
							t = splitTok{kind: tokNone}
						}
					}
				}
				in[b.ID] = t
				if o := walk(b, t, nil); o != out[b.ID] {
					out[b.ID] = o
					changed = true
				}
			}
		}
		// The uses of each version, and of those, the φ operands read at the
		// end of the version's block. A reload with a single use at the
		// instruction it precedes, or whose uses are all φ operands at its
		// block's end, is direct: the uses read the cell, as any instruction
		// can, which saves the reload's move. Every reload's block reads the
		// cell, direct or not.
		uses, atEdge := map[splitTok]int{}, map[splitTok]int{}
		for _, b := range blocks {
			cur := walk(b, in[b.ID], func(j int, x *ir.Instr, t splitTok) {
				for _, a := range x.Args {
					if a == v {
						uses[t]++
					}
				}
			})
			if edgeUse[b] {
				n := phiUses(b, v)
				uses[cur] += n
				if cur.kind == tokReload && cur.blk == b.ID && cur.at == len(b.Instrs) {
					atEdge[cur] += n
				}
			}
		}
		direct := map[splitTok]bool{}
		points := slices.Clone(needs[v])
		for t, n := range uses {
			if t.kind != tokReload {
				continue
			}
			points = append(points, f.Blocks[t.blk])
			if t.at < len(f.Blocks[t.blk].Instrs) && n == 1 || t.at == len(f.Blocks[t.blk].Instrs) && atEdge[t] == n {
				direct[t] = true
			}
		}
		// The cell is written in the block that dominates every point
		// reading or needing it, on the dominator path from v's block, at the
		// least loop depth, and of those the latest: a store needed only on
		// one path is made only there. A block other than v's is taken only
		// if every loop containing it contains v's block too, so that the
		// store never runs again without v being defined again first; and
		// only in reducible control flow, where loops are the cycles.
		lcd := db
		if len(points) > 0 {
			lcd = points[0]
			for _, b := range points[1:] {
				for !d.Dominates(lcd, b) {
					lcd = d.Idom(lcd)
				}
			}
		}
		home := db
		if reducible {
			var best *ir.Block
			for b := lcd; ; b = d.Idom(b) {
				if within(loops[b.ID], loops[db.ID]) && (best == nil || len(loops[b.ID]) < len(loops[best.ID])) {
					best = b
				}
				if b == db {
					break
				}
			}
			home = best
		}
		spill := f.NewCopy(v, v.Pos)
		at := slices.Index(db.Instrs, v) + 1
		switch {
		case home != db || v.Op == ir.Phi:
			at = 0
			for at < len(home.Instrs) && home.Instrs[at].Op == ir.Phi {
				at++
			}
		case v.Op == ir.Param:
			for k, x := range db.Instrs {
				if x.Op == ir.Param {
					at = k + 1
				}
			}
		}
		inserts[home.ID] = append(inserts[home.ID], insertion{at, spill})
		// The rewrite, from the fixed point.
		reloads := map[splitTok]*ir.Instr{}
		version := func(t splitTok) *ir.Instr {
			switch {
			case t.kind == tokDef:
				return v
			case direct[t]:
				return spill
			}
			return reloads[t]
		}
		for _, b := range blocks {
			cur := walk(b, in[b.ID], func(j int, x *ir.Instr, t splitTok) {
				r := version(t)
				if r == nil {
					r = f.NewCopy(spill, x.Pos)
					reloads[t] = r
					inserts[b.ID] = append(inserts[b.ID], insertion{j, r})
				}
				for k, a := range x.Args {
					if a == v {
						x.Args[k] = r
					}
				}
			})
			if cur.kind == tokReload && cur.blk == b.ID && cur.at == len(b.Instrs) && !direct[cur] {
				r := f.NewCopy(spill, b.Instrs[len(b.Instrs)-1].Pos)
				reloads[cur] = r
				inserts[b.ID] = append(inserts[b.ID], insertion{edgeReloadAt(b), r})
			}
			if edgeUse[b] {
				r := version(cur)
				for _, s := range ir.Succs(b) {
					for _, phi := range s.Instrs {
						if phi.Op != ir.Phi {
							break
						}
						for k, a := range phi.Args {
							if a == v && phi.Edges[k].From == b {
								phi.Args[k] = r
							}
						}
					}
				}
			}
		}
		// Operands of println and print read the cell. Each is in one of
		// blocks, since v is live into its block or defined there.
		for _, b := range blocks {
			for _, x := range b.Instrs {
				if x.Op == ir.Println || x.Op == ir.Print {
					for k, a := range x.Args {
						if a == v {
							x.Args[k] = spill
						}
					}
				}
			}
		}
	}
	for _, b := range f.Blocks {
		ins := inserts[b.ID]
		if len(ins) == 0 {
			continue
		}
		slices.SortStableFunc(ins, func(x, y insertion) int { return x.before - y.before })
		instrs := make([]*ir.Instr, 0, len(b.Instrs)+len(ins))
		k := 0
		for j, x := range b.Instrs {
			for ; k < len(ins) && ins[k].before == j; k++ {
				instrs = append(instrs, ins[k].in)
			}
			instrs = append(instrs, x)
		}
		b.Instrs = instrs
	}
	return len(cands)
}

// phiUses returns how many φ operands of b's successors read v on edges
// from b.
func phiUses(b *ir.Block, v *ir.Instr) int {
	n := 0
	for _, s := range ir.Succs(b) {
		for _, phi := range s.Instrs {
			if phi.Op != ir.Phi {
				break
			}
			for k, a := range phi.Args {
				if a == v && phi.Edges[k].From == b {
					n++
				}
			}
		}
	}
	return n
}

// within reports whether every loop header of inner is one of outer's.
func within(inner, outer []int) bool {
	for _, h := range inner {
		if !slices.Contains(outer, h) {
			return false
		}
	}
	return true
}

// edgeReloadAt returns where in b a reload for a φ operand of b's successors
// goes: before the terminator, and before the comparisons, Nots, and
// constants just before it, which selection may fuse into a Branch.
func edgeReloadAt(b *ir.Block) int {
	at := len(b.Instrs) - 1
	for at > 0 {
		x := b.Instrs[at-1]
		if x.Op != ir.Const && x.Op != ir.Not && !x.Op.IsComparison() {
			break
		}
		at--
	}
	return at
}
