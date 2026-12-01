package main

// bench: category=call sizes=1000000,10000000,100000000
// Function calls: a small function called directly and a method called
// through a pointer, each in its own loop. gc may inline both; Aether
// inlines nothing.

type adder struct{ k int }

func (a *adder) add(x int) int { return (x + a.k) & 0xfffffff }

func sq(x int) int { return x * x & 0xffff }

var size = 10000000

func main() {
	n := size
	s := 0
	for i := 0; i < n; i++ {
		s += sq(i + s&3)
	}
	a := &adder{k: 3}
	for i := 0; i < n; i++ {
		s = a.add(s) ^ i
	}
	println(s)
}
