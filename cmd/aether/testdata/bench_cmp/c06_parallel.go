package main

// bench: category=concurrency sizes=4000000,40000000,200000000
// CPU-bound goroutines: the integer chain of g01 split across eight worker
// goroutines that report on a channel. gc can run them on several threads;
// Aether runs every goroutine on one.

func chain(seed uint64, n int, out chan int64) {
	x := seed
	var acc int64
	for i := 0; i < n; i++ {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		v := int64(x >> 1)
		acc += v%1000003 + int64(i)
	}
	out <- acc
}

var size = 40000000

func main() {
	out := make(chan int64)
	for w := 0; w < 8; w++ {
		go chain(uint64(w+1)*2654435761, size/8, out)
	}
	var s int64
	for w := 0; w < 8; w++ {
		s ^= <-out
	}
	println(s)
}
