package main

// bench: category=concurrency sizes=10000,100000,1000000
// Goroutine creation: size goroutines, in batches of 1,000, each computing a
// small value and sending it on a shared channel that main drains.

func work(i int, out chan int) {
	out <- i*i&1023 + 1
}

var size = 100000

func main() {
	out := make(chan int)
	s := 0
	for b := 0; b < size; b += 1000 {
		for i := b; i < b+1000; i++ {
			go work(i, out)
		}
		for i := 0; i < 1000; i++ {
			s += <-out
		}
	}
	println(s)
}
