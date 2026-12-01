package main

// bench: category=float sizes=160,400,800
// Floating-point arrays: the product of two size x size matrices held as
// slices of rows, in i-k-j order.

var size = 400

func main() {
	n := size
	a := make([][]float64, n)
	b := make([][]float64, n)
	c := make([][]float64, n)
	for i := 0; i < n; i++ {
		a[i] = make([]float64, n)
		b[i] = make([]float64, n)
		c[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			a[i][j] = float64(i*n+j%7) / float64(n)
			b[i][j] = float64(j-i) / float64(n+1)
		}
	}
	for i := 0; i < n; i++ {
		ci := c[i]
		for k := 0; k < n; k++ {
			aik := a[i][k]
			bk := b[k]
			for j := 0; j < n; j++ {
				ci[j] += aik * bk[j]
			}
		}
	}
	tr, s := 0.0, 0.0
	for i := 0; i < n; i++ {
		tr += c[i][i]
		s += c[i][n-1-i]
	}
	println(tr, s)
}
