package sandbox

import "fmt"

// SumFirst returns the sum of the first n values of xs.
// n must be in the range [0, len(xs)]; it panics otherwise.
func SumFirst(xs []int, n int) int {
	if n < 0 || n > len(xs) {
		panic(fmt.Sprintf("SumFirst: n=%d out of range [0, %d]", n, len(xs)))
	}
	total := 0
	for i := 0; i < n; i++ {
		total += xs[i]
	}
	return total
}
