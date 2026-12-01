package main

// bench: category=concurrency sizes=10000,100000,1000000
// Unbuffered channels: two goroutines pass a counter back and forth size
// times, so every send blocks until the other side receives.

func pong(in, out chan int) {
	for v := range in {
		out <- v + 1
	}
	close(out)
}

var size = 100000

func main() {
	a, b := make(chan int), make(chan int)
	go pong(a, b)
	v := 0
	for i := 0; i < size; i++ {
		a <- v
		v = <-b
	}
	close(a)
	_, ok := <-b
	println(v, ok)
}
