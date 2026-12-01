package main

// bench: category=call sizes=3000000,30000000,100000000
// Dynamic calls: interface methods of three concrete types chosen by the
// loop index, and a closure that captures and updates a variable.

type op interface{ apply(x int) int }

type mulop struct{ m int }

func (m mulop) apply(x int) int { return (x*m.m + 1) & 0xfffffff }

type xorop struct{ m int }

func (m xorop) apply(x int) int { return x ^ m.m }

type addop struct{ m int }

func (m *addop) apply(x int) int { return x + m.m }

var size = 30000000

func main() {
	n := size
	ops := []op{mulop{3}, xorop{0x55}, &addop{7}}
	s := 1
	for i := 0; i < n; i++ {
		s = ops[i%3].apply(s) & 0xfffffff
	}
	count := 0
	f := func(x int) int {
		count++
		return (x*5 + count) & 0xffffff
	}
	for i := 0; i < n; i++ {
		s = f(s)
	}
	println(s, count)
}
