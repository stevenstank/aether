package main

// bench: category=branch sizes=300000,3000000,30000000
// Branch-heavy code: values from a linear congruential generator, classified
// by an if-else chain and a switch whose outcomes are unpredictable.

var size = 3000000

func main() {
	x := uint32(12345)
	var c [6]int
	for i := 0; i < size; i++ {
		x = x*1664525 + 1013904223
		v := x >> 24
		if v < 40 {
			c[0]++
		} else if v < 100 {
			c[1]++
		} else if v&1 == 0 {
			c[2]++
		} else {
			c[3]++
		}
		switch v % 5 {
		case 0:
			c[4] += int(v)
		case 1, 3:
			c[5]--
		case 2:
			c[4] ^= i
		default:
			c[5] += 2
		}
	}
	println(c[0], c[1], c[2], c[3], c[4], c[5])
}
