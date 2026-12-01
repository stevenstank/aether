package main

// bench: category=concurrency sizes=30000,300000,3000000
// Contention: sixteen goroutines take turns holding a lock made of a
// buffered channel of capacity one, each updating a shared counter size/16
// times, yielding the lock after every update.

var counter, updates int

func worker(n int, lock chan bool, done chan bool) {
	for i := 0; i < n; i++ {
		lock <- true
		counter = counter*3 + i&7
		counter &= 0xffffff
		updates++
		<-lock
	}
	done <- true
}

var size = 300000

func main() {
	lock := make(chan bool, 1)
	done := make(chan bool)
	for w := 0; w < 16; w++ {
		go worker(size/16, lock, done)
	}
	for w := 0; w < 16; w++ {
		<-done
	}
	println(updates, counter >= 0)
}
