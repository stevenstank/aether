package ir

import (
	"errors"
	"slices"
	"strconv"
)

// MaxScalarFields is the most fields a memory object may have to be
// scalarized (D-067).
const MaxScalarFields = 16

// Scalarize replaces local memory objects of f, a function in SSA form,
// by SSA values, one for each field (D-067), and reports how many.
//
// An object qualifies only if every use of every Addr of it is the address
// of an LdM or StM with a Const offset, so the object's address goes
// nowhere else (no call, Move, PAdd, phi, or store of it, so no other
// access can reach its bytes); if its accesses are fields: each offset
// always accessed with one type, the fields not overlapping; if it has at
// most MaxScalarFields fields; and if all its accesses are in blocks
// reachable from the entry. Each field then becomes a slot, and the
// promotion of slots to SSA values (promote) gives each load the value
// stored last on every path to it, with phis where paths join. An object
// for which a load or a phi has no store on some path to it, which the
// precondition of LdM (D-034) excludes at run time but which cannot be
// proved statically, is left in memory, with all its accesses. No other
// instruction is removed, moved, or reordered: only the LdM, StM, and
// Addr instructions of objects scalarized, whose offsets become dead.
func Scalarize(f *Func) (int, error) {
	if !f.SSA {
		return 0, errors.New("scalarize: func " + f.Name + " is not in SSA form")
	}
	if len(f.Slots) > 0 {
		return 0, errors.New("scalarize: func " + f.Name + " has slots")
	}
	d := Dominators(f)
	cands := scalarCandidates(f, d)
	if len(cands) == 0 {
		return 0, nil
	}

	// Each field's accesses become a load or store of its slot, recorded
	// to be undone if the object stays in memory.
	type undo struct {
		in   *Instr
		op   Op
		args []*Instr
	}
	undos := map[*Mem][]undo{}
	memOf := map[*Slot]*Mem{}
	gone := map[*Mem]bool{} // the objects scalarized
	for _, c := range cands {
		gone[c.mem] = true
		slots := map[int64]*Slot{}
		for _, fl := range c.fields {
			s := &Slot{Name: c.mem.Name + "." + strconv.FormatInt(fl.off, 10), Type: fl.typ, Pos: c.mem.Pos}
			slots[fl.off] = s
			memOf[s] = c.mem
			f.Slots = append(f.Slots, s)
		}
		for _, in := range c.accesses {
			undos[c.mem] = append(undos[c.mem], undo{in, in.Op, in.Args})
			s := slots[in.Args[1].Const]
			if in.Op == LdM {
				in.Op, in.Args, in.Slot = Load, nil, s
			} else {
				in.Op, in.Args, in.Slot = Store, []*Instr{in.Args[2]}, s
			}
		}
	}
	restore := func(m *Mem) {
		for _, u := range undos[m] {
			u.in.Op, u.in.Args, u.in.Slot = u.op, u.args, nil
		}
		delete(gone, m)
		f.Slots = slices.DeleteFunc(f.Slots, func(s *Slot) bool { return memOf[s] == m })
	}
	// promote changes nothing when it fails, naming the slot of a load or a
	// phi with no store on some path: its object is restored and the rest
	// tried again, at most once per object.
	for len(f.Slots) > 0 {
		for i, s := range f.Slots {
			s.ID = i
		}
		f.SSA = false // promote sets it again
		bad, err := promote(f, d)
		if err == nil {
			break
		}
		f.SSA = true
		if bad == nil {
			for _, c := range cands {
				restore(c.mem)
			}
			f.Slots = nil
			return 0, err
		}
		restore(memOf[bad])
	}
	f.Slots = nil
	if len(gone) == 0 {
		return 0, nil
	}

	// Drop the objects scalarized, those with no field included, and their
	// Addrs, which nothing uses now.
	for _, b := range f.Blocks {
		b.Instrs = slices.DeleteFunc(b.Instrs, func(in *Instr) bool { return in.Op == Addr && gone[in.Mem] })
	}
	f.Mems = slices.DeleteFunc(f.Mems, func(m *Mem) bool { return gone[m] })
	for i, m := range f.Mems {
		m.ID = i
	}
	return len(gone), nil
}

// A scalarCandidate is a local memory object of a function whose accesses
// are all fields.
type scalarCandidate struct {
	mem      *Mem
	fields   []scalarField // by offset
	accesses []*Instr      // its LdMs and StMs, in block order
}

type scalarField struct {
	off int64
	typ Type
}

// scalarCandidates returns the local memory objects of f that Scalarize
// may replace, in the order of f.Mems.
func scalarCandidates(f *Func, d *DomTree) []scalarCandidate {
	bad := make([]bool, len(f.Mems))
	fields := make([]map[int64]Type, len(f.Mems))
	accesses := make([][]*Instr, len(f.Mems))
	local := func(a *Instr) (int, bool) {
		if a == nil || a.Op != Addr || a.Mem == nil || a.Mem.Global {
			return 0, false
		}
		if id := a.Mem.ID; id >= 0 && id < len(f.Mems) && f.Mems[id] == a.Mem {
			return id, true
		}
		return 0, false
	}
	for _, b := range f.Blocks {
		reachable := d.Reachable(b)
		for _, in := range b.Instrs {
			for j, a := range in.Args {
				id, ok := local(a)
				if !ok {
					continue
				}
				if j != 0 || in.Op != LdM && in.Op != StM || in.Args[1].Op != Const || !reachable {
					bad[id] = true // the address escapes, or an access is not a field's
					continue
				}
				t := in.Type
				if in.Op == StM {
					t = in.Args[2].Type
				}
				off, size := in.Args[1].Const, t.MemSize()
				if size == 0 || off < 0 || off%size != 0 || off+size > a.Mem.Size {
					bad[id] = true // outside LdM's and StM's preconditions
					continue
				}
				if fields[id] == nil {
					fields[id] = map[int64]Type{}
				}
				if old, ok := fields[id][off]; ok && old != t {
					bad[id] = true // one offset, two types
					continue
				}
				fields[id][off] = t
				accesses[id] = append(accesses[id], in)
			}
		}
	}
	var out []scalarCandidate
	for id, m := range f.Mems {
		if bad[id] || len(fields[id]) > MaxScalarFields {
			continue
		}
		c := scalarCandidate{mem: m, accesses: accesses[id]}
		for off, t := range fields[id] {
			c.fields = append(c.fields, scalarField{off, t})
		}
		slices.SortFunc(c.fields, func(x, y scalarField) int { return int(x.off - y.off) })
		overlap := false
		for i := 1; i < len(c.fields); i++ {
			p := c.fields[i-1]
			if p.off+p.typ.MemSize() > c.fields[i].off {
				overlap = true
			}
		}
		if !overlap {
			out = append(out, c)
		}
	}
	return out
}
