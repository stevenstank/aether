package main

// bench: category=concurrency sizes=10000,100000,1000000
// Select: two producers send on their own channels, and a consumer selects
// over both and a quit channel; the sums do not depend on which case a
// select takes.

func gen(n, k int, out chan int, done chan bool) {
	for i := 0; i < n; i++ {
		out <- i*k + 1
	}
	done <- true
}

var size = 100000

func main() {
	a, b := make(chan int, 16), make(chan int)
	done := make(chan bool)
	go gen(size, 2, a, done)
	go gen(size, 3, b, done)
	sa, sb, finished := 0, 0, 0
	for finished < 2 {
		select {
		case v := <-a:
			sa += v & 1023
		case v := <-b:
			sb += v & 1023
		case <-done:
			finished++
		}
	}
	for len(a) > 0 {
		sa += <-a & 1023
	}
	println(sa, sb)
}
