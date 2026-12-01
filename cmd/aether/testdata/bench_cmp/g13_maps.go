package main

// bench: category=map sizes=10000,100000,2000000
// Maps: map[int]int inserts, lookups, updates, and deletes over a key space
// of size/2, then word counting in a map[string]int.

var size = 100000

func main() {
	n := size
	m := map[int]int{}
	x := uint64(3)
	for i := 0; i < n; i++ {
		x = x*6364136223846793005 + 1442695040888963407
		k := int(x>>33) % (n/2 + 1)
		m[k] += i
		if i%3 == 0 {
			delete(m, k^1)
		}
	}
	hit, s := 0, 0
	for i := 0; i < n; i++ {
		if v, ok := m[i]; ok {
			hit++
			s ^= v
		}
	}
	words := []string{"alpha", "beta", "gamma", "delta", "epsilon", "zeta", "eta", "theta"}
	wc := map[string]int{}
	for i := 0; i < n; i++ {
		x = x*6364136223846793005 + 1442695040888963407
		wc[words[x>>61]+words[(x>>58)&7]]++
	}
	println(len(m), hit, s, len(wc), wc["alphabeta"], wc["etatheta"])
}
