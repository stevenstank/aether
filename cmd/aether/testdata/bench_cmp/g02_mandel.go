package main

// bench: category=float sizes=300,900,2700
// Floating-point arithmetic: the Mandelbrot set on a size x size grid, at
// most 50 iterations per point.

var size = 900

func main() {
	n := size
	total := 0
	sum := 0.0
	for py := 0; py < n; py++ {
		ci := 2.0*float64(py)/float64(n) - 1.0
		for px := 0; px < n; px++ {
			cr := 2.0*float64(px)/float64(n) - 1.5
			zr, zi := 0.0, 0.0
			k := 0
			for ; k < 50 && zr*zr+zi*zi <= 4.0; k++ {
				zr, zi = zr*zr-zi*zi+cr, 2.0*zr*zi+ci
			}
			total += k
			sum += zr
		}
	}
	println(total, sum)
}
