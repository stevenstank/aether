package main

// bench: category=slice sizes=100000,1000000,5000000
// Sorting: quicksort with median-of-three and an insertion sort for short
// ranges, on pseudo-random ints, then a check that the result is sorted.

func isort(a []int) {
	for i := 1; i < len(a); i++ {
		v := a[i]
		j := i - 1
		for j >= 0 && a[j] > v {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = v
	}
}

func qsort(a []int) {
	for len(a) > 16 {
		m := len(a) / 2
		if a[m] < a[0] {
			a[m], a[0] = a[0], a[m]
		}
		if a[len(a)-1] < a[0] {
			a[len(a)-1], a[0] = a[0], a[len(a)-1]
		}
		if a[len(a)-1] < a[m] {
			a[len(a)-1], a[m] = a[m], a[len(a)-1]
		}
		p := a[m]
		i, j := 0, len(a)-1
		for i <= j {
			for a[i] < p {
				i++
			}
			for a[j] > p {
				j--
			}
			if i <= j {
				a[i], a[j] = a[j], a[i]
				i++
				j--
			}
		}
		if j < len(a)-1-i {
			qsort(a[:j+1])
			a = a[i:]
		} else {
			qsort(a[i:])
			a = a[:j+1]
		}
	}
	isort(a)
}

var size = 1000000

func main() {
	a := make([]int, size)
	x := uint64(42)
	for i := range a {
		x = x*6364136223846793005 + 1442695040888963407
		a[i] = int(x >> 35)
	}
	qsort(a)
	bad := 0
	for i := 1; i < len(a); i++ {
		if a[i-1] > a[i] {
			bad++
		}
	}
	println(bad, a[0], a[len(a)/2], a[len(a)-1])
}
