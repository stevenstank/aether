package main

// bench: category=pointer sizes=10000,100000,300000
// Pointers: a linked list whose nodes are linked in a shuffled order,
// traversed repeatedly, and a binary search tree built by insertion and
// then searched.

type node struct {
	next *node
	val  int
}

type tree struct {
	left, right *tree
	key         int
}

func insert(t *tree, k int) *tree {
	if t == nil {
		return &tree{key: k}
	}
	p := t
	for {
		if k < p.key {
			if p.left == nil {
				p.left = &tree{key: k}
				return t
			}
			p = p.left
		} else {
			if p.right == nil {
				p.right = &tree{key: k}
				return t
			}
			p = p.right
		}
	}
}

func find(t *tree, k int) bool {
	for t != nil {
		if k == t.key {
			return true
		}
		if k < t.key {
			t = t.left
		} else {
			t = t.right
		}
	}
	return false
}

var size = 100000

func main() {
	n := size
	nodes := make([]node, n)
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	x := uint64(1)
	for i := n - 1; i > 0; i-- {
		x = x*6364136223846793005 + 1442695040888963407
		j := int(x>>33) % (i + 1)
		order[i], order[j] = order[j], order[i]
	}
	for i := 0; i < n-1; i++ {
		nodes[order[i]].next = &nodes[order[i+1]]
		nodes[order[i]].val = i
	}
	head := &nodes[order[0]]
	s := 0
	for r := 0; r < 20; r++ {
		for p := head; p != nil; p = p.next {
			s += p.val ^ r
		}
	}
	var t *tree
	for i := 0; i < n; i++ {
		x = x*6364136223846793005 + 1442695040888963407
		t = insert(t, int(x>>34))
	}
	found := 0
	for i := 0; i < n; i++ {
		x = x*6364136223846793005 + 1442695040888963407
		if find(t, int(x>>34)) || find(t, order[i]) {
			found++
		}
	}
	println(s, found)
}
