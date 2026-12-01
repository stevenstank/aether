package main

// bench: category=concurrency sizes=100000,1000000,10000000
// Buffered channels: a producer and a consumer through a channel of
// capacity 128, and a done channel.

func produce(n int, out chan int) {
	for i := 0; i < n; i++ {
		out <- i
	}
	close(out)
}

func consume(in chan int, done chan int) {
	s := 0
	for v := range in {
		s += v & 255
	}
	done <- s
}

var size = 1000000

func main() {
	ch := make(chan int, 128)
	done := make(chan int)
	go produce(size, ch)
	go consume(ch, done)
	println(<-done)
}
