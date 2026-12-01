package main

// bench: category=concurrency sizes=300,1000,3000
// Scheduling: the concurrent prime sieve, a chain of one filtering
// goroutine per prime found, size primes long.

func generate(ch chan int) {
	for i := 2; ; i++ {
		ch <- i
	}
}

func filter(in, out chan int, p int) {
	for {
		i := <-in
		if i%p != 0 {
			out <- i
		}
	}
}

var size = 1000

func main() {
	ch := make(chan int)
	go generate(ch)
	s := 0
	for i := 0; i < size; i++ {
		p := <-ch
		s += p
		ch1 := make(chan int)
		go filter(ch, ch1, p)
		ch = ch1
	}
	println(s)
}
