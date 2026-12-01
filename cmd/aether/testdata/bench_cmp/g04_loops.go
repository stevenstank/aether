package main

// bench: category=loop sizes=3000,9000,27000
// Tight loops: a size x size nested loop with a cheap body, and a prefix
// sum over an array repeated size times.

var size = 9000

func main() {
	n := size
	s := 0
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			s += (i ^ j) & 7
		}
	}
	var a [1024]int
	for r := 0; r < n; r++ {
		a[0] += r
		for k := 1; k < len(a); k++ {
			a[k] = (a[k] + a[k-1]) & 0xffffff
		}
	}
	println(s, a[1023])
}
