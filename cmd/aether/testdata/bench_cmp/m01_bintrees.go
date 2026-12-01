package main

// bench: category=alloc sizes=12,15,17
// Allocation and collection: the binary-trees workload. A long-lived tree of
// depth size, and many short-lived trees of decreasing count and
// increasing depth, each built, checked, and dropped.

type tnode struct{ left, right *tnode }

func bottomUp(d int) *tnode {
	if d <= 0 {
		return &tnode{}
	}
	return &tnode{bottomUp(d - 1), bottomUp(d - 1)}
}

func (t *tnode) check() int {
	if t.left == nil {
		return 1
	}
	return 1 + t.left.check() + t.right.check()
}

var size = 15

func main() {
	maxDepth := size
	long := bottomUp(maxDepth)
	total := 0
	for d := 4; d <= maxDepth; d += 2 {
		iters := 1 << (maxDepth - d + 4)
		c := 0
		for i := 0; i < iters; i++ {
			c += bottomUp(d).check()
		}
		total += c
		println(iters, d, c)
	}
	println(total, long.check())
}
