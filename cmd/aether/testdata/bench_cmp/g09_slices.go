package main

// bench: category=slice sizes=1000000,10000000,100000000
// Slices: a sieve of Eratosthenes over a []bool, the primes collected with
// append from an empty slice, then copied, reversed in place, and summed by
// index with bounds checks.

var size = 10000000

func main() {
	n := size
	composite := make([]bool, n+1)
	var primes []int
	for i := 2; i <= n; i++ {
		if composite[i] {
			continue
		}
		primes = append(primes, i)
		for j := i * i; j <= n; j += i {
			composite[j] = true
		}
	}
	c := make([]int, len(primes))
	copy(c, primes)
	for i, j := 0, len(c)-1; i < j; i, j = i+1, j-1 {
		c[i], c[j] = c[j], c[i]
	}
	s := 0
	for k := 0; k < 8; k++ {
		w := c[k*len(c)/16:]
		for i := range w {
			s += w[i] * (i&3 + 1)
		}
	}
	println(len(primes), c[0], s)
}
