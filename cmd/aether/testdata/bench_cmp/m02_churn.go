package main

// bench: category=alloc sizes=100,1000,10000
// Allocation churn with a small live set: each round builds a 1,000-node
// list and a few slices and strings, keeps one node of eight rounds, and
// drops the rest.

type item struct {
	next *item
	val  int
	tag  []byte
}

var size = 1000

func main() {
	var keep []*item
	s := 0
	for r := 0; r < size; r++ {
		var head, tagged *item
		for i := 0; i < 1000; i++ {
			head = &item{next: head, val: i ^ r}
			if i%100 == 0 {
				head.tag = make([]byte, 32+i%64)
				head.tag[0] = byte(i)
				tagged = head
			}
		}
		for p := head; p != nil; p = p.next {
			s += p.val & 15
		}
		if r%8 == 0 {
			keep = append(keep, head)
			if len(keep) > 64 {
				keep = keep[1:]
			}
		}
		str := string(tagged.tag[:4]) + "x"
		s += len(str)
	}
	println(s, len(keep))
}
