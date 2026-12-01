package main

// bench: category=alloc sizes=50000,200000,600000
// A large live heap under allocation: size nodes stay reachable in a
// pointer graph while short-lived objects are allocated, so every
// collection marks the whole graph.

type gnode struct {
	edges [3]*gnode
	val   int
}

var size = 200000

func main() {
	n := size
	nodes := make([]*gnode, n)
	x := uint64(5)
	for i := range nodes {
		nodes[i] = &gnode{val: i}
	}
	for i := range nodes {
		for e := 0; e < 3; e++ {
			x = x*6364136223846793005 + 1442695040888963407
			nodes[i].edges[e] = nodes[int(x>>33)%n]
		}
	}
	s := 0
	for r := 0; r < 4*n; r++ {
		tmp := make([]int, 8)
		tmp[r&7] = r
		x = x*6364136223846793005 + 1442695040888963407
		p := nodes[int(x>>33)%n]
		for k := 0; k < 4; k++ {
			p = p.edges[(p.val+k)%3]
		}
		s += p.val + tmp[r&7]&1
	}
	println(s)
}
