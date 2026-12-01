package main

// bench: category=int sizes=1000000,10000000,100000000
// Integer arithmetic: a xorshift generator feeding division and remainder by
// divisors known only at run time, shifts, rotations, and multiplication, in
// one loop-carried chain.

var size = 10000000

func main() {
	x := uint64(88172645463325252)
	var acc int64
	d := int64(size%7 + 3)
	for i := 0; i < size; i++ {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		v := int64(x >> 1)
		acc += v/d + v%(d+2)
		acc ^= acc<<3 | int64(uint64(acc)>>61)
		acc = acc*31 + int64(i)
	}
	println(acc, x)
}
