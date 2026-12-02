package main

// Preemption with float64 values in vector registers (D-059, D-065): each
// worker keeps eight float64 accumulators in a loop without calls, where
// they stay in registers across the loop's back edge, the preemption point,
// long enough to be preempted many times while the other workers run the
// same loop on other values. The scheduler runs between them, so
// aether.preempt must preserve the registers. Each worker reports on its
// own channel and main adds the results in a fixed order: the output does
// not depend on the scheduling.

func work(seed float64, n int, out chan<- float64) {
	a, b, c, d := seed, seed*0.5, seed*0.25, seed*0.125
	e, f, g, h := 1.0, 2.0, 3.0, 4.0
	for i := 0; i < n; i++ {
		a = a*0.999999 + b*1e-6
		b = b*0.999998 + c*1e-6
		c = c*0.999997 + d*1e-6
		d = d*0.999996 + e*1e-6
		e = e*0.5 + f*0.25
		f = f*0.5 + g*0.25
		g = g*0.5 + h*0.25
		h = h*0.5 + a*0.25
	}
	out <- a + b + c + d + e + f + g + h
}

func main() {
	const workers = 4
	var outs [workers]chan float64
	for k := range outs {
		outs[k] = make(chan float64)
		go work(float64(k+1), 20000000, outs[k])
	}
	sum := 0.0
	for k := range outs {
		r := <-outs[k]
		println(k, r)
		sum += r
	}
	println("sum", sum)
}
