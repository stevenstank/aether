package main

// bench: category=recursion sizes=29,34,38
// Recursion: the naive Fibonacci function, and a recursive count of the
// nodes of an implicit tree of depth size/2+6.

func fib(n int) int {
	if n < 2 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

func walk(depth, seed int) int {
	if depth == 0 {
		return seed & 1
	}
	return 1 + walk(depth-1, seed*3+1) + walk(depth-1, seed^depth)
}

var size = 34

func main() {
	println(fib(size), walk(size/2+6, 1))
}
